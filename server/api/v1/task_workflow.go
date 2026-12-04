// 任务流程模板（状态 + 转移边 + who 权限）的 HTTP 契约。
//
// 模板是任务状态机的声明式定义：statuses 列出状态及其是否终态，
// edges 描述 from → to 的转移以及谁可以执行（who），via 标记转移通道。
// 本文件只描述结构；模板合法性（名称/状态数量、初始态存在、边引用已知状态且不重复、
// who/via 合法）由 service/workflow 校验，内置模板不可删除/改 key。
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

// ListTaskWorkflowsReq 是流程模板列表入参；无需分页。
type ListTaskWorkflowsReq struct {
	g.Meta `path:"/task-workflows" method:"get" tags:"TaskWorkflow" summary:"任务流程模板列表"`
}

// ListTaskWorkflowsRes 是流程模板列表结果；Builtin 标记内置模板。
type ListTaskWorkflowsRes struct {
	Rows []TaskWorkflowItem `json:"rows"`
}

// CreateTaskWorkflowReq 是新增流程模板入参。
// Statuses/Edges 允许为空时的补全规则由 service 决定（例如单初始态流程）。
type CreateTaskWorkflowReq struct {
	g.Meta   `path:"/task-workflows" method:"post" tags:"TaskWorkflow" summary:"新增任务流程模板"`
	Name     string               `json:"name" p:"名称" v:"required|max-length:100"`
	Statuses []TaskWorkflowStatus `json:"statuses" p:"状态"`
	Initial  string               `json:"initial" p:"初始态" v:"required|max-length:32"`
	Edges    []TaskWorkflowEdge   `json:"edges" p:"转移边"`
}

// CreateTaskWorkflowRes 是新增流程模板结果。
type CreateTaskWorkflowRes struct {
	Id string `json:"id"`
}

// UpdateTaskWorkflowReq 是修改流程模板入参，使用全量覆盖而非部分更新。
// 修改不会回溯已创建任务：任务持有自己的模板快照。
type UpdateTaskWorkflowReq struct {
	g.Meta   `path:"/task-workflows/{id}" method:"put" tags:"TaskWorkflow" summary:"修改任务流程模板"`
	Id       string               `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	Name     string               `json:"name" p:"名称" v:"required|max-length:100"`
	Statuses []TaskWorkflowStatus `json:"statuses" p:"状态"`
	Initial  string               `json:"initial" p:"初始态" v:"required|max-length:32"`
	Edges    []TaskWorkflowEdge   `json:"edges" p:"转移边"`
}

// UpdateTaskWorkflowRes 是修改流程模板结果。
type UpdateTaskWorkflowRes struct {
	Success bool `json:"success"`
}

// RemoveTaskWorkflowReq 是删除流程模板入参；内置模板或被任务引用的模板
// 是否允许删除由 service 判定，接口层只做参数校验。
type RemoveTaskWorkflowReq struct {
	g.Meta `path:"/task-workflows/{id}" method:"delete" tags:"TaskWorkflow" summary:"删除任务流程模板"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}

// RemoveTaskWorkflowRes 是删除流程模板结果。
type RemoveTaskWorkflowRes struct {
	Success bool `json:"success"`
}
