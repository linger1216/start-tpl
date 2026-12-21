// Package importparse 提供「通用导入解析」能力：
// 上传工作簿 → 探测结构（标题/表头/数据起始行/合并单元格）→ 用户确认设置 →
// 提取结构化数据集（含导入报告）。当前处于测试研发阶段，会话与数据集只保存在内存，
// 不落库；后续各业务模块按 datasetId 读取不可变数据集，再映射到自己的业务表落库。
package importparse

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/text/unicode/norm"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/xlsx"
	filesvc "stacktpl/server/internal/service/file"
)

const (
	sessionTTL     = 30 * time.Minute
	datasetTTL     = 30 * time.Minute
	maxSessions    = 6
	maxDatasets    = 12
	defaultPage    = 1
	defaultPerPage = 50
	maxPerPage     = 500
)

// ParseSheet 是上传解析后单张工作表的探测信息与默认设置。
type ParseSheet struct {
	Index          int
	Name           string
	Hidden         bool
	RowCount       int
	ColumnCount    int
	Included       bool
	HeaderStartRow int
	HeaderEndRow   int
	DataStartRow   int
	FillMerged     bool
	Confidence     string
	Reasons        []string
	Headers        []string
	Summary        bool
}

// ParseResult 是一次上传解析的结果（会话只存在内存中）。
type ParseResult struct {
	SessionID string
	FileName  string
	FileSize  int64
	Sheets    []ParseSheet
}

// SheetSetting 是用户在导入前确认的单表设置。
type SheetSetting struct {
	Index          int
	Included       bool
	HeaderStartRow int
	HeaderEndRow   int
	DataStartRow   int
	FillMerged     bool
}

// Warning 是带工作表归属的导入提示。
type Warning struct {
	Sheet   string
	Row     int
	Code    string
	Message string
}

// Report 是导入报告（仅内存生成，不落库）。
type Report struct {
	SheetTotal    int
	SheetIncluded int
	RowTotal      int
	BlankRows     int
	SummaryRows   int
	WarningCount  int
	DurationMs    int64
	Warnings      []Warning
}

// ImageRef 指向已上传到文件服务的单元格图片。
type ImageRef struct {
	FileID      string
	Name        string
	ContentType string
}

// DatasetCell 是一个单元格：文本与图片放在一起，数组顺序与工作表 Columns 对齐。
type DatasetCell struct {
	Text   string
	Images []ImageRef
}

// DatasetRow 是结构化后的一行数据；Cells 长度与所在工作表的 Columns 严格一致。
type DatasetRow struct {
	ExcelRow int
	Cells    []DatasetCell
	Flags    []string
}

// DatasetSheet 是结构化后的单张工作表。
type DatasetSheet struct {
	Index   int
	Name    string
	Columns []xlsx.ImportColumn
	Rows    []DatasetRow
}

// Dataset 是内存中的结构化导入数据集，供业务模块按需读取。
// Confirmed 为真表示用户查看预览数据后已确认导入。
type Dataset struct {
	ID        string
	FileName  string
	FileSize  int64
	CreatedAt time.Time
	Confirmed bool
	Merged    bool
	Report    Report
	Sheets    []DatasetSheet
}

// DatasetSheetSummary 是数据集内工作表摘要。
type DatasetSheetSummary struct {
	Index    int
	Name     string
	RowCount int
	Columns  []xlsx.ImportColumn
}

// DatasetView 是给前端的数据查看视图（当前工作表分页）。
type DatasetView struct {
	ID               string
	FileName         string
	FileSize         int64
	CreatedAt        time.Time
	Report           Report
	Sheets           []DatasetSheetSummary
	ActiveSheetIndex int
	Confirmed        bool
	Merged           bool
	Rows             []DatasetRow
	Page             int
	PageSize         int
	TotalRows        int
}

type sessionEntry struct {
	session   *ParseResult
	workbook  *xlsx.ImportWorkbook
	expiresAt time.Time

	// 同一会话内相同图片只上传一次；键为「扩展名:sha256」。
	imageMu    sync.Mutex
	imageFiles map[string]string
}

