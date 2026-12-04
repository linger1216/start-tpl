package xlsx

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// MergeExcelWorkbooks 以模板工作表为母版,追加所有子任务非空数据行。
//
// 模板与每个子工作簿必须存在同名工作表,列数与 dataStartRow 之前的表头完全一致。
func MergeExcelWorkbooks(
	template []byte, children [][]byte, sheetName string, dataStartRow int,
) ([]byte, error) {
	if dataStartRow < 1 || dataStartRow > MaxRows {
		return nil, fmt.Errorf("数据起始行必须是 1 到 %d 之间的整数", MaxRows)
	}
	if len(children) > MaxChildFiles {
		return nil, errors.New("参与汇总的文件过多")
	}
	base, err := openWorkbook(template)
	if err != nil {
		return nil, err
	}
	defer base.Close()
	if err = requireSheet(base, sheetName); err != nil {
		return nil, err
	}
	baseRows, err := readSheetMatrix(base, sheetName)
	if err != nil {
		return nil, err
	}
	baseColumns, err := matrixColumns(baseRows)
	if err != nil {
		return nil, err
	}
	if dataStartRow > len(baseRows) || rowIsEmpty(baseRows[dataStartRow-1]) {
		return nil, errors.New("模板缺少样例数据行,无法推导样式")
	}
	if err = assertDataRegionPlain(base, sheetName, dataStartRow); err != nil {
		return nil, err
	}
	baseHeaders := headerRowsOf(baseRows, dataStartRow, baseColumns)

	rows := make([][]any, 0)
	for childIndex, childBytes := range children {
		child, openErr := openWorkbook(childBytes)
		if openErr != nil {
			return nil, openErr
		}
		if err = requireSheet(child, sheetName); err != nil {
			child.Close()
			return nil, err
		}
		if err = assertDataRegionPlain(child, sheetName, dataStartRow); err != nil {
			child.Close()
			return nil, err
		}
		childRows, readErr := readSheetMatrix(child, sheetName)
		child.Close()
		if readErr != nil {
			return nil, readErr
		}
		childColumns, columnErr := matrixColumns(childRows)
		if columnErr != nil {
			return nil, columnErr
		}
		if childColumns != baseColumns ||
			!equalHeaderRows(baseHeaders, headerRowsOf(childRows, dataStartRow, childColumns)) {
			return nil, fmt.Errorf("上传文件 %d 的工作表结构与模板不一致", childIndex+1)
		}
		for rowIndex := dataStartRow - 1; rowIndex < len(childRows); rowIndex++ {
			if rowIsEmpty(childRows[rowIndex]) {
				continue
			}
			rows = append(rows, childRows[rowIndex])
		}
	}
	if len(rows) > MaxRows-dataStartRow+1 {
		return nil, errors.New("汇总数据超过行数上限")
	}
	exemplarStyles, exemplarHeight := exemplarStylesOf(base, sheetName, dataStartRow, baseColumns)
	for rowNumber := len(baseRows); rowNumber >= dataStartRow; rowNumber-- {
		if err = base.RemoveRow(sheetName, rowNumber); err != nil {
			return nil, errors.New("工作簿结构无效")
		}
	}
	for index, row := range rows {
		rowNumber := dataStartRow + index
		for columnIndex := 0; columnIndex < baseColumns; columnIndex++ {
			var value any
			if columnIndex < len(row) {
				value = row[columnIndex]
			}
			axis, axisErr := excelize.CoordinatesToCellName(columnIndex+1, rowNumber)
			if axisErr != nil {
				return nil, axisErr
			}
			if !isEmptyCell(value) {
				if err = setCellValue(base, sheetName, axis, value); err != nil {
					return nil, err
				}
			}
			if exemplarStyles[columnIndex] > 0 {
				if styleErr := base.SetCellStyle(sheetName, axis, axis, exemplarStyles[columnIndex]); styleErr != nil {
					return nil, styleErr
				}
			}
		}
		if exemplarHeight > 0 {
			if heightErr := base.SetRowHeight(sheetName, rowNumber, exemplarHeight); heightErr != nil {
				return nil, heightErr
			}
		}
	}
	buffer, err := base.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	if buffer.Len() > MaxFileBytes {
		return nil, errors.New("汇总工作簿超过 5 MB")
	}
	return buffer.Bytes(), nil
}

