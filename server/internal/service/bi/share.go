package bi

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

// shareParent 是转发分享时校验父分享所需的字段。
type shareParent struct {
	ID         string
	ToUserID   string
	TargetType string
	TargetID   string
	Permission string
}

// shareTarget 是分享目标资源的存在性与归属信息。
type shareTarget struct {
	ID      string
	Name    string
	OwnerID string
	Kind    resourceKind
}

// normalizeShareTargetType 把目标类型规范成 METRIC/SHEET/REPORT。
func normalizeShareTargetType(value string) (string, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	switch normalized {
	case bi.TargetTypeMetric, bi.TargetTypeSheet, bi.TargetTypeReport:
		return normalized, nil
	}
	return "", badRequestError("分享目标类型只支持 METRIC/SHEET/REPORT")
}

func shareTargetKind(targetType string) (resourceKind, string, error) {
	switch targetType {
	case bi.TargetTypeMetric:
		return metricKind, "指标", nil
	case bi.TargetTypeSheet:
		return sheetKind, "报表", nil
	case bi.TargetTypeReport:
		return reportKind, "报告", nil
	}
	return resourceKind{}, "", badRequestError("分享目标类型只支持 METRIC/SHEET/REPORT")
}

func normalizeSharePermission(value string) (string, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return "ALLOW", nil
	}
	if normalized != "ALLOW" && normalized != "DENY" {
		return "", badRequestError("分享权限只支持 ALLOW/DENY")
	}
	return normalized, nil
}

// normalizeShareCandidates 去除空白、重复与分享人自己。
func normalizeShareCandidates(actorID string, toUserIDs []string) []string {
	result := make([]string, 0, len(toUserIDs))
	seen := map[string]bool{actorID: true}
	for _, id := range toUserIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
	}
	return result
}

// canManageShare 判断调用方能否撤销某条分享:发起人或管理员。
func canManageShare(actor Actor, fromUserID string) bool {
	return actor.Admin || (actor.ID != "" && actor.ID == fromUserID)
}

// authorizeShareCreation 校验直分享所有权或转发父分享权限。
func authorizeShareCreation(actor Actor, targetType, targetID, targetOwner, parentShareID string, parent *shareParent) error {
	parentShareID = strings.TrimSpace(parentShareID)
	if parentShareID != "" {
		if parent == nil {
			return forbiddenError("父分享无效或无转发权限")
		}
		if parent.ToUserID != actor.ID || parent.TargetType != targetType ||
			parent.TargetID != targetID || parent.Permission != "ALLOW" {
			return forbiddenError("父分享无效或无转发权限")
		}
		return nil
	}
	if !canManageResource(actor, targetOwner) {
		return forbiddenError("只有资源所有者才能分享")
	}
	return nil
}

// loadShareTarget 读取启用的分享目标资源。
func loadShareTarget(ctx context.Context, targetType, targetID string) (shareTarget, error) {
	kind, label, err := shareTargetKind(targetType)
	if err != nil {
		return shareTarget{}, err
	}
	record, err := g.DB().Model(kind.table).
		WhereNull("deleted_at").
		Where("status", 1).
		Where("id", targetID).
		Fields("id", "name", "created_by").
		One()
	if err != nil {
		return shareTarget{}, err
	}
	if record.IsEmpty() {
		return shareTarget{}, badRequestError(label + "目标资源不存在")
	}
	return shareTarget{
		ID:      recordString(record, "id"),
		Name:    recordString(record, "name"),
		OwnerID: recordString(record, "created_by"),
		Kind:    kind,
	}, nil
}

// loadActiveShareParent 读取启用且允许转发的父分享。
func loadActiveShareParent(ctx context.Context, parentShareID, actorID string) (*shareParent, error) {
	parentShareID = strings.TrimSpace(parentShareID)
	if parentShareID == "" {
		return nil, nil
	}
	record, err := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("id", parentShareID).
		Where("to_user_id", actorID).
		Fields("id", "to_user_id", "target_type", "target_id", "permission").
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	return &shareParent{
		ID:         recordString(record, "id"),
		ToUserID:   recordString(record, "to_user_id"),
		TargetType: recordString(record, "target_type"),
		TargetID:   recordString(record, "target_id"),
		Permission: strings.ToUpper(recordString(record, "permission")),
	}, nil
}

