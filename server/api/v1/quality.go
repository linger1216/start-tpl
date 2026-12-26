package v1

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
)

type QualityCaseItem struct {
	Id           string `json:"id"`
	Title        string `json:"title"`
	Checks       string `json:"checks"`
	Standard     string `json:"standard"`
	LatestStatus string `json:"latestStatus"`
	LatestReason string `json:"latestReason"`
}

type QualityCategoryItem struct {
	Category       string            `json:"category"`
	Name           string            `json:"name"`
	Standard       string            `json:"standard"`
	Total          int               `json:"total"`
	Passed         int               `json:"passed"`
	Failed         int               `json:"failed"`
	Unverified     int               `json:"unverified"`
	InventoryTotal int               `json:"inventoryTotal"`
	Cases          []QualityCaseItem `json:"cases"`
}

type QualityInventoryItem struct {
	Id           string `json:"id"`
	Category     string `json:"category"`
	Source       string `json:"source"`
	File         string `json:"file"`
	Name         string `json:"name"`
	Title        string `json:"title"`
	LatestStatus string `json:"latestStatus"`
	RunCount     int    `json:"runCount"`
	FailCount    int    `json:"failCount"`
}

type QualityRunItem struct {
	CommonDto
	TriggerScope        string  `json:"triggerScope"`
	RunStatus           string  `json:"runStatus"`
	TotalCount          int     `json:"totalCount"`
	PassedCount         int     `json:"passedCount"`
	FailedCount         int     `json:"failedCount"`
	UnverifiedCount     int     `json:"unverifiedCount"`
	DurationMs          int     `json:"durationMs"`
	ErrorMessage        string  `json:"errorMessage"`
	ProgressTotal       int     `json:"progressTotal"`
	ProgressDone        int     `json:"progressDone"`
	CurrentCaseId       string  `json:"currentCaseId"`
	CurrentCaseCategory string  `json:"currentCaseCategory"`
	CurrentCaseTitle    string  `json:"currentCaseTitle"`
	ProgressDetail      string  `json:"progressDetail"`
	StartedAt           *string `json:"startedAt"`
	FinishedAt          *string `json:"finishedAt"`
}

type QualityRunDetailItem struct {
	QualityRunItem
	Report json.RawMessage `json:"report,omitempty"`
}

type QualityKnowledgeItem struct {
	File    string `json:"file"`
	Case    string `json:"case"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type GetQualityCatalogReq struct {
	g.Meta `path:"/quality/catalog" method:"get" tags:"Quality" summary:"质量用例目录与最近结果"`
}

type QualityCatalogRes struct {
	Categories     []QualityCategoryItem  `json:"categories"`
	Inventory      []QualityInventoryItem `json:"inventory"`
	InventoryTotal int                    `json:"inventoryTotal"`
	KnowledgeTotal int                    `json:"knowledgeTotal"`
	LatestRun      *QualityRunItem        `json:"latestRun"`
}

type ListQualityRunsReq struct {
	g.Meta   `path:"/quality/runs" method:"get" tags:"Quality" summary:"质量运行记录"`
	Page     int `json:"page" in:"query" p:"页码" v:"min:0"`
	PageSize int `json:"pageSize" in:"query" p:"每页条数" v:"between:0,100"`
}

type ListQualityRunsRes struct {
	Rows  []QualityRunItem `json:"rows"`
	Total int              `json:"total"`
}

type GetQualityRunReq struct {
	g.Meta `path:"/quality/runs/{id}" method:"get" tags:"Quality" summary:"质量运行详情"`
	Id     string `json:"id" in:"path" p:"运行 ID" v:"required|max-length:36"`
}

type GetQualityRunRes = QualityRunDetailItem

type StartQualityRunReq struct {
	g.Meta     `path:"/quality/runs" method:"post" tags:"Quality" summary:"发起质量测试"`
	Categories []string `json:"categories" p:"质量类别列表"`
	Cases      []string `json:"cases" p:"用例 ID 列表"`
}

type StartQualityRunRes = QualityRunDetailItem

type ListQualityKnowledgeReq struct {
	g.Meta `path:"/quality/knowledge" method:"get" tags:"Quality" summary:"修复经验列表"`
}

type ListQualityKnowledgeRes struct {
	Rows []QualityKnowledgeItem `json:"rows"`
}
