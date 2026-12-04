package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskCreateMemberInput 是创建任务时携带的成员。
// 执行人落 tc_task.executor_id,参与者落 tc_member;多个执行人时 fan-out 为 1 父 + N 子。
type TaskCreateMemberInput struct {
	UserId string `json:"userId" p:"成员" v:"required|max-length:36"`
	Role   string `json:"role" p:"角色" v:"required|in:participant,executor"`
	Filter any    `json:"filter" p:"数据范围"`
}

type AddTaskMembersReq struct {
	g.Meta  `path:"/tasks/{id}/members" method:"post" tags:"Task" summary:"添加任务成员"`
	Id      string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	UserIds []string `json:"userIds" p:"成员" v:"required|max-length:50"`
}

type AddTaskMembersRes struct {
	Success bool `json:"success"`
}

type RemoveTaskMemberReq struct {
	g.Meta `path:"/tasks/{id}/members/{userId}" method:"delete" tags:"Task" summary:"移除任务成员"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	UserId string `json:"userId" in:"path" p:"成员 ID" v:"required|max-length:36"`
}

type RemoveTaskMemberRes struct {
	Success bool `json:"success"`
}

type TransferTaskReq struct {
	g.Meta `path:"/tasks/{id}/transfer" method:"post" tags:"Task" summary:"转交任务执行人"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	UserId string `json:"userId" p:"新执行人" v:"required|max-length:36"`
}

type TransferTaskRes struct {
	Success bool `json:"success"`
}
