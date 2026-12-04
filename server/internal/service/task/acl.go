package task

import (
	"context"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/service/permission"
)

// IsAdmin 判断系统管理员。
func IsAdmin(ctx context.Context, userID string) (bool, error) {
	return permission.IsAdmin(ctx, userID)
}

// IsParticipant 判断用户是否在任务参与人表中。
func IsParticipant(ctx context.Context, taskID, userID string) (bool, error) {
	cols := dao.TcMember.Columns()
	count, err := dao.TcMember.Ctx(ctx).
		Where(cols.TaskId, taskID).Where(cols.UserId, userID).WhereNull(cols.DeletedAt).Count()
	return count > 0, err
}

// CanRead 判断任务可见性:创建人、执行人、参与者、管理员;父任务相关方可读子任务。
func CanRead(ctx context.Context, taskID, creatorID, executorID, userID string) (bool, error) {
	admin, err := IsAdmin(ctx, userID)
	if err != nil || admin {
		return admin, err
	}
	if creatorID == userID || executorID == userID {
		return true, nil
	}
	ok, err := IsParticipant(ctx, taskID, userID)
	if err != nil || ok {
		return ok, err
	}
	// 父链:父任务相关方可见子任务;最多上溯 20 层防止脏环。
	cols := dao.TcTask.Columns()
	current := taskID
	for depth := 0; depth < 20; depth++ {
		parentID, findErr := dao.TcTask.Ctx(ctx).Where(cols.Id, current).WhereNull(cols.DeletedAt).Value(cols.ParentId)
		if findErr != nil || parentID.IsEmpty() {
			return false, findErr
		}
		parent := parentID.String()
		parentCreator, findErr := dao.TcTask.Ctx(ctx).Where(cols.Id, parent).WhereNull(cols.DeletedAt).Value(cols.CreatorId)
		if findErr != nil {
			return false, findErr
		}
		parentExecutor, findErr := dao.TcTask.Ctx(ctx).Where(cols.Id, parent).WhereNull(cols.DeletedAt).Value(cols.ExecutorId)
		if findErr != nil {
			return false, findErr
		}
		if parentCreator.String() == userID || parentExecutor.String() == userID {
			return true, nil
		}
		if ok, findErr = IsParticipant(ctx, parent, userID); findErr != nil || ok {
			return ok, findErr
		}
		current = parent
	}
	return false, nil
}
