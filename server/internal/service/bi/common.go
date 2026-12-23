package bi

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
)

// internalDatasetDialect 按应用主库配置解析内置数据集方言。
func internalDatasetDialect() (datasetDialect, error) {
	engine := ""
	if config := g.DB().GetConfig(); config != nil {
		engine = config.Type
	}
	return datasetDialectFor(engine)
}

// PageBounds 把请求页码收敛到服务端分页范围。
func PageBounds(page, size int) (int, int) {
	if size <= 0 {
		size = 20
	}
	return max(1, min(page, 1_000_000)), min(size, 100)
}

func badRequestError(message string) error {
	return gerror.NewCode(consts.CodeBadRequest, message)
}

func notFoundError(label string) error {
	return gerror.NewCodef(consts.CodeNotFound, "%s不存在或不可访问", label)
}

func forbiddenError(message string) error {
	return gerror.NewCode(consts.CodeForbidden, message)
}

func decodeJSONDocument(raw, label string, target any) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), target); err != nil {
		return badRequestError(label + "格式无效")
	}
	return nil
}

func encodeJSONDocument(value any, label string) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", badRequestError(label + "序列化失败")
	}
	return string(data), nil
}

// resolveResourceStatus 在状态缺省时返回 fallback。
func resolveResourceStatus(status *int, fallback int) int {
	if status != nil {
		return *status
	}
	return fallback
}

// normalizeResourceShare 把共享标记收敛到 0/1。
func normalizeResourceShare(share int) int {
	if share == 1 {
		return 1
	}
	return 0
}

// canManageResource 判断调用方是否拥有资源管理权:管理员或创建者。
func canManageResource(actor Actor, createdBy string) bool {
	return actor.Admin || (actor.ID != "" && actor.ID == createdBy)
}

func requireResourceManager(actor Actor, createdBy, label string) error {
	if !canManageResource(actor, createdBy) {
		return forbiddenError("只有" + label + "创建者或管理员可以修改")
	}
	return nil
}

// recordString 读取 gdb.Record 中的字符串列。
func recordString(record gdb.Record, column string) string {
	value, ok := record[column]
	if !ok || value == nil || value.IsNil() {
		return ""
	}
	return value.String()
}

// recordInt 读取 gdb.Record 中的整数列。
func recordInt(record gdb.Record, column string) int {
	value, ok := record[column]
	if !ok || value == nil || value.IsNil() {
		return 0
	}
	return value.Int()
}

// recordTime 读取 gdb.Record 中的时间列,nil 或零值返回 nil。
func recordTime(record gdb.Record, column string) *gtime.Time {
	value, ok := record[column]
	if !ok || value == nil || value.IsNil() {
		return nil
	}
	at := value.GTime()
	if at == nil || at.IsZero() {
		return nil
	}
	return at
}

// userNamesByIDs 批量查询用户显示名,用于列表的 createdByName。
func userNamesByIDs(ctx context.Context, ids []string) (map[string]string, error) {
	result := map[string]string{}
	unique := make([]string, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return result, nil
	}
	records, err := g.DB().Model("sys_user").Ctx(ctx).
		WhereIn("id", unique).
		Fields("id", "name").
		All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		result[recordString(record, "id")] = recordString(record, "name")
	}
	return result, nil
}

// softDeleteResource 软删一行:写 deleted_at 与 updated_at,按资源 kind 收敛范围。
func softDeleteResource(ctx context.Context, kind resourceKind, id, actorID string) (int, error) {
	now := gtime.Now()
	result, err := resourceKindModel(ctx, kind).
		Where("id", id).
		WhereNull("deleted_at").
		Data(g.Map{
			"deleted_at": now,
			"updated_at": now,
			"updated_by": actorID,
		}).Update()
	if err != nil {
		return 0, err
	}
	affected, _ := result.RowsAffected()
	return int(affected), nil
}
