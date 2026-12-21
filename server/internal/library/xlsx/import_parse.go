package xlsx

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ImportSheetDetection 是对一张工作表布局的推断结果。
// HeaderStartRow / HeaderEndRow 为 0 表示「无表头」，按列位置解析。
type ImportSheetDetection struct {
	HeaderStartRow int      `json:"headerStartRow"`
	HeaderEndRow   int      `json:"headerEndRow"`
	DataStartRow   int      `json:"dataStartRow"`
	Confidence     string   `json:"confidence"`
	Reasons        []string `json:"reasons"`
}

// ImportColumn 是结构化后的一列。Key 固定按列位置生成（col_1…），
// Label 是表头路径拼出的展示名；无表头时退回 Excel 列字母（A、B…）。
type ImportColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// ImportImage 是从工作表单元格取出的图片原始内容（尚未上传到文件服务）。
type ImportImage struct {
	Name        string
	Extension   string
	ContentType string
	Data        []byte
}

// ImportRow 是一行结构化数据。ExcelRow 保留原始行号，便于对照工作簿。
// Images 按列键保存单元格内（或锚定在该单元格）的图片，和 Cells 互不影响。
type ImportRow struct {
	ExcelRow int                      `json:"excelRow"`
	Cells    map[string]string        `json:"cells"`
	Images   map[string][]ImportImage `json:"-"`
	Flags    []string                 `json:"flags,omitempty"`
}