// loadUserBriefs 批量查询用户简要信息,用于分享与评论组装。
func loadUserBriefs(ctx context.Context, userIDs []string) (map[string]UserBrief, error) {
	result := map[string]UserBrief{}
	unique := make([]string, 0, len(userIDs))
	seen := map[string]bool{}
	for _, id := range userIDs {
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
	records, err := g.DB().Model("sys_user").
		WhereIn("id", unique).
		Fields("id", "name", "email").
		All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		id := recordString(record, "id")
		result[id] = UserBrief{
			ID:    id,
			Name:  recordString(record, "name"),
			Email: recordString(record, "email"),
		}
	}
	return result, nil
}

func loadShareTargetNames(ctx context.Context, records gdb.Result) (map[string]string, error) {
	idsByType := map[string][]string{}
	for _, record := range records {
		targetType := recordString(record, "target_type")
		targetID := recordString(record, "target_id")
		if targetType == "" || targetID == "" {
			continue
		}
		idsByType[targetType] = append(idsByType[targetType], targetID)
	}
	names := map[string]string{}
	for targetType, ids := range idsByType {
		kind, _, err := shareTargetKind(targetType)
		if err != nil {
			continue
		}
		targetRecords, queryErr := g.DB().Model(kind.table).
			WhereIn("id", ids).
			Fields("id", "name").
			All()
		if queryErr != nil {
			return nil, queryErr
		}
		for _, targetRecord := range targetRecords {
			names[recordString(targetRecord, "id")] = recordString(targetRecord, "name")
		}
	}
	return names, nil
}