type datasetEntry struct {
	dataset   *Dataset
	expiresAt time.Time
}

type memoryStore struct {
	mu       sync.Mutex
	sessions map[string]*sessionEntry
	datasets map[string]*datasetEntry
}

var store = &memoryStore{
	sessions: map[string]*sessionEntry{},
	datasets: map[string]*datasetEntry{},
}

func (s *memoryStore) pruneLocked(now time.Time) {
	for id, entry := range s.sessions {
		if now.After(entry.expiresAt) {
			delete(s.sessions, id)
		}
	}
	for id, entry := range s.datasets {
		if now.After(entry.expiresAt) {
			delete(s.datasets, id)
		}
	}
}

func (s *memoryStore) putSessionLocked(entry *sessionEntry) {
	// ponytail: 开发阶段只需要有界内存；超出上限就丢最旧会话，重启即清空。
	for len(s.sessions) >= maxSessions {
		oldestID := ""
		var oldest time.Time
		for id, existing := range s.sessions {
			if oldestID == "" || existing.expiresAt.Before(oldest) {
				oldestID, oldest = id, existing.expiresAt
			}
		}
		delete(s.sessions, oldestID)
	}
	s.sessions[entry.session.SessionID] = entry
}

func (s *memoryStore) putDatasetLocked(entry *datasetEntry) {
	for len(s.datasets) >= maxDatasets {
		oldestID := ""
		var oldest time.Time
		for id, existing := range s.datasets {
			if oldestID == "" || existing.expiresAt.Before(oldest) {
				oldestID, oldest = id, existing.expiresAt
			}
		}
		delete(s.datasets, oldestID)
	}
	s.datasets[entry.dataset.ID] = entry
}

// ParseUpload 校验并载入上传的 .xlsx，完成结构探测，结果保存在内存会话里。
func ParseUpload(fileName string, data []byte) (*ParseResult, error) {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" || strings.ContainsAny(fileName, "/\\") {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件名无效")
	}
	if !strings.EqualFold(path.Ext(fileName), ".xlsx") {
		return nil, gerror.NewCode(consts.CodeBadRequest, "请选择 .xlsx 文件")
	}
	if len(data) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件内容为空")
	}
	if int64(len(data)) > xlsx.ImportParseLimit.FileBytes {
		return nil, gerror.NewCode(consts.CodeBadRequest,
			fmt.Sprintf("Excel 文件不能超过 %d MB", xlsx.ImportParseLimit.FileBytes/(1024*1024)))
	}

	workbook, err := xlsx.LoadImportWorkbook(data)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}

	result := &ParseResult{
		SessionID: ids.New(),
		FileName:  fileName,
		FileSize:  int64(len(data)),
		Sheets:    make([]ParseSheet, 0, len(workbook.Sheets)),
	}
	titles := make([]string, 0, len(workbook.Sheets))
	for index, sheet := range workbook.Sheets {
		detection := sheet.DetectLayout()
		titles = append(titles, sheet.TitleText(detection))
		visibleNonEmpty := !sheet.Hidden && sheet.RowCount > 0 && sheet.ColumnCount > 0
		hasDataRows := visibleNonEmpty && detection.DataStartRow <= sheet.RowCount
		reasons := detection.Reasons
		if visibleNonEmpty && !hasDataRows {
			reasons = append(reasons, "工作表没有数据行，不能导入")
		}
		item := ParseSheet{
			Index:          index,
			Name:           sheet.Name,
			Hidden:         sheet.Hidden,
			RowCount:       sheet.RowCount,
			ColumnCount:    sheet.ColumnCount,
			Included:       hasDataRows,
			HeaderStartRow: detection.HeaderStartRow,
			HeaderEndRow:   detection.HeaderEndRow,
			DataStartRow:   detection.DataStartRow,
			FillMerged:     true,
			Confidence:     detection.Confidence,
			Reasons:        reasons,
			Headers:        sheet.HeaderLabels(detection),
		}
		result.Sheets = append(result.Sheets, item)
	}
	classifySummarySheets(result.Sheets, titles)

	now := time.Now()
	store.mu.Lock()
	store.pruneLocked(now)
	store.putSessionLocked(&sessionEntry{
		session: result, workbook: workbook, expiresAt: now.Add(sessionTTL),
		imageFiles: map[string]string{},
	})
	store.mu.Unlock()
	return result, nil
}

