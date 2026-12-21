package v1

import "github.com/gogf/gf/v2/frame/g"

// ParseImportWorkbookReq 上传 Excel 工作簿并探测结构（multipart 字段名 file）。
type ParseImportWorkbookReq struct {
	g.Meta `path:"/import-parse/sessions" method:"post" tags:"ImportParse" summary:"上传 Excel 并探测导入结构"`
}

type ParseImportWorkbookRes struct {
	SessionID string             `json:"sessionId"`
	FileName  string             `json:"fileName"`
	FileSize  int64              `json:"fileSize"`
	Sheets    []ImportParseSheet `json:"sheets"`
}

type ImportParseSheet struct {
	Index          int      `json:"index"`
	Name           string   `json:"name"`
	Hidden         bool     `json:"hidden"`
	RowCount       int      `json:"rowCount"`
	ColumnCount    int      `json:"columnCount"`
	Included       bool     `json:"included"`
	HeaderStartRow int      `json:"headerStartRow"`
	HeaderEndRow   int      `json:"headerEndRow"`
	DataStartRow   int      `json:"dataStartRow"`
	FillMerged     bool     `json:"fillMerged"`
	Confidence     string   `json:"confidence"`
	Reasons        []string `json:"reasons"`
	Headers        []string `json:"headers"`
	Summary        bool     `json:"summary"`
}

type ImportParseColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type ImportParseImage struct {
	FileId      string `json:"fileId"`
	Url         string `json:"url"`
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
}

// ImportParseCell 是一个单元格：文本与图片放在一起，空单元格为 null。
type ImportParseCell struct {
	Text   string             `json:"text,omitempty"`
	Images []ImportParseImage `json:"images,omitempty"`
}

// ImportParseRow 的 Cells 与所在 workSheet 的 Columns 按顺序一一对应，长度一致。
type ImportParseRow struct {
	ExcelRow int                `json:"excelRow"`
	Cells    []*ImportParseCell `json:"cells"`
	Flags    []string           `json:"flags"`
}

// ImportParseSheetSetting 是用户确认后的单表设置。
type ImportParseSheetSetting struct {
	Index          int  `json:"index" p:"工作表序号" v:"min:0|max:99999"`
	Included       bool `json:"included" p:"是否导入"`
	HeaderStartRow int  `json:"headerStartRow" p:"表头起始行" v:"min:0|max:1000000"`
	HeaderEndRow   int  `json:"headerEndRow" p:"表头结束行" v:"min:0|max:1000000"`
	DataStartRow   int  `json:"dataStartRow" p:"数据起始行" v:"min:1|max:1000000"`
	FillMerged     bool `json:"fillMerged" p:"合并单元格填充"`
}

type ImportParseMergeOverride struct {
	SheetIndex  int    `json:"sheetIndex" p:"工作表序号" v:"min:0|max:99999"`
	ColumnIndex int    `json:"columnIndex" p:"列序号" v:"min:0|max:100000"`
	Action      string `json:"action" p:"操作" v:"in:ignore,separate,map"`
	TargetLabel string `json:"targetLabel" p:"目标列名" v:"max-length:255"`
}

type PreviewImportDatasetReq struct {
	g.Meta             `path:"/import-parse/sessions/{sessionId}/previews" method:"post" tags:"ImportParse" summary:"按设置生成可查看的结构化数据预览"`
	SessionID          string                     `json:"sessionId" in:"path" p:"解析会话 ID" v:"required|max-length:64"`
	Sheets             []ImportParseSheetSetting  `json:"sheets" p:"工作表设置" v:"required"`
	MergeSheets        bool                       `json:"mergeSheets" p:"合并工作表"`
	ExcludeSummaryRows bool                       `json:"excludeSummaryRows" p:"排除合计行"`
	MergeOverrides     []ImportParseMergeOverride `json:"mergeOverrides" p:"合并列覆盖"`
}

type PreviewImportDatasetRes = ImportParseDatasetView

type ConfirmImportDatasetReq struct {
	g.Meta     `path:"/import-parse/datasets/{datasetId}/confirms" method:"post" tags:"ImportParse" summary:"确认预览数据集并开始导入"`
	DatasetID  string `json:"datasetId" in:"path" p:"数据集 ID" v:"required|max-length:64"`
	SheetIndex int    `json:"sheetIndex" in:"query" p:"工作表序号" v:"min:0|max:99999"`
	Page       int    `json:"page" in:"query" p:"页码" v:"min:1|max:100000"`
	PageSize   int    `json:"pageSize" in:"query" p:"每页条数" v:"min:1|max:500"`
}

type ConfirmImportDatasetRes = ImportParseDatasetView

