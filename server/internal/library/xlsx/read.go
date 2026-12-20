package xlsx

// SheetRow 保留 Excel 的显示文本与原始值；业务导入通过导入解析引擎填充该结构。
type SheetRow struct {
	Text []string
	Raw  []string
}