// GetSession 读取仍有效的解析会话（upsert 到内存过期时间）；测试与未来业务可直接使用。
// 这里返回内部不可变原始工作簿，调用方只能读取，不得修改。
func getSessionLocked(sessionID string, now time.Time) (*sessionEntry, error) {
	entry, ok := store.sessions[sessionID]
	if !ok || now.After(entry.expiresAt) {
		if ok {
			delete(store.sessions, sessionID)
		}
		return nil, gerror.NewCode(consts.CodeNotFound, "解析会话不存在或已过期，请重新上传文件")
	}
	entry.expiresAt = now.Add(sessionTTL)
	return entry, nil
}

func normalizeSheetLabel(text string) string {
	text = strings.TrimSpace(text)
	return strings.TrimLeft(text, "0123456789.、_-—:：()（）【】[] 	　")
}

func isSummarySheetLabel(text string) bool {
	normalized := normalizeSheetLabel(text)
	if normalized == "" {
		return false
	}
	for _, keyword := range []string{"汇总", "合计", "总计", "总表", "统计表", "统计", "总览", "概览", "目录", "封面", "说明"} {
		if strings.HasPrefix(normalized, keyword) {
			return true
		}
	}
	return false
}

func headersLookLikeSummary(headers []string) bool {
	for _, header := range headers {
		compact := strings.Join(strings.Fields(header), "")
		for _, keyword := range []string{"合计", "总计", "汇总", "小计", "总数"} {
			if strings.HasPrefix(compact, keyword) || compact == keyword {
				return true
			}
		}
	}
	return false
}

// classifySummarySheets 识别汇总表：名称/标题以汇总、合计、统计等开头，
// 或表头与其余同构明细表明显不同且带汇总列。识别到其它可导入明细表时，
// 汇总表默认不勾选，避免被合并进明细数据。
func classifySummarySheets(sheets []ParseSheet, titles []string) {
	candidates := make([]bool, len(sheets))
	for index, sheet := range sheets {
		if sheet.Hidden || sheet.RowCount == 0 || sheet.ColumnCount == 0 {
			continue
		}
		title := ""
		if index < len(titles) {
			title = titles[index]
		}
		if isSummarySheetLabel(sheet.Name) || isSummarySheetLabel(title) {
			candidates[index] = true
		}
	}
	signatures := make([]string, len(sheets))
	signatureCounts := map[string]int{}
	for index, sheet := range sheets {
		signatures[index] = strings.Join(sheet.Headers, "\x00")
		if sheet.Hidden || sheet.RowCount == 0 || sheet.ColumnCount == 0 || candidates[index] {
			continue
		}
		signatureCounts[signatures[index]]++
	}
	dominantSignature := ""
	dominantCount := 0
	for signature, count := range signatureCounts {
		if count > dominantCount {
			dominantSignature = signature
			dominantCount = count
		}
	}
	if dominantCount >= 2 {
		for index, sheet := range sheets {
			if sheet.Hidden || sheet.RowCount == 0 || sheet.ColumnCount == 0 || candidates[index] {
				continue
			}
			if signatures[index] != dominantSignature && headersLookLikeSummary(sheet.Headers) {
				candidates[index] = true
			}
		}
	}
	hasRegularSheet := false
	for index, sheet := range sheets {
		if sheet.Hidden || sheet.RowCount == 0 || sheet.ColumnCount == 0 {
			continue
		}
		if !candidates[index] {
			hasRegularSheet = true
			break
		}
	}
	if !hasRegularSheet {
		return
	}
	for index := range sheets {
		if !candidates[index] || sheets[index].Hidden || sheets[index].RowCount == 0 || sheets[index].ColumnCount == 0 {
			continue
		}
		sheets[index].Summary = true
		sheets[index].Included = false
	}
}