// shareRowsFromRecords 组装分享行:目标名、用户信息与子分享计数。
func shareRowsFromRecords(ctx context.Context, records gdb.Result) ([]Share, error) {
	if len(records) == 0 {
		return []Share{}, nil
	}
	shareIDs := make([]string, 0, len(records))
	userIDs := make([]string, 0, len(records)*2)
	for _, record := range records {
		shareIDs = append(shareIDs, recordString(record, "id"))
		userIDs = append(userIDs, recordString(record, "from_user_id"), recordString(record, "to_user_id"))
	}
	targetNames, err := loadShareTargetNames(ctx, records)
	if err != nil {
		return nil, err
	}
	users, err := loadUserBriefs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	childCounts := map[string]int{}
	childRecords, err := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		WhereIn("parent_share_id", shareIDs).
		Fields("parent_share_id").
		All()
	if err != nil {
		return nil, err
	}
	for _, record := range childRecords {
		childCounts[recordString(record, "parent_share_id")]++
	}
	items := make([]Share, 0, len(records))
	for _, record := range records {
		item := Share{
			ID:            recordString(record, "id"),
			TargetType:    recordString(record, "target_type"),
			TargetID:      recordString(record, "target_id"),
			TargetName:    targetNames[recordString(record, "target_id")],
			Permission:    recordString(record, "permission"),
			ParentShareID: recordString(record, "parent_share_id"),
			CreatedAt:     recordTime(record, "created_at"),
		}
		item.ChildCount = childCounts[item.ID]
		if fromID := recordString(record, "from_user_id"); fromID != "" {
			if brief, ok := users[fromID]; ok {
				copied := brief
				item.FromUser = &copied
			} else {
				item.FromUser = &UserBrief{ID: fromID}
			}
		}
		if toID := recordString(record, "to_user_id"); toID != "" {
			if brief, ok := users[toID]; ok {
				copied := brief
				item.ToUser = &copied
			} else {
				item.ToUser = &UserBrief{ID: toID}
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// loadSharesByIDs 按 ID 查询分享行(保持传入顺序)。
func loadSharesByIDs(ctx context.Context, idsValue []string) ([]Share, error) {
	if len(idsValue) == 0 {
		return []Share{}, nil
	}
	records, err := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		WhereIn("id", idsValue).
		All()
	if err != nil {
		return nil, err
	}
	ordered := make(gdb.Result, 0, len(records))
	byID := map[string]gdb.Record{}
	for _, record := range records {
		byID[recordString(record, "id")] = record
	}
	for _, id := range idsValue {
		if record, ok := byID[id]; ok {
			ordered = append(ordered, record)
		}
	}
	return shareRowsFromRecords(ctx, ordered)
}

// ListShares 按方向返回当前用户的分享列表(from=我发出的,to=我收到的)。
func ListShares(ctx context.Context, actor Actor, direction string) ([]Share, error) {
	direction = strings.ToLower(strings.TrimSpace(direction))
	if direction == "" {
		direction = "from"
	}
	model := g.DB().Model("bi_share").WhereNull("deleted_at").Where("status", 1)
	switch direction {
	case "from":
		model = model.Where("from_user_id", actor.ID)
	case "to":
		model = model.Where("to_user_id", actor.ID)
	default:
		return nil, badRequestError("分享方向只支持 from/to")
	}
	records, err := model.OrderDesc("created_at").OrderAsc("id").All()
	if err != nil {
		return nil, err
	}
	return shareRowsFromRecords(ctx, records)
}

// CreateShares 批量创建分享:校验目标/权限,去重接收人,跳过已存在的有效分享。
func CreateShares(ctx context.Context, actor Actor, input ShareInput) ([]Share, error) {
	targetType, err := normalizeShareTargetType(input.TargetType)
	if err != nil {
		return nil, err
	}
	targetID := strings.TrimSpace(input.TargetID)
	if targetID == "" {
		return nil, badRequestError("分享目标不能为空")
	}
	permission, err := normalizeSharePermission(input.Permission)
	if err != nil {
		return nil, err
	}
	target, err := loadShareTarget(ctx, targetType, targetID)
	if err != nil {
		return nil, err
	}
	parentShareID := strings.TrimSpace(input.ParentShareID)
	parent, err := loadActiveShareParent(ctx, parentShareID, actor.ID)
	if err != nil {
		return nil, err
	}
	if err = authorizeShareCreation(actor, targetType, targetID, target.OwnerID, parentShareID, parent); err != nil {
		return nil, err
	}
	candidates := normalizeShareCandidates(actor.ID, input.ToUserIDs)
	if len(candidates) == 0 {
		return []Share{}, nil
	}
	if len(candidates) > 50 {
		return nil, badRequestError("一次最多分享给 50 个用户")
	}
	existingRecords, err := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("from_user_id", actor.ID).
		Where("target_type", targetType).
		Where("target_id", targetID).
		WhereIn("to_user_id", candidates).
		Fields("to_user_id").
		All()
	if err != nil {
		return nil, err
	}
	existing := map[string]bool{}
	for _, record := range existingRecords {
		existing[recordString(record, "to_user_id")] = true
	}
	finalRecipients := make([]string, 0, len(candidates))
	for _, id := range candidates {
		if !existing[id] {
			finalRecipients = append(finalRecipients, id)
		}
	}
	if len(finalRecipients) == 0 {
		return []Share{}, nil
	}

	createdIDs := make([]string, 0, len(finalRecipients))
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		for _, toUserID := range finalRecipients {
			shareID := ids.New()
			data := g.Map{
				"id":              shareID,
				"target_type":     targetType,
				"target_id":       targetID,
				"from_user_id":    actor.ID,
				"to_user_id":      toUserID,
				"permission":      permission,
				"parent_share_id": nil,
				"status":          1,
				"created_at":      now,
				"updated_at":      now,
				"created_by":      actor.ID,
				"updated_by":      actor.ID,
			}
			if parentShareID != "" {
				data["parent_share_id"] = parentShareID
			}
			if _, insertErr := g.DB().Model("bi_share").TX(tx).Data(data).Insert(); insertErr != nil {
				return insertErr
			}
			createdIDs = append(createdIDs, shareID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	created, err := loadSharesByIDs(ctx, createdIDs)
	if err != nil {
		return nil, err
	}
	notifyShareCreated(ctx, actor.ID, created, targetType, targetID, target.Name)
	return created, nil
}

// revokeShareTree 事务内 BFS 把根分享及全部子链置为失效并软删。
func revokeShareTree(ctx context.Context, rootIDs []string, actorID string) (int, error) {
	revoked := make([]string, 0)
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		seen := map[string]bool{}
		frontier := make([]string, 0)
		for _, id := range rootIDs {
			id = strings.TrimSpace(id)
			if id != "" && !seen[id] {
				seen[id] = true
				revoked = append(revoked, id)
				frontier = append(frontier, id)
			}
		}
		for len(frontier) > 0 {
			records, queryErr := g.DB().Model("bi_share").TX(tx).
				WhereNull("deleted_at").
				Where("status", 1).
				WhereIn("parent_share_id", frontier).
				Fields("id").
				All()
			if queryErr != nil {
				return queryErr
			}
			next := make([]string, 0)
			for _, record := range records {
				id := recordString(record, "id")
				if id == "" || seen[id] {
					continue
				}
				seen[id] = true
				revoked = append(revoked, id)
				next = append(next, id)
			}
			frontier = next
		}
		if len(revoked) == 0 {
			return nil
		}
		now := gtime.Now()
		_, updateErr := g.DB().Model("bi_share").TX(tx).
			WhereIn("id", revoked).
			Data(g.Map{
				"status":     0,
				"deleted_at": now,
				"updated_at": now,
				"updated_by": actorID,
			}).Update()
		return updateErr
	})
	if err != nil {
		return 0, err
	}
	return len(revoked), nil
}

// RevokeShare 撤销一条分享:仅发起人或管理员,连带失效其后代分享。
func RevokeShare(ctx context.Context, actor Actor, id string) (int, error) {
	record, err := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("id", id).
		Fields("id", "from_user_id").
		One()
	if err != nil {
		return 0, err
	}
	if record.IsEmpty() {
		return 0, notFoundError("分享")
	}
	if !canManageShare(actor, recordString(record, "from_user_id")) {
		return 0, forbiddenError("只有分享发起人或管理员可以撤销分享")
	}
	return revokeShareTree(ctx, []string{id}, actor.ID)
}

// RevokeShareGrant 按目标+接收人失效分享(含转发子链)。
func RevokeShareGrant(ctx context.Context, actor Actor, targetType, targetID, toUserID string) (int, error) {
	normalizedType, err := normalizeShareTargetType(targetType)
	if err != nil {
		return 0, err
	}
	targetID = strings.TrimSpace(targetID)
	toUserID = strings.TrimSpace(toUserID)
	if targetID == "" || toUserID == "" {
		return 0, badRequestError("目标与接收人不能为空")
	}
	canManageTarget := false
	if target, targetErr := loadShareTarget(ctx, normalizedType, targetID); targetErr == nil {
		canManageTarget = canManageResource(actor, target.OwnerID)
	}
	model := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("target_type", normalizedType).
		Where("target_id", targetID).
		Where("to_user_id", toUserID)
	if !actor.Admin && !canManageTarget {
		model = model.Where("from_user_id", actor.ID)
	}
	records, err := model.Fields("id").All()
	if err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, notFoundError("授权")
	}
	rootIDs := make([]string, 0, len(records))
	for _, record := range records {
		rootIDs = append(rootIDs, recordString(record, "id"))
	}
	return revokeShareTree(ctx, rootIDs, actor.ID)
}

// ListShareGrantees 返回目标资源的直接接收人列表;目标 owner 或管理员可读。
func ListShareGrantees(ctx context.Context, actor Actor, targetType, targetID string) ([]ShareGrantee, error) {
	normalizedType, err := normalizeShareTargetType(targetType)
	if err != nil {
		return nil, err
	}
	targetID = strings.TrimSpace(targetID)
	if targetID == "" {
		return nil, badRequestError("目标不能为空")
	}
	target, err := loadShareTarget(ctx, normalizedType, targetID)
	if err != nil {
		return nil, err
	}
	if !canManageResource(actor, target.OwnerID) {
		return nil, forbiddenError("只有资源所有者或管理员可以查看接收人")
	}
	records, err := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("target_type", normalizedType).
		Where("target_id", targetID).
		Where("(parent_share_id IS NULL OR parent_share_id = '')").
		Where("to_user_id IS NOT NULL AND to_user_id <> ''").
		OrderDesc("created_at").
		OrderAsc("id").
		All()
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(records))
	for _, record := range records {
		userIDs = append(userIDs, recordString(record, "to_user_id"))
	}
	users, err := loadUserBriefs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	items := make([]ShareGrantee, 0, len(records))
	for _, record := range records {
		userID := recordString(record, "to_user_id")
		brief := users[userID]
		if brief.ID == "" {
			brief = UserBrief{ID: userID}
		}
		items = append(items, ShareGrantee{
			ShareID:    recordString(record, "id"),
			UserID:     userID,
			UserName:   brief.Name,
			UserEmail:  brief.Email,
			Permission: recordString(record, "permission"),
			CreatedAt:  recordTime(record, "created_at"),
		})
	}
	return items, nil
}

// invalidateTargetShares 失效某目标资源下的全部有效分享(资源删除时调用)。
func invalidateTargetShares(ctx context.Context, targetType, targetID, actorID string) error {
	now := gtime.Now()
	_, err := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("target_type", targetType).
		Where("target_id", targetID).
		Data(g.Map{
			"status":     0,
			"deleted_at": now,
			"updated_at": now,
			"updated_by": actorID,
		}).Update()
	return err
}
