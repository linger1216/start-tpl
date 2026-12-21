package importparse

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/consts"
	filesvc "stacktpl/server/internal/service/file"
)

// ExportFile 是导出的解析数据工作簿。
type ExportFile struct {
	FileBase64 string
	FileName   string
}

// ExportDataset 把当前内存中的解析数据集导出为 Excel（全部工作表，或合并后的单表）。
func ExportDataset(ctx context.Context, datasetID string) (*ExportFile, error) {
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

	book := excelize.NewFile()
	defer book.Close()
	headerStyle, _ := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#F1F3F6"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	usedNames := map[string]bool{}
	imageCache := map[string][]byte{}
	first := true
	for sheetIndex, sheet := range dataset.Sheets {
		sheetName := uniqueExportSheetName(sheet.Name, sheetIndex, usedNames)
		if first {
			if err := book.SetSheetName("Sheet1", sheetName); err != nil {
				return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
			}
			first = false
		} else if _, err := book.NewSheet(sheetName); err != nil {
			return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
		if err := writeExportSheet(ctx, book, sheetName, sheet, headerStyle, imageCache); err != nil {
			return nil, err
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "生成导出工作簿失败")
	}
	fileName := exportDatasetFileName(dataset.FileName)
	return &ExportFile{
		FileBase64: base64.StdEncoding.EncodeToString(buffer.Bytes()),
		FileName:   fileName,
	}, nil
}

func writeExportSheet(
	ctx context.Context, book *excelize.File, sheetName string, sheet DatasetSheet,
	headerStyle int, imageCache map[string][]byte,
) error {
	for col, column := range sheet.Columns {
		axis, _ := excelize.CoordinatesToCellName(col+1, 1)
		if err := book.SetCellStr(sheetName, axis, column.Label); err != nil {
			return gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
	}
	if len(sheet.Columns) > 0 {
		start, _ := excelize.CoordinatesToCellName(1, 1)
		end, _ := excelize.CoordinatesToCellName(len(sheet.Columns), 1)
		if err := book.SetCellStyle(sheetName, start, end, headerStyle); err != nil {
			return gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
		_ = book.SetPanes(sheetName, &excelize.Panes{
			Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft",
		})
	}
	widths := make([]float64, len(sheet.Columns))
	for col, column := range sheet.Columns {
		widths[col] = displayWidth(column.Label) + 2
	}
	for rowIndex, row := range sheet.Rows {
		excelRow := rowIndex + 2
		maxImages := 0
		for col, cell := range row.Cells {
			columnIndex := col + 1
			axis, _ := excelize.CoordinatesToCellName(columnIndex, excelRow)
			if cell.Text != "" {
				if err := book.SetCellStr(sheetName, axis, cell.Text); err != nil {
					return gerror.NewCode(consts.CodeBadRequest, err.Error())
				}
				if width := displayWidth(cell.Text) + 1; width > widths[col] && col < len(widths) {
					widths[col] = width
				}
			}
			if len(cell.Images) > 0 {
				maxImages = max(maxImages, len(cell.Images))
				if col < len(widths) && widths[col] < 16 {
					widths[col] = 16
				}
				for imageIndex, ref := range cell.Images {
					data, ok := imageCache[ref.FileID]
					if !ok {
						content, _, _, err := filesvc.ReadFileContent(ctx, ref.FileID)
						if err != nil {
							continue
						}
						data = content
						imageCache[ref.FileID] = content
					}
					extension := strings.ToLower(path.Ext(ref.Name))
					if extension == "" {
						extension = extensionFromContentType(ref.ContentType)
					}
					switch extension {
					case ".bmp", ".emf", ".emz", ".gif", ".ico", ".jpeg", ".jpg", ".png", ".svg", ".tif", ".tiff", ".wmf", ".wmz":
					default:
						continue
					}
					scale := exportImageScale(data)
					if err := book.AddPictureFromBytes(sheetName, axis, &excelize.Picture{
						Extension: extension,
						File:      data,
						Format: &excelize.GraphicOptions{
							OffsetX: 2, OffsetY: imageIndex * 60, ScaleX: scale, ScaleY: scale,
							Positioning: "oneCell",
						},
					}); err != nil {
						continue
					}
				}
			}
		}
		if maxImages > 0 {
			if err := book.SetRowHeight(sheetName, excelRow, float64(maxImages)*45); err != nil {
				return gerror.NewCode(consts.CodeBadRequest, err.Error())
			}
		}
	}
	for col, width := range widths {
		if width > 48 {
			width = 48
		}
		if width < 8 {
			width = 8
		}
		columnName, _ := excelize.ColumnNumberToName(col + 1)
		if err := book.SetColWidth(sheetName, columnName, columnName, width); err != nil {
			return gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
	}
	return nil
}

func uniqueExportSheetName(name string, index int, used map[string]bool) string {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case '[', ']', ':', '*', '?', '/', '\\':
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	cleaned = strings.Trim(cleaned, "'")
	if cleaned == "" {
		cleaned = "Sheet" + strconv.Itoa(index+1)
	}
	runes := []rune(cleaned)
	if len(runes) > 31 {
		runes = runes[:31]
	}
	base := string(runes)
	candidate := base
	for suffix := 2; used[strings.ToLower(candidate)]; suffix++ {
		suffixText := " (" + digits(suffix) + ")"
		if len([]rune(base))+len([]rune(suffixText)) > 31 {
			candidate = string([]rune(base)[:31-len([]rune(suffixText))]) + suffixText
		} else {
			candidate = base + suffixText
		}
	}
	used[strings.ToLower(candidate)] = true
	return candidate
}

func digits(value int) string {
	if value == 0 {
		return "0"
	}
	buf := make([]byte, 0, 8)
	for value > 0 {
		buf = append([]byte{byte('0' + value%10)}, buf...)
		value /= 10
	}
	return string(buf)
}

func exportDatasetFileName(fileName string) string {
	base := strings.TrimSuffix(path.Base(strings.TrimSpace(fileName)), path.Ext(fileName))
	if base == "" || base == "." {
		base = "解析数据"
	}
	return base + "-解析数据.xlsx"
}

func displayWidth(value string) float64 {
	width := 0.0
	for _, r := range value {
		if r > 127 {
			width += 2
		} else {
			width += 1
		}
	}
	return width
}

func exportImageScale(data []byte) float64 {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return 0.25
	}
	scale := math.Min(1, math.Min(96/float64(config.Width), 72/float64(config.Height)))
	if scale < 0.05 {
		return 0.05
	}
	return scale
}

func extensionFromContentType(contentType string) string {
	lower := strings.ToLower(strings.TrimSpace(contentType))
	switch {
	case strings.Contains(lower, "png"):
		return ".png"
	case strings.Contains(lower, "jpeg"), strings.Contains(lower, "jpg"):
		return ".jpeg"
	case strings.Contains(lower, "gif"):
		return ".gif"
	default:
		return ".png"
	}
}
