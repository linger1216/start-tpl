// 任务参与者与执行人转交的 HTTP 契约。
//
// 参与关系（tc_member）决定任务可见性与评论/日志访问；执行人（executor_id）
// 决定谁能推进任务。两者相互独立：参与者不自动成为执行人，转交只改执行人。
package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskCreateMemberInput 是创建任务时携带的成员。
// 执行人落 tc_task.executor_id,参与者落 tc_member;多个执行人时 fan-out 为 1 父 + N 子。
type TaskCreateMemberInput struct {
	UserId string `json:"userId" p:"成员" v:"required|max-length:36"`
	Role   string `json:"role" p:"角色" v:"required|in:participant,executor"`
	Filter any    `json:"filter" p:"数据范围"`
}

// AddTaskMembersReq 是批量添加参与者入参。
// 已存在的成员会返回 400，重复提交不是幂等的；入参内重复 ID 会先去重。
type AddTaskMembersReq struct {
	g.Meta  `path:"/tasks/{id}/members" method:"post" tags:"Task" summary:"添加任务成员"`
	Id      string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	UserIds []string `json:"userIds" p:"成员" v:"required|max-length:50"`
}

// AddTaskMembersRes 是添加参与者结果。
type AddTaskMembersRes struct {
	Success bool `json:"success"`
}

// RemoveTaskMemberReq 是移除参与者入参。
// 不能移除任务创建人与当前执行人，移除不存在的关系视为成功。
type RemoveTaskMemberReq struct {
	g.Meta `path:"/tasks/{id}/members/{userId}" method:"delete" tags:"Task" summary:"移除任务成员"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	UserId string `json:"userId" in:"path" p:"成员 ID" v:"required|max-length:36"`
}

// RemoveTaskMemberRes 是移除参与者结果。
type RemoveTaskMemberRes struct {
	Success bool `json:"success"`
}

// TransferTaskReq 是转交执行人入参。
// 新执行人必须已是任务可见成员；转交只改执行人并重排执行人提醒，不释放 action。
type TransferTaskReq struct {
	g.Meta `path:"/tasks/{id}/transfer" method:"post" tags:"Task" summary:"转交任务执行人"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	UserId string `json:"userId" p:"新执行人" v:"required|max-length:36"`
}

// TransferTaskRes 是转交执行人结果。
type TransferTaskRes struct {
	Success bool `json:"success"`
}
