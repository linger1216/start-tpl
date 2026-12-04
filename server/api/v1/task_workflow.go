package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// TaskWorkflowStatus 是流程状态。
type TaskWorkflowStatus struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	Terminal bool   `json:"terminal,omitempty"`
}

// TaskWorkflowEdge 是流程转移边。
type TaskWorkflowEdge struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	Who  []string `json:"who"`
	Via  string   `json:"via"`
}

// TaskWorkflowPayload 是模板定义。
type TaskWorkflowPayload struct {
	Name     string               `json:"name"`
	Statuses []TaskWorkflowStatus `json:"statuses"`
	Initial  string               `json:"initial"`
	Edges    []TaskWorkflowEdge   `json:"edges"`
}

// TaskWorkflowItem 是模板清单行。
type TaskWorkflowItem struct {
	Id        string              `json:"id"`
	Name      string              `json:"name"`
	Payload   TaskWorkflowPayload `json:"payload"`
	Builtin   bool                `json:"builtin"`
	CreatedAt *string             `json:"createdAt"`
	UpdatedAt *string             `json:"updatedAt"`
}

type ListTaskWorkflowsReq struct {
	g.Meta `path:"/task-workflows" method:"get" tags:"TaskWorkflow" summary:"任务流程模板列表"`
}

type ListTaskWorkflowsRes struct {
	Rows []TaskWorkflowItem `json:"rows"`
}

type CreateTaskWorkflowReq struct {
	g.Meta   `path:"/task-workflows" method:"post" tags:"TaskWorkflow" summary:"新增任务流程模板"`
	Name     string               `json:"name" p:"名称" v:"required|max-length:100"`
	Statuses []TaskWorkflowStatus `json:"statuses" p:"状态"`
	Initial  string               `json:"initial" p:"初始态" v:"required|max-length:32"`
	Edges    []TaskWorkflowEdge   `json:"edges" p:"转移边"`
}

type CreateTaskWorkflowRes struct {
	Id string `json:"id"`
}

type UpdateTaskWorkflowReq struct {
	g.Meta   `path:"/task-workflows/{id}" method:"put" tags:"TaskWorkflow" summary:"修改任务流程模板"`
	Id       string               `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	Name     string               `json:"name" p:"名称" v:"required|max-length:100"`
	Statuses []TaskWorkflowStatus `json:"statuses" p:"状态"`
	Initial  string               `json:"initial" p:"初始态" v:"required|max-length:32"`
	Edges    []TaskWorkflowEdge   `json:"edges" p:"转移边"`
}

type UpdateTaskWorkflowRes struct {
	Success bool `json:"success"`
}

type RemoveTaskWorkflowReq struct {
	g.Meta `path:"/task-workflows/{id}" method:"delete" tags:"TaskWorkflow" summary:"删除任务流程模板"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}

type RemoveTaskWorkflowRes struct {
	Success bool `json:"success"`
}
