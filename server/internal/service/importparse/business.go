package importparse

import (
	"encoding/base64"
	"errors"
	"strconv"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/xlsx"
)

// BusinessRow 是业务 Excel 导入从导入解析引擎读取到的一行（保留显示值与原始值）。
type BusinessRow struct {
	Index int
	Text  []string
	Raw   []string
}

// BusinessSheet 是一张工作表按原样读取后的行数据。
type BusinessSheet struct {
	Name        string
	Hidden      bool
	RowCount    int
	ColumnCount int
	Rows        []BusinessRow
}

// BusinessWorkbook 是供数据系统、任务闭环等业务导入复用的解析结果。
// 业务层不需要感知导入解析的会话/预览/图片上传，只消费行数据即可。
type BusinessWorkbook struct {
	Sheets []BusinessSheet
}

// FindSheet 按名称查找工作表，错误文案与原有导入路径保持一致。
func (w *BusinessWorkbook) FindSheet(name string) (*BusinessSheet, error) {
	for index := range w.Sheets {
		if w.Sheets[index].Name == name {
			return &w.Sheets[index], nil
		}
	}
	return nil, errors.New("工作簿里找不到「" + name + "」工作表")
}

// SheetNames 返回工作簿内全部工作表名（含隐藏表）。
func (w *BusinessWorkbook) SheetNames() []string {
	names := make([]string, 0, len(w.Sheets))
	for _, sheet := range w.Sheets {
		names = append(names, sheet.Name)
	}
	return names
}

// ParseBusinessWorkbook 用导入解析引擎的同一套安全预检和读取规则加载业务工作簿。
func ParseBusinessWorkbook(file []byte, limit xlsx.Limit) (*BusinessWorkbook, error) {
	book, err := xlsx.OpenWorkbookForImport(file, excelize.Options{
		ShortDatePattern: "yyyy-mm-dd",
		LongDatePattern:  "yyyy-mm-dd",
		LongTimePattern:  "hh:mm:ss",
	}, limit)
	if err != nil {
		return nil, err
	}
	defer book.Close()

	result := &BusinessWorkbook{Sheets: make([]BusinessSheet, 0, len(book.GetSheetList()))}
	for _, name := range book.GetSheetList() {
		sheet, err := readBusinessSheet(book, name, limit)
		if err != nil {
			return nil, err
		}
		result.Sheets = append(result.Sheets, sheet)
	}
	return result, nil
}

// ParseBusinessWorkbookBase64 与 ParseBusinessWorkbook 相同，入参为 base64 文本。
func ParseBusinessWorkbookBase64(fileBase64 string, limit xlsx.Limit) (*BusinessWorkbook, error) {
	if int64(len(fileBase64)) > (limit.FileBytes/3+1)*4+8 {
		return nil, errors.New("文件编码或大小无效")
	}
	buffer, err := base64.StdEncoding.DecodeString(fileBase64)
	if err != nil || len(buffer) == 0 {
		return nil, errors.New("文件编码或大小无效")
	}
	if int64(len(buffer)) > limit.FileBytes {
		return nil, errors.New("文件大小无效，最大 " + strconv.FormatInt(limit.FileBytes/(1024*1024), 10) + " MB")
	}
	return ParseBusinessWorkbook(buffer, limit)
}

// ParseBusinessSheet 解析并返回指定名称的工作表，供业务导入直接按表读取。
func ParseBusinessSheet(file []byte, limit xlsx.Limit, sheetName string) (*BusinessSheet, error) {
	workbook, err := ParseBusinessWorkbook(file, limit)
	if err != nil {
		return nil, err
	}
	return workbook.FindSheet(sheetName)
}

// ParseBusinessSheetBase64 是 ParseBusinessSheet 的 base64 入参版本。
func ParseBusinessSheetBase64(fileBase64 string, limit xlsx.Limit, sheetName string) (*BusinessSheet, error) {
	workbook, err := ParseBusinessWorkbookBase64(fileBase64, limit)
	if err != nil {
		return nil, err
	}
	return workbook.FindSheet(sheetName)
}

func readBusinessSheet(book *excelize.File, name string, limit xlsx.Limit) (BusinessSheet, error) {
	sheet := BusinessSheet{Name: name, Rows: []BusinessRow{}}
	if err := xlsx.EnforceSheetDimensionLimit(book, name, limit); err != nil {
		return sheet, err
	}
	visible, err := book.GetSheetVisible(name)
	sheet.Hidden = err == nil && !visible
	rows, err := book.Rows(name)
	if err != nil {
		return sheet, errors.New("无法读取工作表")
	}
	defer rows.Close()
	rawRows, err := book.Rows(name)
	if err != nil {
		return sheet, errors.New("无法读取工作表")
	}
	defer rawRows.Close()
	rowNumber := 0
	for rows.Next() {
		rowNumber++
		if limit.RowLimit > 0 && rowNumber > limit.RowLimit {
			return sheet, errors.New("工作表行列超过限制")
		}
		text, readErr := rows.Columns(excelize.Options{RawCellValue: false})
		if readErr != nil || !rawRows.Next() {
			return sheet, errors.New("工作表数据无效")
		}
		raw, readErr := rawRows.Columns(excelize.Options{RawCellValue: true})
		if readErr != nil {
			return sheet, errors.New("工作表数据无效")
		}
		if limit.ColumnLimit > 0 && (len(text) > limit.ColumnLimit || len(raw) > limit.ColumnLimit) {
			return sheet, errors.New("工作表行列超过限制")
		}
		if len(text) > sheet.ColumnCount {
			sheet.ColumnCount = len(text)
		}
		if len(raw) > sheet.ColumnCount {
			sheet.ColumnCount = len(raw)
		}
		sheet.Rows = append(sheet.Rows, BusinessRow{
			Index: rowNumber, Text: append([]string{}, text...), Raw: append([]string{}, raw...),
		})
	}
	if rows.Error() != nil {
		return sheet, errors.New("工作表数据无效")
	}
	sheet.RowCount = rowNumber
	return sheet, nil
}
