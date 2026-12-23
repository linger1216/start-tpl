// Package xlsx 负责填报工作簿的生成、合并与解析。
//
// 所有外部工作簿都先走 archive/zip 预检:限制大小、条目数与解压总量,
// 拒绝宏、外部链接、嵌入对象、ActiveX 与公式,再交给 excelize 读取。
package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/reportspec"
)

const (
	// MaxFileBytes 是单个工作簿的大小上限。
	MaxFileBytes = 5 * 1024 * 1024
	// MaxUnpackedBytes 是单个工作簿解压后的总大小上限。
	MaxUnpackedBytes = 20 * 1024 * 1024
	// MaxEntries 是 ZIP 条目数上限。
	MaxEntries = 150
	// MaxRows 是单个工作表允许的最大行数。
	MaxRows = reportspec.MAX_REPORT_ROWS
	// MaxColumns 是单个工作表允许的最大列数。
	MaxColumns = 100
	// MaxChildFiles 是一次合并允许的子工作簿数量。
	MaxChildFiles = 1000
	// ImportFileBytes 是数据管理「原始数据」导入的单文件上限。
	//
	// 只有这一条链路放宽到 50 MB:它导入的是台账整表,列多行多;
	// 任务填报的工作簿仍受 MaxFileBytes 约束,不因为这里放宽而扩大攻击面。
	ImportFileBytes = 50 * 1024 * 1024
	// ImportUnpackedBytes 是原始数据导入的单文件解压上限。
	// 必须与 ImportFileBytes 同步放宽,否则 50 MB 的文件会卡在解压体积校验上。
	ImportUnpackedBytes = 200 * 1024 * 1024
	// ImportParseFileBytes 是「导入解析」工作簿的大小上限。
	// 实测业务台账含大量内嵌图片时可达 50 MB 以上,这里单独放宽到 100 MB。
	ImportParseFileBytes = 100 * 1024 * 1024
	// ImportParseUnpackedBytes 是「导入解析」工作簿的解压上限。
	ImportParseUnpackedBytes = 300 * 1024 * 1024
	// ImportParseEntries 是「导入解析」工作簿的 ZIP 条目上限。
	// 带内嵌图片的工作簿可轻松超过默认 150 个条目。
	ImportParseEntries = 5000
)

// Limit 是一次工作簿解析的大小约束。
//
// 默认取 DefaultLimit(任务填报那一套 5 MB / 20 MB / 150 条目);
// 数据管理导入用 ImportLimit。压缩炸弹仍受 UnpackedBytes 与 Entries 保护。
type Limit struct {
	FileBytes     int64
	UnpackedBytes int64
	Entries       int
	// RowLimit / ColumnLimit 为 0 表示不限制行列;原始数据导入走这条不设限的路径。
	RowLimit    int
	ColumnLimit int
	// AllowFormulas 为真时允许工作表含公式(只读缓存值,不执行公式)。
	// 默认关闭;「导入解析」需要读 WPS 的 DISPIMG 等公式单元格。
	AllowFormulas bool
}

// DefaultLimit 是常规工作簿的限制。
var DefaultLimit = Limit{FileBytes: MaxFileBytes, UnpackedBytes: MaxUnpackedBytes, Entries: MaxEntries, RowLimit: MaxRows, ColumnLimit: MaxColumns}

// ImportLimit 是数据管理「原始数据」导入的限制。
// 原始数据导入不设行列上限:文件本身可能很大,行数由文件大小与解压体积兜住。
// 业务台账常含公式,这里允许公式(只读缓存值,不执行公式),宏/外链/嵌入对象仍拒绝。
var ImportLimit = Limit{FileBytes: ImportFileBytes, UnpackedBytes: ImportUnpackedBytes, Entries: MaxEntries, AllowFormulas: true}

// ImportParseLimit 是「导入解析」的限制:允许公式与内嵌图片、放宽体积与条目数,
// 仍拒绝宏、外链、嵌入对象与压缩炸弹。
var ImportParseLimit = Limit{
	FileBytes:     ImportParseFileBytes,
	UnpackedBytes: ImportParseUnpackedBytes,
	Entries:       ImportParseEntries,
	AllowFormulas: true,
}

var formulaPattern = regexp.MustCompile(`(?i)<(?:[a-z]+:)?f(?:\s|/?>)`)

// relationship 是 OOXML .rels 中的一条关系。
// 超链接(hyperlink)是惰性属性:解析只读单元格文本/缓存值,不跟随也不执行链接;
// 除此之外的 External 关系(外部工作簿/图片/OLE 等)仍视为危险内容拒绝。
type relationship struct {
	Type       string `xml:"Type,attr"`
	TargetMode string `xml:"TargetMode,attr"`
}

// validateRelationships 只放行内部关系与 External hyperlink,拒绝其他外部引用。
func validateRelationships(content []byte) error {
	var rels struct {
		Items []relationship `xml:"Relationship"`
	}
	if err := xml.Unmarshal(content, &rels); err != nil {
		return errors.New("无法读取 XLSX 内容")
	}
	for _, rel := range rels.Items {
		mode := strings.TrimSpace(rel.TargetMode)
		if mode == "" || strings.EqualFold(mode, "Internal") {
			continue
		}
		if strings.EqualFold(mode, "External") && strings.HasSuffix(strings.TrimSpace(rel.Type), "/hyperlink") {
			continue
		}
		return errors.New("不支持外部链接、宏或嵌入对象")
	}
	return nil
}