type GetImportDatasetReq struct {
	g.Meta     `path:"/import-parse/datasets/{datasetId}" method:"get" tags:"ImportParse" summary:"查看内存中的结构化导入数据集"`
	DatasetID  string `json:"datasetId" in:"path" p:"数据集 ID" v:"required|max-length:64"`
	SheetIndex int    `json:"sheetIndex" in:"query" p:"工作表序号" v:"min:0|max:99999"`
	Page       int    `json:"page" in:"query" p:"页码" v:"min:1|max:100000"`
	PageSize   int    `json:"pageSize" in:"query" p:"每页条数" v:"min:1|max:500"`
}

type GetImportDatasetRes = ImportParseDatasetView

type ExportImportDatasetReq struct {
	g.Meta    `path:"/import-parse/datasets/{datasetId}/exports" method:"post" tags:"ImportParse" summary:"导出解析数据 Excel"`
	DatasetID string `json:"datasetId" in:"path" p:"数据集 ID" v:"required|max-length:64"`
}

type ExportImportDatasetRes struct {
	FileBase64 string `json:"fileBase64"`
	FileName   string `json:"fileName"`
}

type ImportParseWarning struct {
	Sheet   string `json:"sheet"`
	Row     int    `json:"row"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ImportParseReport struct {
	SheetTotal    int                  `json:"sheetTotal"`
	SheetIncluded int                  `json:"sheetIncluded"`
	RowTotal      int                  `json:"rowTotal"`
	BlankRows     int                  `json:"blankRows"`
	SummaryRows   int                  `json:"summaryRows"`
	WarningCount  int                  `json:"warningCount"`
	DurationMs    int64                `json:"durationMs"`
	Warnings      []ImportParseWarning `json:"warnings"`
}

type ImportParseColumnProfile struct {
	Type       string   `json:"type"`
	NonEmpty   int      `json:"nonEmpty"`
	Total      int      `json:"total"`
	Unique     int      `json:"unique"`
	ImageCount int      `json:"imageCount"`
	Samples    []string `json:"samples"`
}

type ImportParseMergeSourceProfile struct {
	Type     string   `json:"type"`
	NonEmpty int      `json:"nonEmpty"`
	Unique   int      `json:"unique"`
	Samples  []string `json:"samples"`
}

type ImportParseMergeSource struct {
	ColumnIndex int                           `json:"columnIndex"`
	SourceLabel string                        `json:"sourceLabel"`
	TargetKey   string                        `json:"targetKey"`
	TargetLabel string                        `json:"targetLabel"`
	Match       string                        `json:"match"`
	Confidence  float64                       `json:"confidence"`
	Profile     ImportParseMergeSourceProfile `json:"profile"`
}

type ImportParseMergeSheet struct {
	SheetIndex int                      `json:"sheetIndex"`
	SheetName  string                   `json:"sheetName"`
	RowCount   int                      `json:"rowCount"`
	Columns    []ImportParseMergeSource `json:"columns"`
}

type ImportParseMergeColumn struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	FilledRows  int      `json:"filledRows"`
	TotalRows   int      `json:"totalRows"`
	Type        string   `json:"type"`
	Unique      int      `json:"unique"`
	ImageCount  int      `json:"imageCount"`
	Samples     []string `json:"samples"`
	SourceCount int      `json:"sourceCount"`
	Warnings    []string `json:"warnings"`
}

type ImportParseMergePlan struct {
	Sheets        []ImportParseMergeSheet  `json:"sheets"`
	Columns       []ImportParseMergeColumn `json:"columns"`
	SheetCount    int                      `json:"sheetCount"`
	TemplateCount int                      `json:"templateCount"`
	IgnoredCount  int                      `json:"ignoredCount"`
}

type ImportParseDatasetSheet struct {
	Index    int                        `json:"index"`
	Name     string                     `json:"name"`
	RowCount int                        `json:"rowCount"`
	Columns  []ImportParseColumn        `json:"columns"`
	Profiles []ImportParseColumnProfile `json:"profiles"`
}

type ImportParseDatasetView struct {
	DatasetID        string                    `json:"datasetId"`
	FileName         string                    `json:"fileName"`
	FileSize         int64                     `json:"fileSize"`
	CreatedAt        string                    `json:"createdAt"`
	Report           ImportParseReport         `json:"report"`
	Sheets           []ImportParseDatasetSheet `json:"sheets"`
	ActiveSheetIndex int                       `json:"activeSheetIndex"`
	Confirmed        bool                      `json:"confirmed"`
	Merged           bool                      `json:"merged"`
	MergePlan        *ImportParseMergePlan     `json:"mergePlan,omitempty"`
	Rows             []ImportParseRow          `json:"rows"`
	Page             int                       `json:"page"`
	PageSize         int                       `json:"pageSize"`
	TotalRows        int                       `json:"totalRows"`
}