// PreviewSession 按用户确认的设置提取结构化数据，生成待确认的内存数据集与解析报告。
// mergeSheets 为真时把所有选中的工作表合并成一张表，并新增「子表名称」列；
// 单元格图片会上传到文件服务（MinIO）并登记 sys_file，数据集里只保存文件 ID。
func PreviewSession(
	ctx context.Context, actorID, sessionID string, settings []SheetSetting, mergeSheets, excludeSummaryRows bool,
) (*DatasetView, error) {
	if len(settings) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "请至少选择一个工作表")
	}
	now := time.Now()
	store.mu.Lock()
	entry, err := getSessionLocked(sessionID, now)
	if err != nil {
		store.mu.Unlock()
		return nil, err
	}
	workbook := entry.workbook
	session := entry.session
	store.mu.Unlock()

	settingByIndex := make(map[int]SheetSetting, len(settings))
	known := make(map[int]bool, len(session.Sheets))
	for _, sheet := range session.Sheets {
		known[sheet.Index] = true
	}
	for _, setting := range settings {
		if !known[setting.Index] {
			return nil, gerror.NewCode(consts.CodeBadRequest, fmt.Sprintf("工作表序号 %d 不存在", setting.Index))
		}
		if _, duplicate := settingByIndex[setting.Index]; duplicate {
			return nil, gerror.NewCode(consts.CodeBadRequest, fmt.Sprintf("工作表序号 %d 重复", setting.Index))
		}
		settingByIndex[setting.Index] = setting
		if setting.Included && mergeSheets {
			for _, item := range session.Sheets {
				if item.Index == setting.Index && item.Summary {
					return nil, gerror.NewCode(consts.CodeBadRequest,
						fmt.Sprintf("汇总表「%s」需单独导入，请关闭合并或取消勾选该表", item.Name))
				}
			}
		}
	}

	started := time.Now()
	dataset := &Dataset{
		ID:        ids.New(),
		FileName:  session.FileName,
		FileSize:  session.FileSize,
		CreatedAt: now,
		Merged:    mergeSheets,
		Report: Report{
			SheetTotal: len(workbook.Sheets),
			Warnings:   []Warning{},
		},
		Sheets: []DatasetSheet{},
	}
	included := 0
	var mergedSources []DatasetSheet
	for index, sheet := range workbook.Sheets {
		setting, ok := settingByIndex[index]
		if !ok {
			// 未提供的表按探测默认值：隐藏/空表不导入，其余导入。
			for _, item := range session.Sheets {
				if item.Index != index {
					continue
				}
				setting = SheetSetting{
					Index: index, Included: item.Included,
					HeaderStartRow: item.HeaderStartRow, HeaderEndRow: item.HeaderEndRow,
					DataStartRow: item.DataStartRow, FillMerged: item.FillMerged,
				}
				break
			}
		}
		if !setting.Included {
			continue
		}
		extracted, extractErr := sheet.Extract(xlsx.ImportSettings{
			HeaderStartRow:     setting.HeaderStartRow,
			HeaderEndRow:       setting.HeaderEndRow,
			DataStartRow:       setting.DataStartRow,
			FillMerged:         setting.FillMerged,
			ExcludeSummaryRows: excludeSummaryRows,
		})
		if extractErr != nil {
			return nil, gerror.NewCode(consts.CodeBadRequest,
				fmt.Sprintf("工作表「%s」：%v", sheet.Name, extractErr))
		}
		included++
		rows, imageWarnings, convertErr := convertExtractedRows(
			ctx, actorID, entry, sheet.Name, extracted.Columns, extracted.Rows,
		)
		if convertErr != nil {
			return nil, convertErr
		}
		warnings := make([]Warning, 0, len(extracted.Warnings)+len(imageWarnings))
		for _, warning := range extracted.Warnings {
			warnings = append(warnings, Warning{
				Sheet: sheet.Name, Row: warning.Row, Code: warning.Code, Message: warning.Message,
			})
		}
		warnings = append(warnings, imageWarnings...)
		dataset.Report.RowTotal += len(rows)
		dataset.Report.BlankRows += extracted.BlankRows
		dataset.Report.SummaryRows += extracted.SummaryRows
		dataset.Report.Warnings = append(dataset.Report.Warnings, warnings...)
		sourceSheet := DatasetSheet{
			Index: index, Name: sheet.Name, Columns: extracted.Columns, Rows: rows,
		}
		if mergeSheets {
			mergedSources = append(mergedSources, sourceSheet)
		} else {
			dataset.Sheets = append(dataset.Sheets, sourceSheet)
		}
	}
	if included == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "请至少选择一个可导入的工作表")
	}
	if mergeSheets {
		merged := mergeDatasetSheets(mergedSources)
		merged.Index = 0
		merged.Name = "合并数据"
		dataset.Sheets = []DatasetSheet{merged}
	}
	dataset.Report.SheetIncluded = included
	dataset.Report.WarningCount = len(dataset.Report.Warnings)
	dataset.Report.DurationMs = time.Since(started).Milliseconds()

	store.mu.Lock()
	store.pruneLocked(time.Now())
	store.putDatasetLocked(&datasetEntry{dataset: dataset, expiresAt: time.Now().Add(datasetTTL)})
	store.mu.Unlock()
	return buildDatasetView(dataset, dataset.Sheets[0].Index, defaultPage, defaultPerPage), nil
}

