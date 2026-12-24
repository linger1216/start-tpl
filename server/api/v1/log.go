package v1

import "github.com/gogf/gf/v2/frame/g"

type LogItem struct {
	CommonDto
	TraceId      string  `json:"traceId"`
	Path         string  `json:"path"`
	Label        *string `json:"label"`
	Type         *string `json:"type"`
	OperatorId   *string `json:"operatorId"`
	OperatorName *string `json:"operatorName"`
	Ip           *string `json:"ip"`
	Target       *string `json:"target"`
	ErrorCode    *string `json:"errorCode"`
	ErrorMessage *string `json:"errorMessage"`
	Input        *string `json:"input"`
	BeforeData   *string `json:"beforeData"`
	AfterData    *string `json:"afterData"`
	DurationMs   int     `json:"durationMs"`
}

type ListLogsReq struct {
	g.Meta     `path:"/logs" method:"get" tags:"Log" summary:"审计日志"`
	Path       string `json:"path"`
	OperatorId string `json:"operatorId"`
	Status     *int   `json:"status" p:"结果" v:"in:0,1"`
	Keyword    string `json:"keyword"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
	Page       int    `json:"page" v:"between:0,100000"`
	PageSize   int    `json:"pageSize" v:"between:0,100"`
}

type ListLogsRes struct {
	Rows  []LogItem `json:"rows"`
	Total int       `json:"total"`
}
