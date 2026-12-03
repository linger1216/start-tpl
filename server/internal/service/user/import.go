package user

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/service/permission"
)

type ImportFeedback struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

type ImportResult struct {
	Total      int              `json:"total"`
	Created    int              `json:"created"`
	Errors     []ImportFeedback `json:"errors"`
	Duplicates []ImportFeedback `json:"duplicates"`
}

var nameSeparator = regexp.MustCompile(`[、,;，；\s]+`)

// Import 批量开账号:只建不改,已存在邮箱跳过,逐行返回错误。
func Import(ctx context.Context, rows []map[string]string, actorID string, actorIsAdmin bool) (*ImportResult, error) {
	if len(rows) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "没有可导入的行")
	}
	if len(rows) > 500 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "一次最多导入 500 行")
	}
	result := &ImportResult{Total: len(rows), Errors: []ImportFeedback{}, Duplicates: []ImportFeedback{}}

	roleIDs, duplicatedRoles, err := aliveIDsByName(dao.SysRole.Ctx(ctx), dao.SysRole.Columns().Id, dao.SysRole.Columns().Name)
	if err != nil {
		return nil, err
	}
	deptIDs, duplicatedDepts, err := aliveIDsByName(dao.SysDept.Ctx(ctx), dao.SysDept.Columns().Id, dao.SysDept.Columns().Name)
	if err != nil {
		return nil, err
	}

	existing, err := aliveEmails(ctx)
	if err != nil {
		return nil, err
	}

	type parsedRow struct {
		index    int
		name     string
		email    string
		password string
		roleIDs  []string
		deptIDs  []string
	}
	parsed := make([]parsedRow, 0, len(rows))
	seen := make(map[string]bool)

	for index, row := range rows {
		name := strings.TrimSpace(row["name"])
		email := strings.ToLower(strings.TrimSpace(row["email"]))
		password := row["password"]
		fail := func(message string) {
			result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: message})
		}

		if err := validateUserProfile(name, email, nil, nil); err != nil {
			fail(err.Error())
			continue
		}
		if err := validatePasswordPolicy(password); err != nil {
			fail(err.Error())
			continue
		}
		if seen[email] {
			fail("同一批里「" + email + "」出现了多次,只导入第一条")
			continue
		}
		if existing[email] {
			seen[email] = true
			result.Duplicates = append(result.Duplicates, ImportFeedback{Index: index, Message: "邮箱 " + email + " 已经存在,已跳过(导入只建不改)"})
			continue
		}
		roles, message := resolveIDsByNames(splitMultiValues(row["roles"]), roleIDs, duplicatedRoles, "角色")
		if message != "" {
			fail(message)
			continue
		}
		if !actorIsAdmin {
			adminRole := false
			for _, roleID := range roles {
				if isAdmin, err := permission.IsAdminRole(ctx, roleID); err != nil {
					return nil, err
				} else if isAdmin {
					adminRole = true
					break
				}
			}
			if adminRole {
				fail("只有系统管理员才能分配管理员角色")
				continue
			}
		}
		depts, message := resolveIDsByNames(splitMultiValues(row["departments"]), deptIDs, duplicatedDepts, "部门")
		if message != "" {
			fail(message)
			continue
		}
		seen[email] = true
		parsed = append(parsed, parsedRow{index: index, name: name, email: email, password: password, roleIDs: roles, deptIDs: depts})
	}

	assigned := false
	for _, row := range parsed {
		user, err := Create(ctx, row.name, row.email, row.password, actorID)
		if err != nil {
			result.Errors = append(result.Errors, ImportFeedback{Index: row.index, Message: "账号创建失败:" + err.Error()})
			continue
		}
		result.Created++
		if len(row.roleIDs) == 0 && len(row.deptIDs) == 0 {
			continue
		}
		err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			if err := replaceUserRolesTx(ctx, tx, user.Id, row.roleIDs); err != nil {
				return err
			}
			return syncUserDepartmentsTx(ctx, tx, user.Id, row.deptIDs)
		})
		if err != nil {
			result.Errors = append(result.Errors, ImportFeedback{Index: row.index, Message: "账号已创建,但角色/部门分配失败:" + err.Error()})
			continue
		}
		assigned = true
	}
	if assigned {
		permission.InvalidateCache()
	}

	sort.Slice(result.Errors, func(i, j int) bool { return result.Errors[i].Index < result.Errors[j].Index })
	sort.Slice(result.Duplicates, func(i, j int) bool { return result.Duplicates[i].Index < result.Duplicates[j].Index })
	return result, nil
}

func splitMultiValues(raw string) []string {
	out := make([]string, 0, 4)
	for _, value := range nameSeparator.Split(raw, -1) {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func aliveIDsByName(model *gdb.Model, idColumn, nameColumn string) (map[string]string, map[string]bool, error) {
	records, err := model.Fields(idColumn, nameColumn).WhereNull("deleted_at").All()
	if err != nil {
		return nil, nil, err
	}
	byName := make(map[string]string, len(records))
	duplicated := make(map[string]bool)
	for _, record := range records {
		name := record[nameColumn].String()
		if _, exists := byName[name]; exists {
			duplicated[name] = true
			continue
		}
		byName[name] = record[idColumn].String()
	}
	return byName, duplicated, nil
}

func resolveIDsByNames(names []string, idByName map[string]string, duplicated map[string]bool, label string) ([]string, string) {
	out := make([]string, 0, len(names))
	for _, name := range names {
		if duplicated[name] {
			return nil, label + "「" + name + "」有多个同名,请先改名"
		}
		id, ok := idByName[name]
		if !ok {
			return nil, label + "「" + name + "」不存在"
		}
		out = append(out, id)
	}
	return out, ""
}

func aliveEmails(ctx context.Context) (map[string]bool, error) {
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).WhereNull(cols.DeletedAt).Fields(cols.Email).All()
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(records))
	for _, record := range records {
		out[record[cols.Email].String()] = true
	}
	return out, nil
}