func convertExtractedRows(
	ctx context.Context, actorID string, entry *sessionEntry, sheetName string,
	columns []xlsx.ImportColumn, rows []xlsx.ImportRow,
) ([]DatasetRow, []Warning, error) {
	converted := make([]DatasetRow, 0, len(rows))
	warnings := []Warning{}
	for _, row := range rows {
		item := DatasetRow{
			ExcelRow: row.ExcelRow,
			Cells:    make([]DatasetCell, len(columns)),
			Flags:    append([]string{}, row.Flags...),
		}
		for index, column := range columns {
			cell := DatasetCell{Text: row.Cells[column.Key]}
			for _, picture := range row.Images[column.Key] {
				ref, warning, err := storeImportImage(ctx, actorID, entry, sheetName, row.ExcelRow, column.Key, picture)
				if err != nil {
					return nil, warnings, err
				}
				if warning != nil {
					warnings = append(warnings, *warning)
					continue
				}
				if ref != nil {
					cell.Images = append(cell.Images, *ref)
				}
			}
			item.Cells[index] = cell
		}
		converted = append(converted, item)
	}
	return converted, warnings, nil
}

func isPreviewableImportImage(extension string) bool {
	switch extension {
	case "png", "jpg", "jpeg", "gif", "bmp", "webp":
		return true
	default:
		return false
	}
}

func importImageFileName(sheetName string, excelRow int, colKey, extension string) string {
	cleanSheet := strings.TrimSpace(strings.NewReplacer("/", "-", "\\", "-").Replace(sheetName))
	if cleanSheet == "" {
		cleanSheet = "sheet"
	}
	return fmt.Sprintf("导入解析-%s-R%d-%s.%s", cleanSheet, excelRow, colKey, extension)
}

