// Package xlsx 负责填报工作簿的生成、合并与解析。
//
// 所有外部工作簿都先走 archive/zip 预检:限制大小、条目数与解压总量,
// 拒绝宏、外部链接、嵌入对象、ActiveX 与公式,再交给 excelize 读取。
package xlsx

import (
	"archive/zip"
	"bytes"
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
)

var formulaPattern = regexp.MustCompile(`(?i)<(?:[a-z]+:)?f(?:\s|/?>)`)

// inspectArchive 先逐项解压并累计实际字节,防止伪造尺寸的压缩炸弹。
func inspectArchive(buffer []byte) error {
	if len(buffer) > MaxFileBytes {
		return errors.New("文件大小无效，最大 5 MB")
	}
	if len(buffer) < 4 {
		return errors.New("文件不是有效的 XLSX")
	}
	reader, err := zip.NewReader(bytes.NewReader(buffer), int64(len(buffer)))
	if err != nil {
		return errors.New("文件不是有效的 XLSX")
	}
	if len(reader.File) > MaxEntries {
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
		content, readErr := readZipEntry(entry, int64(MaxUnpackedBytes)-total+1)
		if readErr != nil {
			return errors.New("无法读取 XLSX 内容")
		}
		total += int64(len(content))
		if total > MaxUnpackedBytes {
			return errors.New("文件解压后超过 20 MB")
		}
		if strings.HasSuffix(name, ".xml") || strings.HasSuffix(name, ".rels") {
			xml := string(content)
			lower := strings.ToLower(xml)
			if strings.Contains(lower, "<!doctype") ||
				strings.Contains(lower, "<!entity") ||
				strings.Contains(lower, "targetmode=") ||
				strings.Contains(lower, "vbaproject") ||
				(strings.HasPrefix(name, "xl/worksheets/") && formulaPattern.MatchString(xml)) {
				return errors.New("不支持公式、宏或外部链接")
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

// openWorkbook 校验压缩包后解析工作簿。
func openWorkbook(buffer []byte) (*excelize.File, error) {
	return openWorkbookWithOptions(buffer, excelize.Options{RawCellValue: true})
}

func openWorkbookWithOptions(buffer []byte, options excelize.Options) (*excelize.File, error) {
	if err := inspectArchive(buffer); err != nil {
		return nil, err
	}
	options.UnzipSizeLimit = MaxUnpackedBytes
	options.UnzipXMLSizeLimit = MaxUnpackedBytes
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
	if column > MaxColumns || row > MaxRows {
		return errors.New("工作表行列超过限制")
	}
	return nil
}
