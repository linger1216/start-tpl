// Package task 的读写权限判定。
//
// 这里的函数只回答「能否读」，不负责状态推进或加锁；管理员旁路仅跳过
// 可见性判断，写路径仍要经过任务锁与状态机校验，避免管理员并发操作破坏不变量。
package task

import (
	"context"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/service/permission"
)

// IsAdmin 判断系统管理员。旁路权限只影响可见性，不代表可以绕过业务锁。
func IsAdmin(ctx context.Context, userID string) (bool, error) {
	return permission.IsAdmin(ctx, userID)
}

// IsParticipant 判断用户是否在任务参与人表中（未软删记录）。
func IsParticipant(ctx context.Context, taskID, userID string) (bool, error) {
	return isTaskMemberTx(ctx, nil, taskID, userID)
}

// whoMatches 判定 who 列表里是否有当前用户可承担的角色。
//
// who 为空表示「无人可走」,而不是「所有人可走」——这是模板作者的显式意图。
// 未知角色被忽略;调用方负责管理员旁路,这里始终按 who 严格判断。
func whoMatches(who []string, creatorID, executorID, userID string, isParticipant bool) bool {
	for _, role := range who {
		switch role {
		case "creator":
			if creatorID == userID {
				return true
			}
		case "executor":
			if executorID == userID {
				return true
			}
		case "participant":
			if isParticipant {
				return true
			}
		}
	}
	return false
}

// CanRead 判断任务可见性:创建人、执行人、参与者、管理员;直接父任务的
// 创建人/执行人/参与者可读子任务。只认直接父任务,不再向上递归祖父任务。
// isAdmin / isMember 由调用方预取，避免读路径重复查管理员与成员表。
// 错误语义：返回 err 时调用方按 500 处理；返回 (false,nil) 是明确的「无权」而非查询失败。
func CanRead(
	ctx context.Context, taskID, creatorID, executorID, userID string, isAdmin, isMember bool,
) (bool, error) {
	if isAdmin {
		return true, nil
	}
	if creatorID == userID || executorID == userID || isMember {
		return true, nil
	}
	cols := dao.TcTask.Columns()
	parentIDValue, err := dao.TcTask.Ctx(ctx).
		Where(cols.Id, taskID).WhereNull(cols.DeletedAt).Value(cols.ParentId)
	if err != nil || parentIDValue.IsEmpty() {
		return false, err
	}
	parentID := parentIDValue.String()
	parent, err := dao.TcTask.Ctx(ctx).
		Where(cols.Id, parentID).WhereNull(cols.DeletedAt).
		Fields(cols.CreatorId, cols.ExecutorId).One()
	if err != nil {
		return false, err
	}
	if parent.IsEmpty() {
		return false, nil
	}
	if parent[cols.CreatorId].String() == userID || parent[cols.ExecutorId].String() == userID {
		return true, nil
	}
	return IsParticipant(ctx, parentID, userID)
}