func storeImportImage(
	ctx context.Context, actorID string, entry *sessionEntry,
	sheetName string, excelRow int, colKey string, picture xlsx.ImportImage,
) (*ImageRef, *Warning, error) {
	extension := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(picture.Extension), "."))
	if !isPreviewableImportImage(extension) {
		return nil, &Warning{
			Sheet: sheetName, Row: excelRow, Code: "image_skipped",
			Message: fmt.Sprintf("图片格式（%s）暂不支持预览，已跳过", extension),
		}, nil
	}
	if len(picture.Data) == 0 {
		return nil, nil, nil
	}
	sum := sha256.Sum256(picture.Data)
	cacheKey := extension + ":" + hex.EncodeToString(sum[:])
	entry.imageMu.Lock()
	fileID, cached := entry.imageFiles[cacheKey]
	entry.imageMu.Unlock()
	if cached {
		return &ImageRef{FileID: fileID, Name: picture.Name, ContentType: picture.ContentType}, nil, nil
	}
	stored, err := filesvc.StoreBytes(ctx, actorID, filesvc.StoreBytesInput{
		Name:        importImageFileName(sheetName, excelRow, colKey, extension),
		ContentType: picture.ContentType,
		Data:        picture.Data,
	})
	if err != nil {
		if gerror.Code(err) == consts.CodeBadRequest {
			return nil, &Warning{
				Sheet: sheetName, Row: excelRow, Code: "image_skipped",
				Message: fmt.Sprintf("图片未能存入文件服务：%s", err.Error()),
			}, nil
		}
		return nil, nil, gerror.NewCode(consts.CodeUnavailable, "图片上传到文件服务失败："+err.Error())
	}
	entry.imageMu.Lock()
	entry.imageFiles[cacheKey] = stored.Id
	entry.imageMu.Unlock()
	name := stored.OriginName
	if name == "" {
		name = picture.Name
	}
	return &ImageRef{FileID: stored.Id, Name: name, ContentType: stored.ContentType}, nil, nil
}

// cleanupMergeHeader 清洗合并时的列头：全半角归一、去掉零宽字符、
// 去掉「（下拉选）」这类格式提示后缀、折叠空白；中文/全角标点相邻的空格直接去掉。
func cleanupMergeHeader(label string) string {
	text := norm.NFKC.String(label)
	text = strings.Map(func(r rune) rune {
		switch r {
		case '\u200b', '\u200c', '\u200d', '\ufeff':
			return -1
		}
		return r
	}, text)
	text = strings.TrimSpace(strings.Join(strings.Fields(text), " "))
	text = stripHeaderHint(text)
	runes := []rune(text)
	var builder strings.Builder
	for index, r := range runes {
		if unicode.IsSpace(r) {
			prevNonASCII := index > 0 && runes[index-1] > 127
			nextNonASCII := index+1 < len(runes) && runes[index+1] > 127
			if prevNonASCII || nextNonASCII {
				continue
			}
			builder.WriteRune(' ')
			continue
		}
		builder.WriteRune(r)
	}
	return strings.TrimSpace(builder.String())
}

// stripHeaderHint 去掉表头末尾的格式提示括号，如「访问规模（下拉选）」→「访问规模」；
// 纯数字括号是重复列名序号（如「编号 (2)」）必须保留。
func stripHeaderHint(label string) string {
	cleaned := label
	for strings.HasSuffix(cleaned, ")") {
		open := strings.LastIndex(cleaned, "(")
		if open < 0 {
			break
		}
		inner := strings.TrimSpace(cleaned[open+1 : len(cleaned)-1])
		if inner == "" || isDigitsOnly(inner) || !containsHeaderHint(inner) {
			break
		}
		cleaned = strings.TrimSpace(cleaned[:open])
	}
	return cleaned
}

func isDigitsOnly(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func containsHeaderHint(inner string) bool {
	for _, hint := range []string{"下拉", "选填", "必填", "可选", "请选择"} {
		if strings.Contains(inner, hint) {
			return true
		}
	}
	return false
}

// mergeHeaderKey 用于合并匹配：列头清洗后再去掉所有空白，避免仅因空格/换行不同被拆成两列。
func mergeHeaderKey(label string) string {
	cleaned := cleanupMergeHeader(label)
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '(' || r == ')' {
			return -1
		}
		return r
	}, cleaned)
}

