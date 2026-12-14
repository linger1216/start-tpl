package xlsx

import (
	"errors"

	"github.com/xuri/excelize/v2"
)

type SheetRow struct {
	Text []string
	Raw  []string
}

// ReadSheet provides Excel row numbers, displayed text and raw cell contents.
// Raw values let numeric consumers bypass filters that round or decorate output.
func ReadSheet(buffer []byte, sheetName string, visit func(row int, cells SheetRow)) error {
	return ReadSheetLimit(buffer, sheetName, DefaultLimit, visit)
}

// ReadSheetLimit 同 ReadSheet,但按调用方给的大小限制解析(原始数据导入用 ImportLimit)。
func ReadSheetLimit(buffer []byte, sheetName string, limit Limit, visit func(row int, cells SheetRow)) error {
	book, err := openWorkbookWithOptions(
		buffer,
		excelize.Options{ShortDatePattern: "yyyy-mm-dd", LongDatePattern: "yyyy-mm-dd", LongTimePattern: "hh:mm:ss"},
		limit,
	)
	if err != nil {
		return err
	}
	defer book.Close()
	if err = requireSheet(book, sheetName); err != nil {
		return err
	}
	if err = enforceSheetDimensionLimit(book, sheetName, limit); err != nil {
		return err
	}
	rows, err := book.Rows(sheetName)
	if err != nil {
		return errors.New("无法读取工作表")
	}
	defer rows.Close()
	rawRows, err := book.Rows(sheetName)
	if err != nil {
		return errors.New("无法读取工作表")
	}
	defer rawRows.Close()
	for row := 1; rows.Next(); row++ {
		if limit.RowLimit > 0 && row > limit.RowLimit {
			return errors.New("工作表行列超过限制")
		}
		cells, readErr := rows.Columns(excelize.Options{RawCellValue: false})
		if readErr != nil || !rawRows.Next() {
			return errors.New("工作表数据无效")
		}
		raw, readErr := rawRows.Columns(excelize.Options{RawCellValue: true})
		if readErr != nil {
			return errors.New("工作表数据无效")
		}
		if limit.ColumnLimit > 0 && (len(cells) > limit.ColumnLimit || len(raw) > limit.ColumnLimit) {
			return errors.New("工作表行列超过限制")
		}
		visit(row, SheetRow{Text: cells, Raw: raw})
	}
	if rows.Error() != nil {
		return errors.New("工作表数据无效")
	}
	return nil
}