// inspectArchive 先逐项解压并累计实际字节,防止伪造尺寸的压缩炸弹。
func inspectArchive(buffer []byte, limit Limit) error {
	if int64(len(buffer)) > limit.FileBytes {
		return fmt.Errorf("文件大小无效，最大 %d MB", limit.FileBytes/(1024*1024))
	}
	if len(buffer) < 4 {
		return errors.New("文件不是有效的 XLSX")
	}
	reader, err := zip.NewReader(bytes.NewReader(buffer), int64(len(buffer)))
	if err != nil {
		return errors.New("文件不是有效的 XLSX")
	}
	if len(reader.File) > limit.Entries {
		return errors.New("文件包含不允许的内容或超过限制")
	}
	var total int64
	for _, entry := range reader.File {
		name := strings.ToLower(entry.Name)
		if strings.Contains(name, "vbaproject") ||
			strings.Contains(name, "externallinks/") ||
			strings.Contains(name, "embeddings/") ||
			strings.Contains(name, "activex/") {
			return errors.New("文件包含不允许的内容或超过限制")
		}
		if entry.FileInfo().IsDir() {
			continue
		}
		content, readErr := readZipEntry(entry, limit.UnpackedBytes-total+1)
		if readErr != nil {
			return errors.New("无法读取 XLSX 内容")
		}
		total += int64(len(content))
		if total > limit.UnpackedBytes {
			return fmt.Errorf("文件解压后超过 %d MB", limit.UnpackedBytes/(1024*1024))
		}
		if strings.HasSuffix(name, ".xml") || strings.HasSuffix(name, ".rels") {
			xml := string(content)
			lower := strings.ToLower(xml)
			if strings.Contains(lower, "<!doctype") ||
				strings.Contains(lower, "<!entity") ||
				(name != "[content_types].xml" && strings.Contains(lower, "vbaproject")) {
				return errors.New("文件中包含不允许的 XML 声明")
			}
			if strings.HasSuffix(name, ".rels") {
				if err = validateRelationships(content); err != nil {
					return err
				}
			}
			if !limit.AllowFormulas && strings.HasPrefix(name, "xl/worksheets/") && formulaPattern.MatchString(xml) {
				return errors.New("工作表包含公式，当前功能不支持公式")
			}
		}
	}
	return nil
}

func readZipEntry(entry *zip.File, limit int64) ([]byte, error) {
	stream, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	content, err := io.ReadAll(io.LimitReader(stream, limit))
	if err != nil {
		return nil, err
	}
	return content, nil
}

// OpenWorkbookForImport 供业务域 Excel 导入复用导入解析引擎的安全预检与打开逻辑。
func OpenWorkbookForImport(buffer []byte, options excelize.Options, limit Limit) (*excelize.File, error) {
	return openWorkbookWithOptions(buffer, options, limit)
}

// EnforceSheetDimensionLimit 供业务域导入按同一套行列上限校验工作表维度。
func EnforceSheetDimensionLimit(book *excelize.File, sheetName string, limit Limit) error {
	return enforceSheetDimensionLimit(book, sheetName, limit)
}

// openWorkbook 校验压缩包后解析工作簿。
func openWorkbook(buffer []byte) (*excelize.File, error) {
	return openWorkbookWithOptions(buffer, excelize.Options{RawCellValue: true}, DefaultLimit)
}

func openWorkbookWithOptions(buffer []byte, options excelize.Options, limit Limit) (*excelize.File, error) {
	if err := inspectArchive(buffer, limit); err != nil {
		return nil, err
	}
	options.UnzipSizeLimit = limit.UnpackedBytes
	options.UnzipXMLSizeLimit = limit.UnpackedBytes
	book, err := excelize.OpenReader(bytes.NewReader(buffer), options)
	if err != nil {
		return nil, errors.New("无法解析 XLSX 文件")
	}
	return book, nil
}

// requireSheet 确认工作簿存在目标工作表。
func requireSheet(book *excelize.File, sheetName string) error {
	index, err := book.GetSheetIndex(sheetName)
	if err != nil || index < 0 {
		return fmt.Errorf("工作簿里找不到「%s」工作表", sheetName)
	}
	return nil
}

// enforceSheetDimension 在读取整表前按 dimension 拦下超限行列,避免恶意文件先撑爆内存。
func enforceSheetDimension(book *excelize.File, sheetName string) error {
	return enforceSheetDimensionLimit(book, sheetName, DefaultLimit)
}

func enforceSheetDimensionLimit(book *excelize.File, sheetName string, limit Limit) error {
	if limit.RowLimit == 0 && limit.ColumnLimit == 0 {
		return nil
	}
	dimension, err := book.GetSheetDimension(sheetName)
	if err != nil || strings.TrimSpace(dimension) == "" {
		return nil
	}
	parts := strings.Split(dimension, ":")
	last := strings.TrimSpace(parts[len(parts)-1])
	column, row, err := excelize.CellNameToCoordinates(last)
	if err != nil {
		return nil
	}
	if (limit.ColumnLimit > 0 && column > limit.ColumnLimit) || (limit.RowLimit > 0 && row > limit.RowLimit) {
		return errors.New("工作表行列超过限制")
	}
	return nil
}