// ImportWarning 是导入解析阶段发现的提示或警告。
type ImportWarning struct {
	Row     int    `json:"row,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ImportSettings 是用户确认后的工作表解析设置。
type ImportSettings struct {
	HeaderStartRow     int
	HeaderEndRow       int
	DataStartRow       int
	FillMerged         bool
	ExcludeSummaryRows bool
}

// ImportExtractResult 是按设置从工作表提取出的结构化数据。
type ImportExtractResult struct {
	Columns       []ImportColumn
	Rows          []ImportRow
	BlankRows     int
	SummaryRows   int
	Warnings      []ImportWarning
	DuplicateCols int
}

// ImportWorkbook 是载入内存的原始工作簿（含全部工作表的稀疏单元格与合并区）。
// 解析阶段只读一次，设置变更后按同一份原始数据重新提取。
type ImportWorkbook struct {
	Sheets []*ImportSheet
}

type importMerge struct {
	StartRow, StartCol int
	EndRow, EndCol     int
}

// ImportSheet 是一张工作表的原始数据。
type ImportSheet struct {
	Name        string
	Hidden      bool
	RowCount    int
	ColumnCount int

	rows   map[int]map[int]string
	images map[int]map[int][]ImportImage
	merges []importMerge
	merged map[int]map[int]string
}

var (
	importNumberPattern = regexp.MustCompile(`^[+-]?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?%?$`)
	importDatePattern   = regexp.MustCompile(`^\d{4}[-/年]\d{1,2}(?:[-/月]\d{1,2}日?)?(?:[ T]\d{1,2}:\d{2}(?::\d{2})?)?$`)
)

// LoadImportWorkbook 校验 XLSX 后把全部工作表读入内存。
// 只读取单元格文本，忽略 WPS DISPIMG 这类嵌图公式；不执行任何公式。
func LoadImportWorkbook(buffer []byte) (*ImportWorkbook, error) {
	book, err := openWorkbookWithOptions(buffer, excelize.Options{
		ShortDatePattern: "yyyy-mm-dd",
		LongDatePattern:  "yyyy-mm-dd",
		LongTimePattern:  "hh:mm:ss",
	}, ImportParseLimit)
	if err != nil {
		return nil, err
	}
	defer book.Close()

	result := &ImportWorkbook{Sheets: make([]*ImportSheet, 0, len(book.GetSheetList()))}
	for _, name := range book.GetSheetList() {
		sheet, err := loadImportSheet(book, name)
		if err != nil {
			return nil, err
		}
		result.Sheets = append(result.Sheets, sheet)
	}
	return result, nil
}

func loadImportSheet(book *excelize.File, name string) (*ImportSheet, error) {
	sheet := &ImportSheet{
		Name:   name,
		rows:   map[int]map[int]string{},
		images: map[int]map[int][]ImportImage{},
		merged: map[int]map[int]string{},
	}
	visible, err := book.GetSheetVisible(name)
	sheet.Hidden = err == nil && !visible

	rows, err := book.Rows(name)
	if err != nil {
		return nil, errors.New("无法读取工作表「" + name + "」")
	}
	defer rows.Close()
	for rowNum := 1; rows.Next(); rowNum++ {
		columns, readErr := rows.Columns(excelize.Options{RawCellValue: false})
		if readErr != nil {
			return nil, errors.New("工作表「" + name + "」数据无效")
		}
		for index, value := range columns {
			text := normalizeImportCell(value)
			if text == "" || isImageFormula(text) {
				continue
			}
			col := index + 1
			if sheet.rows[rowNum] == nil {
				sheet.rows[rowNum] = map[int]string{}
			}
			sheet.rows[rowNum][col] = text
			if rowNum > sheet.RowCount {
				sheet.RowCount = rowNum
			}
			if col > sheet.ColumnCount {
				sheet.ColumnCount = col
			}
		}
	}
	if rows.Error() != nil {
		return nil, errors.New("工作表「" + name + "」数据无效")
	}

	loadImportSheetImages(book, name, sheet)

	merges, err := book.GetMergeCells(name)
	if err != nil {
		return sheet, nil
	}
	for _, merge := range merges {
		startCol, startRow, startErr := excelize.CellNameToCoordinates(merge.GetStartAxis())
		endCol, endRow, endErr := excelize.CellNameToCoordinates(merge.GetEndAxis())
		if startErr != nil || endErr != nil || endRow < startRow || endCol < startCol {
			continue
		}
		value := sheet.rawCell(startRow, startCol)
		if value == "" {
			continue
		}
		sheet.merges = append(sheet.merges, importMerge{
			StartRow: startRow, StartCol: startCol, EndRow: endRow, EndCol: endCol,
		})
		for row := startRow; row <= endRow; row++ {
			for col := startCol; col <= endCol; col++ {
				if sheet.merged[row] == nil {
					sheet.merged[row] = map[int]string{}
				}
				sheet.merged[row][col] = value
			}
		}
		if endRow > sheet.RowCount {
			sheet.RowCount = endRow
		}
		if endCol > sheet.ColumnCount {
			sheet.ColumnCount = endCol
		}
	}
	return sheet, nil
}

// loadImportSheetImages 逐单元格读取图片：同时覆盖浮动图片（锚定在单元格上）
// 与 WPS DISPIMG / Excel 365 单元格内嵌图片（excelize.GetPictures 统一处理）。
func loadImportSheetImages(book *excelize.File, name string, sheet *ImportSheet) {
	cells, err := book.GetPictureCells(name)
	if err != nil {
		return
	}
	for _, cell := range cells {
		col, row, coordinateErr := excelize.CellNameToCoordinates(cell)
		if coordinateErr != nil {
			continue
		}
		pictures, pictureErr := book.GetPictures(name, cell)
		if pictureErr != nil {
			continue
		}
		removedText := false
		for _, picture := range pictures {
			if len(picture.File) == 0 {
				continue
			}
			if !removedText && picture.InsertType != excelize.PictureInsertTypePlaceOverCells {
				// 单元格内嵌图片 / WPS DISPIMG 的缓存值不是正文，去掉避免图片下又冒出一串内部 ID
				delete(sheet.rows[row], col)
				removedText = true
			}
			extension := strings.ToLower(strings.TrimPrefix(picture.Extension, "."))
			if extension == "" {
				continue
			}
			imageName := ""
			if picture.Format != nil {
				imageName = strings.TrimSpace(picture.Format.Name)
				if imageName == "" {
					imageName = strings.TrimSpace(picture.Format.AltText)
				}
			}
			contentType := mime.TypeByExtension("." + extension)
			if contentType == "" {
				contentType = http.DetectContentType(picture.File)
			}
			if sheet.images[row] == nil {
				sheet.images[row] = map[int][]ImportImage{}
			}
			sheet.images[row][col] = append(sheet.images[row][col], ImportImage{
				Name: imageName, Extension: extension, ContentType: contentType, Data: picture.File,
			})
			if row > sheet.RowCount {
				sheet.RowCount = row
			}
			if col > sheet.ColumnCount {
				sheet.ColumnCount = col
			}
		}
	}
}

func normalizeImportCell(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	return strings.TrimSpace(value)
}

func isImageFormula(value string) bool {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	return strings.HasPrefix(normalized, "=DISPIMG(") || strings.HasPrefix(normalized, "=_XLFN.DISPIMG(")
}

// normalizeImportHeader 把表头里的换行与连续空白压成单个空格。
func normalizeImportHeader(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func (s *ImportSheet) rawCell(row, col int) string {
	if cells := s.rows[row]; cells != nil {
		return cells[col]
	}
	return ""
}

func (s *ImportSheet) cellImages(row, col int) []ImportImage {
	if cells := s.images[row]; cells != nil {
		return cells[col]
	}
	return nil
}

func (s *ImportSheet) cellText(row, col int, fillMerged bool) string {
	if fillMerged {
		if cells := s.merged[row]; cells != nil {
			if value, ok := cells[col]; ok {
				return value
			}
		}
	}
	return s.rawCell(row, col)
}

func (s *ImportSheet) rawRowFilled(row int) int {
	cells := s.rows[row]
	images := s.images[row]
	if len(cells) == 0 && len(images) == 0 {
		return 0
	}
	count := 0
	for _, value := range cells {
		if strings.TrimSpace(value) != "" {
			count++
		}
	}
	for col, list := range images {
		if len(list) == 0 {
			continue
		}
		if strings.TrimSpace(cells[col]) != "" {
			continue
		}
		count++
	}
	return count
}

func (s *ImportSheet) rowTypedCount(row int) int {
	count := 0
	for _, value := range s.rows[row] {
		if looksLikeImportTyped(value) {
			count++
		}
	}
	return count
}

func looksLikeImportTyped(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || isImageFormula(value) {
		return false
	}
	return importNumberPattern.MatchString(value) || importDatePattern.MatchString(value)
}

func (s *ImportSheet) rowHorizontalMergeCov(row int) int {
	covered := 0
	for _, merge := range s.merges {
		if merge.StartRow <= row && row <= merge.EndRow && merge.EndCol > merge.StartCol {
			covered += merge.EndCol - merge.StartCol + 1
		}
	}
	return covered
}

func (s *ImportSheet) rowHasHorizontalMerge(row int) bool {
	filled := s.rawRowFilled(row)
	if filled == 0 {
		return false
	}
	for _, merge := range s.merges {
		if merge.StartRow <= row && row <= merge.EndRow && merge.EndCol > merge.StartCol {
			width := merge.EndCol - merge.StartCol + 1
			// 数据行旁边可能有独立的说明合并块（例如右侧备注区跨多行）；
			// 只有横向合并覆盖了本行已填单元格的大半时，才判定它不是普通数据行。
			if width*2 >= filled {
				return true
			}
		}
	}
	return false
}

// titleLike 判断前导行是不是标题/说明行：整行只有一个文本格，或少数格但横向合并覆盖大半张表。
func (s *ImportSheet) titleLike(row int) bool {
	filled := s.rawRowFilled(row)
	if filled == 0 {
		return true
	}
	if s.ColumnCount <= 1 {
		return false
	}
	if filled <= 1 {
		return true
	}
	covered := s.rowHorizontalMergeCov(row)
	if filled <= 2 && covered >= 3 && covered*2 >= s.ColumnCount {
		return true
	}
	// 开头「名称：xxx / 地址：xxx」这种元信息行只有两三格，后面隔着空行才是多列数据表。
	if filled <= 2 && s.ColumnCount >= 4 {
		checked := 0
		for next := row + 1; next <= s.RowCount && checked < 5; next++ {
			nextFilled := s.rawRowFilled(next)
			if nextFilled == 0 {
				continue
			}
			checked++
			if nextFilled >= filled*2+2 {
				return true
			}
		}
	}
	return false
}

// rowDataShape 只看形状：列数够多、没有横向合并。用于给数字特征不明显的文本数据行提供旁证。
func (s *ImportSheet) rowDataShape(row int) bool {
	return s.rawRowFilled(row) >= 2 && !s.rowHasHorizontalMerge(row)
}

func (s *ImportSheet) rowDataLike(row int) bool {
	filled := s.rawRowFilled(row)
	if filled < 2 {
		return false
	}
	if s.rowHasHorizontalMerge(row) {
		return false
	}
	typed := s.rowTypedCount(row)
	if typed == 0 {
		return false
	}
	return typed >= 2 || typed*100 >= filled*10
}

func joinImportRows(rows []int) string {
	if len(rows) <= 3 {
		parts := make([]string, 0, len(rows))
		for _, row := range rows {
			parts = append(parts, strconv.Itoa(row))
		}
		return strings.Join(parts, "、")
	}
	return fmt.Sprintf("%d–%d", rows[0], rows[len(rows)-1])
}

// DetectLayout 推断标题行、表头带与数据起始行。启发式宁可给出候选并说明理由，
// 真正的边界由用户在导入设置里确认。
func (s *ImportSheet) DetectLayout() ImportSheetDetection {
	detection := ImportSheetDetection{Confidence: "low", Reasons: []string{}}
	if s.RowCount == 0 || s.ColumnCount == 0 {
		detection.DataStartRow = 1
		detection.Reasons = append(detection.Reasons, "工作表为空")
		return detection
	}

	var titleRows []int
	headerCandidate := 0
	for row := 1; row <= s.RowCount; row++ {
		if s.rawRowFilled(row) == 0 {
			continue
		}
		if s.titleLike(row) {
			titleRows = append(titleRows, row)
			continue
		}
		headerCandidate = row
		break
	}
	if headerCandidate == 0 {
		detection.DataStartRow = 1
		detection.Reasons = append(detection.Reasons, "未发现可识别的数据行")
		return detection
	}

	// 取前 60 个非空行找第一段连续的「数据样」行；首行即数据时说明没有表头。
	nonEmpty := make([]int, 0, 60)
	for row := headerCandidate; row <= s.RowCount && len(nonEmpty) < 60; row++ {
		if s.rawRowFilled(row) > 0 {
			nonEmpty = append(nonEmpty, row)
		}
	}
	dataStart := 0
	for index, row := range nonEmpty {
		if !s.rowDataLike(row) {
			continue
		}
		support, checked := 1, 0
		for next := index + 1; next < len(nonEmpty) && checked < 4; next++ {
			checked++
			if s.rowDataLike(nonEmpty[next]) || s.rowDataShape(nonEmpty[next]) {
				support++
			}
		}
		if checked == 0 || support*2 > checked {
			dataStart = row
			break
		}
	}

	if len(titleRows) > 0 {
		detection.Reasons = append(detection.Reasons, fmt.Sprintf("第 %s 行为标题/说明行，已忽略", joinImportRows(titleRows)))
	}
	if dataStart == 0 {
		// 没找到数字/日期特征时退回「首行是表头」：用户可在设置里改成无表头。
		headerStart, headerEnd, nextRow := headerCandidate, headerCandidate, headerCandidate+1
		if len(nonEmpty) > 1 {
			nextRow = nonEmpty[1]
		}
		detection.HeaderStartRow = headerStart
		detection.HeaderEndRow = headerEnd
		detection.DataStartRow = nextRow
		detection.Confidence = "low"
		detection.Reasons = append(detection.Reasons,
			fmt.Sprintf("第 %d 行为候选表头，数据从第 %d 行开始", headerStart, nextRow),
			"未发现明显的数字/日期列，请在导入前确认表头与数据起始行",
		)
		return detection
	}

	detection.DataStartRow = dataStart
	if dataStart == headerCandidate {
		detection.Confidence = "medium"
		detection.Reasons = append(detection.Reasons,
			fmt.Sprintf("第 %d 行起即为数据行，未检测到表头，按列位置解析", dataStart),
			"如首行实际是表头，请在导入设置中开启表头",
		)
	} else {
		headerEnd := dataStart - 1
		for headerEnd >= headerCandidate && s.rawRowFilled(headerEnd) == 0 {
			headerEnd--
		}
		if headerEnd < headerCandidate {
			headerEnd = headerCandidate
		}
		detection.HeaderStartRow = headerCandidate
		detection.HeaderEndRow = headerEnd
		detection.Confidence = "high"
		if headerEnd == headerCandidate {
			detection.Reasons = append(detection.Reasons, fmt.Sprintf("第 %d 行为表头", headerCandidate))
		} else {
			detection.Reasons = append(detection.Reasons, fmt.Sprintf("第 %d–%d 行为表头（共 %d 行）", headerCandidate, headerEnd, headerEnd-headerCandidate+1))
		}
		detection.Reasons = append(detection.Reasons, fmt.Sprintf("数据从第 %d 行开始", dataStart))
		if s.rangeHasHorizontalMerge(headerCandidate, headerEnd) {
			detection.Reasons = append(detection.Reasons, "表头含合并单元格，已按合并关系展开列名")
		}
		if headerEnd-headerCandidate > 9 {
			// 表头带超过 10 行通常是布局误判（例如数据区右侧有跨多行的说明合并块）。
			// 退回「首行为表头」并标低置信度，交给用户在设置中确认，而不是给出非法默认设置。
			detection.HeaderStartRow = headerCandidate
			detection.HeaderEndRow = headerCandidate
			detection.DataStartRow = headerCandidate + 1
			for _, row := range nonEmpty {
				if row > headerCandidate {
					detection.DataStartRow = row
					break
				}
			}
			detection.Confidence = "low"
			detection.Reasons = []string{
				fmt.Sprintf("第 %d 行为候选表头，数据从第 %d 行开始", headerCandidate, detection.DataStartRow),
				"表头区域超过 10 行，已按首行为表头处理，请确认表头与数据起始行",
			}
		}
	}
	if s.rangeHasMergeFrom(dataStart) {
		detection.Reasons = append(detection.Reasons, "数据区含合并单元格，导入时默认向下填充（可在设置中关闭）")
	}
	return detection
}

// importColumnGroup 把连续的「纯图片列」归并为一列，避免多张并排图片被拆成多个字段。
// columns 保存原始列号；key 取首列的 col_N。
type importColumnGroup struct {
	key     string
	columns []int
}

func (s *ImportSheet) columnExtent(hasHeader bool, headerStartRow, headerEndRow int) int {
	if !hasHeader {
		return s.ColumnCount
	}
	maxColumn := 0
	for col := 1; col <= s.ColumnCount; col++ {
		if s.columnHeaderText(col, true, headerStartRow, headerEndRow) != "" {
			maxColumn = col
		}
	}
	if maxColumn == 0 {
		return s.ColumnCount
	}
	return maxColumn
}

func (s *ImportSheet) columnGroups(dataStartRow, columnCount int) []importColumnGroup {
	imageOnly := make([]bool, columnCount+1)
	for col := 1; col <= columnCount; col++ {
		hasImage, hasText := false, false
		for row := dataStartRow; row <= s.RowCount; row++ {
			if len(s.cellImages(row, col)) > 0 {
				hasImage = true
			}
			if strings.TrimSpace(s.rawCell(row, col)) != "" {
				hasText = true
			}
		}
		imageOnly[col] = hasImage && !hasText
	}
	groups := make([]importColumnGroup, 0, columnCount)
	for col := 1; col <= columnCount; {
		end := col
		if imageOnly[col] {
			for end+1 <= columnCount && imageOnly[end+1] {
				end++
			}
		}
		columns := make([]int, 0, end-col+1)
		for current := col; current <= end; current++ {
			columns = append(columns, current)
		}
		groups = append(groups, importColumnGroup{key: fmt.Sprintf("col_%d", col), columns: columns})
		col = end + 1
	}
	return groups
}

func columnLetter(col int) string {
	letter, err := excelize.ColumnNumberToName(col)
	if err != nil {
		return strconv.Itoa(col)
	}
	return letter
}

func (s *ImportSheet) columnHeaderText(col int, hasHeader bool, startRow, endRow int) string {
	if !hasHeader {
		return ""
	}
	var parts []string
	for row := startRow; row <= endRow; row++ {
		text := normalizeImportHeader(s.cellText(row, col, true))
		if text == "" {
			continue
		}
		if len(parts) > 0 && parts[len(parts)-1] == text {
			continue
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " / ")
}

func (s *ImportSheet) groupedColumnLabels(hasHeader bool, startRow, endRow, dataStartRow int) []string {
	groups := s.columnGroups(dataStartRow, s.columnExtent(hasHeader, startRow, endRow))
	labels := make([]string, 0, len(groups))
	counts := map[string]int{}
	for _, group := range groups {
		col := group.columns[0]
		label := s.columnHeaderText(col, hasHeader, startRow, endRow)
		if label == "" {
			label = columnLetter(col)
		}
		counts[label]++
		if counts[label] > 1 {
			label = fmt.Sprintf("%s (%d)", label, counts[label])
		}
		labels = append(labels, label)
	}
	return labels
}

// HeaderLabels 返回按探测结果解析出的列名列表，用于判断多张子表的表头是否一致。
func (s *ImportSheet) HeaderLabels(detection ImportSheetDetection) []string {
	hasHeader := detection.HeaderStartRow > 0 || detection.HeaderEndRow > 0
	return s.groupedColumnLabels(hasHeader, detection.HeaderStartRow, detection.HeaderEndRow, detection.DataStartRow)
}

// TitleText 返回表头之前第一行非空文本（用于识别「汇总表」这类标题）。
func (s *ImportSheet) TitleText(detection ImportSheetDetection) string {
	endRow := s.RowCount
	if detection.HeaderStartRow > 1 {
		endRow = detection.HeaderStartRow - 1
	}
	if endRow > 8 {
		endRow = 8
	}
	for row := 1; row <= endRow; row++ {
		parts := make([]string, 0, s.ColumnCount)
		for col := 1; col <= s.ColumnCount; col++ {
			if text := strings.TrimSpace(s.rawCell(row, col)); text != "" {
				parts = append(parts, text)
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, " ")
		}
	}
	return ""
}

func (s *ImportSheet) rangeHasHorizontalMerge(startRow, endRow int) bool {
	for _, merge := range s.merges {
		if merge.EndCol > merge.StartCol && merge.StartRow <= endRow && merge.EndRow >= startRow {
			return true
		}
	}
	return false
}

func (s *ImportSheet) rangeHasMergeFrom(startRow int) bool {
	for _, merge := range s.merges {
		if ((merge.EndRow > merge.StartRow) || (merge.EndCol > merge.StartCol)) && merge.EndRow >= startRow {
			return true
		}
	}
	return false
}

func (detection ImportSheetDetection) settings(fillMerged bool) ImportSettings {
	return ImportSettings{
		HeaderStartRow: detection.HeaderStartRow,
		HeaderEndRow:   detection.HeaderEndRow,
		DataStartRow:   detection.DataStartRow,
		FillMerged:     fillMerged,
	}
}

// DefaultSettings 返回探测结果对应的默认设置（默认展开合并单元格）。
func (s *ImportSheet) DefaultSettings() ImportSettings {
	return s.DetectLayout().settings(true)
}

// Preview 按设置提取前 limit 行，用于导入前的界面示意；不返回完整告警。
func (s *ImportSheet) Preview(settings ImportSettings, limit int) (ImportExtractResult, error) {
	return s.extract(settings, limit)
}

// Extract 按设置提取整张工作表的列与数据行。
func (s *ImportSheet) Extract(settings ImportSettings) (ImportExtractResult, error) {
	return s.extract(settings, 0)
}

func (s *ImportSheet) validateExtractSettings(settings ImportSettings) error {
	if s.RowCount == 0 || s.ColumnCount == 0 {
		return errors.New("工作表为空，不能导入")
	}
	if settings.DataStartRow < 1 || settings.DataStartRow > s.RowCount {
		return fmt.Errorf("数据起始行应在第 1 至 %d 行之间", s.RowCount)
	}
	if settings.HeaderStartRow == 0 && settings.HeaderEndRow == 0 {
		return nil
	}
	if settings.HeaderStartRow < 1 || settings.HeaderEndRow < settings.HeaderStartRow {
		return errors.New("表头起始行必须大于等于 1，且不超过表头结束行")
	}
	if settings.HeaderEndRow > s.RowCount {
		return fmt.Errorf("表头结束行不能超过工作表最大行 %d", s.RowCount)
	}
	if settings.DataStartRow <= settings.HeaderEndRow {
		return errors.New("数据起始行必须在表头结束行之后")
	}
	if settings.HeaderEndRow-settings.HeaderStartRow > 9 {
		return errors.New("表头最多支持连续 10 行")
	}
	return nil
}

func (s *ImportSheet) extract(settings ImportSettings, rowLimit int) (ImportExtractResult, error) {
	result := ImportExtractResult{Columns: []ImportColumn{}, Rows: []ImportRow{}, Warnings: []ImportWarning{}}
	if err := s.validateExtractSettings(settings); err != nil {
		return result, err
	}
	hasHeader := settings.HeaderStartRow > 0 || settings.HeaderEndRow > 0
	columnCount := s.columnExtent(hasHeader, settings.HeaderStartRow, settings.HeaderEndRow)
	groups := s.columnGroups(settings.DataStartRow, columnCount)
	if hasHeader && columnCount < s.ColumnCount {
		result.Warnings = append(result.Warnings, ImportWarning{
			Row:     settings.HeaderStartRow,
			Code:    "ignored_columns",
			Message: fmt.Sprintf("已忽略表头范围之外的 %d 列（右侧说明区或异常填充）", s.ColumnCount-columnCount),
		})
	}

	labels := make([]string, len(groups))
	for index, group := range groups {
		col := group.columns[0]
		label := s.columnHeaderText(col, hasHeader, settings.HeaderStartRow, settings.HeaderEndRow)
		if label == "" {
			letter := columnLetter(col)
			if hasHeader {
				result.Warnings = append(result.Warnings, ImportWarning{
					Row:     settings.HeaderStartRow,
					Code:    "missing_header",
					Message: fmt.Sprintf("第 %d 列缺少表头，已使用列字母「%s」", col, letter),
				})
			}
			label = letter
		}
		labels[index] = label
	}

	// 重复列名自动加序号，避免单元格键歧义。
	counts := map[string]int{}
	for index := range labels {
		base := labels[index]
		counts[base]++
		if counts[base] > 1 {
			result.DuplicateCols++
			labels[index] = fmt.Sprintf("%s (%d)", base, counts[base])
			result.Warnings = append(result.Warnings, ImportWarning{
				Row:     settings.HeaderStartRow,
				Code:    "duplicate_header",
				Message: fmt.Sprintf("列名「%s」重复，已改为「%s」", base, labels[index]),
			})
		}
	}
	for index, group := range groups {
		result.Columns = append(result.Columns, ImportColumn{
			Key:   group.key,
			Label: labels[index],
		})
	}

	for row := settings.DataStartRow; row <= s.RowCount; row++ {
		if rowLimit > 0 && len(result.Rows) >= rowLimit {
			break
		}
		if s.rawRowFilled(row) == 0 {
			if rowLimit == 0 {
				result.BlankRows++
			}
			continue
		}
		cells := make(map[string]string, len(groups))
		images := map[string][]ImportImage{}
		filled := 0
		for _, group := range groups {
			key := group.key
			value := s.cellText(row, group.columns[0], settings.FillMerged)
			pictures := []ImportImage{}
			for _, col := range group.columns {
				pictures = append(pictures, s.cellImages(row, col)...)
			}
			if value == "" && len(pictures) == 0 {
				continue
			}
			if value != "" {
				cells[key] = value
			}
			if len(pictures) > 0 {
				images[key] = pictures
			}
			filled++
		}
		var flags []string
		if hasSummaryKeyword(cells) {
			result.SummaryRows++
			if settings.ExcludeSummaryRows {
				continue
			}
			flags = appendUniqueFlag(flags, "summary")
			if rowLimit == 0 {
				result.Warnings = append(result.Warnings, ImportWarning{
					Row:     row,
					Code:    "summary_row",
					Message: fmt.Sprintf("第 %d 行包含合计/总计字样，疑似汇总行", row),
				})
			}
		}
		if len(groups) >= 3 && filled <= 1 {
			flags = append(flags, "low_fill")
			if rowLimit == 0 {
				result.Warnings = append(result.Warnings, ImportWarning{
					Row:     row,
					Code:    "low_fill",
					Message: fmt.Sprintf("第 %d 行仅填充 %d 列，疑似汇总或说明行", row, filled),
				})
			}
		}
		result.Rows = append(result.Rows, ImportRow{ExcelRow: row, Cells: cells, Images: images, Flags: flags})
	}
	return result, nil
}

var importSummaryKeywords = []string{"合计", "总计", "小计", "共计", "累计", "汇总", "总数"}

func compactImportText(value string) string {
	return strings.Join(strings.Fields(value), "")
}

func startsWithSummaryKeyword(value string) bool {
	compact := compactImportText(value)
	if compact == "" {
		return false
	}
	for _, keyword := range importSummaryKeywords {
		if strings.HasPrefix(compact, keyword) {
			return true
		}
	}
	return false
}

// hasSummaryKeyword 只看每行第一个非空单元格与前 3 列的合计/汇总字样，
// 避免把备注列里出现「合计」的正常文本误判为合计行。
func hasSummaryKeyword(cells map[string]string) bool {
	firstColumn, firstValue := 0, ""
	for key, value := range cells {
		if compactImportText(value) == "" {
			continue
		}
		columnIndex := 0
		if strings.HasPrefix(key, "col_") {
			columnIndex, _ = strconv.Atoi(strings.TrimPrefix(key, "col_"))
		}
		if columnIndex > 0 && columnIndex <= 3 && startsWithSummaryKeyword(value) {
			return true
		}
		if firstColumn == 0 || columnIndex < firstColumn {
			firstColumn, firstValue = columnIndex, value
		}
	}
	return firstColumn > 0 && startsWithSummaryKeyword(firstValue)
}

func appendUniqueFlag(flags []string, flag string) []string {
	for _, existing := range flags {
		if existing == flag {
			return flags
		}
	}
	return append(flags, flag)
}