// mergeDatasetSheets 按表头标签对齐多张子表并纵向合并，首列固定为「子表名称」。
// 列头先清洗空白/全半角再匹配；合并后完全没有文本或图片值的列会被忽略。
func mergeDatasetSheets(sources []DatasetSheet) DatasetSheet {
	merged := DatasetSheet{
		Columns: []xlsx.ImportColumn{{Key: "sheet_name", Label: "子表名称"}},
		Rows:    []DatasetRow{},
	}
	usedLabels := map[string]bool{"子表名称": true}
	columnIndexByKey := map[string]int{}
	remaps := make([][]int, len(sources))
	for sourceIndex, source := range sources {
		remap := make([]int, len(source.Columns))
		for columnIndex, column := range source.Columns {
			key := mergeHeaderKey(column.Label)
			if mergedIndex, ok := columnIndexByKey[key]; ok {
				remap[columnIndex] = mergedIndex
				continue
			}
			displayLabel := cleanupMergeHeader(column.Label)
			if displayLabel == "" {
				displayLabel = column.Label
			}
			if usedLabels[displayLabel] {
				for suffix := 2; ; suffix++ {
					candidate := fmt.Sprintf("%s(%d)", displayLabel, suffix)
					if !usedLabels[candidate] {
						displayLabel = candidate
						break
					}
				}
			}
			usedLabels[displayLabel] = true
			columnIndexByKey[key] = len(merged.Columns)
			remap[columnIndex] = len(merged.Columns)
			merged.Columns = append(merged.Columns, xlsx.ImportColumn{
				Key: fmt.Sprintf("col_%d", len(merged.Columns)), Label: displayLabel,
			})
		}
		remaps[sourceIndex] = remap
	}
	for sourceIndex, source := range sources {
		remap := remaps[sourceIndex]
		for _, row := range source.Rows {
			cells := make([]DatasetCell, len(merged.Columns))
			cells[0] = DatasetCell{Text: source.Name}
			for sourceColumnIndex, cell := range row.Cells {
				if sourceColumnIndex >= len(remap) {
					continue
				}
				targetIndex := remap[sourceColumnIndex]
				cells[targetIndex].Text = cell.Text
				if len(cell.Images) > 0 {
					cells[targetIndex].Images = append(cells[targetIndex].Images, cell.Images...)
				}
			}
			flat := DatasetRow{ExcelRow: row.ExcelRow, Cells: cells}
			if len(row.Flags) > 0 {
				flat.Flags = append([]string{}, row.Flags...)
			}
			merged.Rows = append(merged.Rows, flat)
		}
	}
	return dropEmptyMergedColumns(merged)
}

// dropEmptyMergedColumns 删除合并结果中所有行都没有文本/图片值的列（首列子表名称始终保留），
// 并把列键按最终顺序重置为 col_1、col_2…
func dropEmptyMergedColumns(merged DatasetSheet) DatasetSheet {
	if len(merged.Columns) <= 1 {
		return merged
	}
	keep := make([]bool, len(merged.Columns))
	keep[0] = true
	for col := 1; col < len(merged.Columns); col++ {
		for _, row := range merged.Rows {
			if col >= len(row.Cells) {
				continue
			}
			if strings.TrimSpace(row.Cells[col].Text) != "" || len(row.Cells[col].Images) > 0 {
				keep[col] = true
				break
			}
		}
	}
	newColumns := make([]xlsx.ImportColumn, 0, len(merged.Columns))
	newColumns = append(newColumns, merged.Columns[0])
	indexMap := make([]int, len(merged.Columns))
	indexMap[0] = 0
	for col := 1; col < len(merged.Columns); col++ {
		if !keep[col] {
			indexMap[col] = -1
			continue
		}
		column := merged.Columns[col]
		column.Key = fmt.Sprintf("col_%d", len(newColumns))
		indexMap[col] = len(newColumns)
		newColumns = append(newColumns, column)
	}
	if len(newColumns) == len(merged.Columns) {
		return merged
	}
	for rowIndex := range merged.Rows {
		oldCells := merged.Rows[rowIndex].Cells
		newCells := make([]DatasetCell, len(newColumns))
		for col, target := range indexMap {
			if target < 0 || col >= len(oldCells) {
				continue
			}
			newCells[target] = oldCells[col]
		}
		merged.Rows[rowIndex].Cells = newCells
	}
	merged.Columns = newColumns
	return merged
}

