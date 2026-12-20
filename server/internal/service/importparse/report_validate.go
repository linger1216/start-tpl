package importparse

import (
	"errors"
	"slices"

	"stacktpl/server/internal/library/xlsx"
)

// ValidateReportWorkbookUpload 校验上传的填报工作簿与模板结构一致（sheet、列数、表头、数据区）。
// 业务层无需感知导入解析细节；解析与安全预检统一走 ParseBusinessWorkbook。
func ValidateReportWorkbookUpload(template, uploaded []byte, sheetName string, dataStartRow int) error {
	if dataStartRow < 1 || dataStartRow > xlsx.MaxRows {
		return errors.New("数据起始行必须是正整数")
	}
	templateBook, err := ParseBusinessWorkbook(template, xlsx.DefaultLimit)
	if err != nil {
		return err
	}
	templateSheet, err := templateBook.FindSheet(sheetName)
	if err != nil {
		return err
	}
	if dataStartRow > len(templateSheet.Rows) {
		return errors.New("模板缺少样例数据行,无法推导样式")
	}
	columns := templateSheet.ColumnCount
	if columns == 0 {
		return errors.New("工作表没有数据")
	}
	if columns > xlsx.MaxColumns {
		return errors.New("工作表行列超过限制")
	}
	templateHeaders := reportHeaderRows(templateSheet.Rows, dataStartRow, columns)
	if uploaded == nil {
		return nil
	}
	uploadedBook, err := ParseBusinessWorkbook(uploaded, xlsx.DefaultLimit)
	if err != nil {
		return err
	}
	uploadedSheet, err := uploadedBook.FindSheet(sheetName)
	if err != nil {
		return err
	}
	if uploadedSheet.ColumnCount != columns ||
		!slices.EqualFunc(templateHeaders, reportHeaderRows(uploadedSheet.Rows, dataStartRow, columns), slices.Equal) {
		return errors.New("上传文件的工作表结构与模板不一致")
	}
	dataRows := 0
	for _, row := range uploadedSheet.Rows {
		if row.Index < dataStartRow {
			continue
		}
		if !reportRowEmpty(row.Raw) {
			dataRows++
		}
	}
	if dataRows > xlsx.MaxRows-dataStartRow+1 {
		return errors.New("汇总数据超过行数上限")
	}
	return nil
}

func reportHeaderRows(rows []BusinessRow, dataStartRow, columns int) [][]string {
	if dataStartRow <= 1 {
		return nil
	}
	headers := make([][]string, dataStartRow-1)
	for index := range headers {
		header := make([]string, columns)
		if index < len(rows) {
			for col := 0; col < columns && col < len(rows[index].Raw); col++ {
				header[col] = rows[index].Raw[col]
			}
		}
		headers[index] = header
	}
	return headers
}

func reportRowEmpty(row []string) bool {
	for _, value := range row {
		if value != "" {
			return false
		}
	}
	return true
}