// readSheetMatrix 读取工作表并保留数字/布尔的类型。
func readSheetMatrix(book *excelize.File, sheet string) ([][]any, error) {
	if err := enforceSheetDimension(book, sheet); err != nil {
		return nil, err
	}
	rawRows, err := book.GetRows(sheet, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, errors.New("工作表数据无效")
	}
	if len(rawRows) > MaxRows {
		return nil, errors.New("工作表行列超过限制")
	}
	rows := make([][]any, len(rawRows))
	for rowIndex, rawRow := range rawRows {
		row := make([]any, len(rawRow))
		for columnIndex, raw := range rawRow {
			if raw == "" {
				continue
			}
			axis, axisErr := excelize.CoordinatesToCellName(columnIndex+1, rowIndex+1)
			if axisErr != nil {
				row[columnIndex] = raw
				continue
			}
			cellType, typeErr := book.GetCellType(sheet, axis)
			if typeErr != nil {
				row[columnIndex] = raw
				continue
			}
			switch cellType {
			case excelize.CellTypeNumber:
				number, parseErr := strconv.ParseFloat(raw, 64)
				if parseErr == nil {
					row[columnIndex] = number
					continue
				}
				row[columnIndex] = raw
			case excelize.CellTypeBool:
				row[columnIndex] = raw == "1" || strings.EqualFold(raw, "true")
			default:
				row[columnIndex] = raw
			}
		}
		rows[rowIndex] = row
	}
	return rows, nil
}

func matrixColumns(rows [][]any) (int, error) {
	columns := 0
	for _, row := range rows {
		if len(row) > columns {
			columns = len(row)
		}
	}
	if columns > MaxColumns {
		return 0, errors.New("工作表行列超过限制")
	}
	if columns == 0 {
		return 0, errors.New("工作表没有数据")
	}
	return columns, nil
}

func headerRowsOf(rows [][]any, dataStartRow, columns int) [][]string {
	if dataStartRow <= 1 {
		return nil
	}
	headerCount := dataStartRow - 1
	headers := make([][]string, headerCount)
	for rowIndex := 0; rowIndex < headerCount; rowIndex++ {
		header := make([]string, columns)
		if rowIndex < len(rows) {
			for columnIndex := 0; columnIndex < columns; columnIndex++ {
				if columnIndex < len(rows[rowIndex]) {
					header[columnIndex] = headerValue(rows[rowIndex][columnIndex])
				}
			}
		}
		headers[rowIndex] = header
	}
	return headers
}

func headerValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	if boolean, ok := value.(bool); ok {
		if boolean {
			return "TRUE"
		}
		return "FALSE"
	}
	if number, ok := numberValue(value); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return fmt.Sprint(value)
}

func equalHeaderRows(left, right [][]string) bool {
	if len(left) != len(right) {
		return false
	}
	for rowIndex := range left {
		if len(left[rowIndex]) != len(right[rowIndex]) {
			return false
		}
		for columnIndex := range left[rowIndex] {
			if left[rowIndex][columnIndex] != right[rowIndex][columnIndex] {
				return false
			}
		}
	}
	return true
}

func rowIsEmpty(row []any) bool {
	for _, value := range row {
		if !isEmptyCell(value) {
			return false
		}
	}
	return true
}

func exemplarStylesOf(
	book *excelize.File, sheet string, dataStartRow, columns int,
) ([]int, float64) {
	styles := make([]int, columns)
	for columnIndex := 0; columnIndex < columns; columnIndex++ {
		axis, err := excelize.CoordinatesToCellName(columnIndex+1, dataStartRow)
		if err != nil {
			continue
		}
		style, styleErr := book.GetCellStyle(sheet, axis)
		if styleErr == nil {
			styles[columnIndex] = style
		}
	}
	height, _ := book.GetRowHeight(sheet, dataStartRow)
	return styles, height
}

// assertDataRegionPlain 拒绝数据区内的合并单元格、数据验证与条件格式。
func assertDataRegionPlain(book *excelize.File, sheet string, dataStartRow int) error {
	merges, err := book.GetMergeCells(sheet)
	if err != nil {
		return errors.New("工作簿结构无效")
	}
	for index := range merges {
		row, rowErr := cellRowOf(merges[index].GetEndAxis())
		if rowErr == nil && row >= dataStartRow {
			return errors.New("数据区不能包含合并单元格")
		}
	}
	validations, err := book.GetDataValidations(sheet)
	if err != nil {
		return errors.New("工作簿结构无效")
	}
	for _, validation := range validations {
		if sqrefRowsAtOrAfter(validation.Sqref, dataStartRow) {
			return errors.New("数据区不能包含数据验证")
		}
	}
	formats, err := book.GetConditionalFormats(sheet)
	if err != nil {
		return errors.New("工作簿结构无效")
	}
	for sqref := range formats {
		if sqrefRowsAtOrAfter(sqref, dataStartRow) {
			return errors.New("数据区不能包含条件格式")
		}
	}
	return nil
}

func sqrefRowsAtOrAfter(sqref string, dataStartRow int) bool {
	for _, part := range strings.Fields(sqref) {
		segments := strings.SplitN(part, ":", 2)
		row, err := cellRowOf(segments[len(segments)-1])
		if err == nil && row >= dataStartRow {
			return true
		}
	}
	return false
}

func cellRowOf(axis string) (int, error) {
	_, row, err := excelize.CellNameToCoordinates(axis)
	return row, err
}