// ConfirmDataset 确认将预览数据集作为本次导入结果；确认后业务模块才能通过 ReadDataset 读取。
func ConfirmDataset(datasetID string, sheetIndex, page, pageSize int) (*DatasetView, error) {
	now := time.Now()
	store.mu.Lock()
	entry, ok := store.datasets[datasetID]
	if !ok || now.After(entry.expiresAt) {
		if ok {
			delete(store.datasets, datasetID)
		}
		store.mu.Unlock()
		return nil, gerror.NewCode(consts.CodeNotFound, "导入数据集不存在或已过期，请重新导入")
	}
	entry.dataset.Confirmed = true
	entry.expiresAt = now.Add(datasetTTL)
	dataset := entry.dataset
	store.mu.Unlock()
	return buildDatasetView(dataset, sheetIndex, page, pageSize), nil
}

// GetDatasetView 返回内存数据集指定工作表的分页视图。
func GetDatasetView(datasetID string, sheetIndex, page, pageSize int) (*DatasetView, error) {
	now := time.Now()
	store.mu.Lock()
	entry, ok := store.datasets[datasetID]
	if !ok || now.After(entry.expiresAt) {
		if ok {
			delete(store.datasets, datasetID)
		}
		store.mu.Unlock()
		return nil, gerror.NewCode(consts.CodeNotFound, "导入数据集不存在或已过期，请重新导入")
	}
	entry.expiresAt = now.Add(datasetTTL)
	dataset := entry.dataset
	store.mu.Unlock()
	return buildDatasetView(dataset, sheetIndex, page, pageSize), nil
}

// ReadDataset 供后续各业务模块读取内存中的结构化数据集（只读）。
func ReadDataset(datasetID string) (*Dataset, bool) {
	now := time.Now()
	store.mu.Lock()
	defer store.mu.Unlock()
	entry, ok := store.datasets[datasetID]
	if !ok || now.After(entry.expiresAt) {
		if ok {
			delete(store.datasets, datasetID)
		}
		return nil, false
	}
	if !entry.dataset.Confirmed {
		return nil, false
	}
	entry.expiresAt = now.Add(datasetTTL)
	return entry.dataset, true
}

func buildDatasetView(dataset *Dataset, sheetIndex, page, pageSize int) *DatasetView {
	view := &DatasetView{
		ID: dataset.ID, FileName: dataset.FileName, FileSize: dataset.FileSize,
		CreatedAt: dataset.CreatedAt, Confirmed: dataset.Confirmed, Merged: dataset.Merged,
		Report: dataset.Report,
		Sheets: make([]DatasetSheetSummary, 0, len(dataset.Sheets)),
		Rows:   []DatasetRow{},
		Page:   page, PageSize: pageSize, ActiveSheetIndex: sheetIndex,
	}
	for _, sheet := range dataset.Sheets {
		view.Sheets = append(view.Sheets, DatasetSheetSummary{
			Index: sheet.Index, Name: sheet.Name, RowCount: len(sheet.Rows), Columns: sheet.Columns,
		})
	}
	if page <= 0 {
		page = defaultPage
	}
	if pageSize <= 0 {
		pageSize = defaultPerPage
	}
	if pageSize > maxPerPage {
		pageSize = maxPerPage
	}
	view.Page, view.PageSize = page, pageSize

	var active *DatasetSheet
	for index := range dataset.Sheets {
		if dataset.Sheets[index].Index == sheetIndex {
			active = &dataset.Sheets[index]
			break
		}
	}
	if active == nil {
		active = &dataset.Sheets[0]
		view.ActiveSheetIndex = active.Index
	}
	view.TotalRows = len(active.Rows)
	start := (page - 1) * pageSize
	if start >= len(active.Rows) {
		return view
	}
	end := min(start+pageSize, len(active.Rows))
	view.Rows = append([]DatasetRow{}, active.Rows[start:end]...)
	return view
}
