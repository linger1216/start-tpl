// Package noticetemplate 维护站内通知模板。
package noticetemplate

import (
	"context"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/ids"
)

type Row struct {
	Id        string
	Code      string
	Name      string
	Title     string
	Body      string
	Path      string
	Level     string
	Remark    string
	Status    int
	CreatedAt *gtime.Time
	UpdatedAt *gtime.Time
}

type Input struct {
	Code   string
	Name   string
	Title  string
	Body   string
	Path   string
	Level  string
	Remark string
	Status int
}

var codePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)
var pathPattern = regexp.MustCompile(`^/[A-Za-z0-9\-/_.[\]]*$`)

func validate(input Input) (Input, error) {
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	input.Title = strings.TrimSpace(input.Title)
	input.Body = strings.TrimSpace(input.Body)
	input.Path = strings.TrimSpace(input.Path)
	input.Level = strings.TrimSpace(input.Level)
	input.Remark = strings.TrimSpace(input.Remark)
	if !codePattern.MatchString(input.Code) {
		return input, gerror.NewCode(consts.CodeBadRequest, "模板编码需以字母开头，仅含字母/数字/下划线/短横线")
	}
	if input.Name == "" || input.Title == "" {
		return input, gerror.NewCode(consts.CodeBadRequest, "模板名称和通知标题不能为空")
	}
	if input.Path != "" && !pathPattern.MatchString(input.Path) {
		return input, gerror.NewCode(consts.CodeBadRequest, "跳转路径必须以 / 开头")
	}
	switch input.Level {
	case "info", "success", "warn", "danger":
	default:
		return input, gerror.NewCode(consts.CodeBadRequest, "通知类型不合法")
	}
	if input.Status != 0 && input.Status != 1 {
		input.Status = 1
	}
	return input, nil
}

func mapRow(record gdb.Record) Row {
	return Row{
		Id:        record["id"].String(),
		Code:      record["code"].String(),
		Name:      record["name"].String(),
		Title:     record["title"].String(),
		Body:      record["body"].String(),
		Path:      record["path"].String(),
		Level:     record["level"].String(),
		Remark:    record["remark"].String(),
		Status:    record["status"].Int(),
		CreatedAt: record["created_at"].GTime(),
		UpdatedAt: record["updated_at"].GTime(),
	}
}

func List(ctx context.Context, keyword string, status *int) ([]Row, error) {
	model := g.DB().Model("sys_notice_template").Ctx(ctx).WhereNull("deleted_at")
	if value := strings.TrimSpace(keyword); value != "" {
		pattern := "%" + convert.EscapeLike(value) + "%"
		model = model.Where("(code LIKE ? ESCAPE '!' OR name LIKE ? ESCAPE '!' OR title LIKE ? ESCAPE '!' OR body LIKE ? ESCAPE '!')", pattern, pattern, pattern, pattern)
	}
	if status != nil {
		model = model.Where("status", *status)
	}
	records, err := model.OrderAsc("status").OrderAsc("name").All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		rows = append(rows, mapRow(record))
	}
	return rows, nil
}

func Get(ctx context.Context, id string) (*Row, error) {
	record, err := g.DB().Model("sys_notice_template").Ctx(ctx).Where("id", id).WhereNull("deleted_at").One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "模板不存在")
	}
	row := mapRow(record)
	return &row, nil
}

func assertCodeFree(ctx context.Context, code, exceptID string) error {
	model := g.DB().Model("sys_notice_template").Ctx(ctx).Where("code", code).WhereNull("deleted_at")
	if exceptID != "" {
		model = model.WhereNot("id", exceptID)
	}
	exists, err := model.Exist()
	if err != nil {
		return err
	}
	if exists {
		return gerror.NewCode(consts.CodeConflict, "模板编码已存在")
	}
	return nil
}

func templateFields(input Input) g.Map {
	return g.Map{
		"code": input.Code, "name": input.Name, "title": input.Title, "body": input.Body,
		"path": input.Path, "level": input.Level, "remark": input.Remark, "status": input.Status,
	}
}

func Create(ctx context.Context, actorID string, input Input) (*Row, error) {
	clean, err := validate(input)
	if err != nil {
		return nil, err
	}
	if err = assertCodeFree(ctx, clean.Code, ""); err != nil {
		return nil, err
	}
	id := ids.New()
	now := gtime.Now()
	data := templateFields(clean)
	data["id"], data["created_at"], data["updated_at"] = id, now, now
	data["created_by"], data["updated_by"] = actorID, actorID
	_, err = g.DB().Model("sys_notice_template").Ctx(ctx).Data(data).Insert()
	if err != nil {
		return nil, err
	}
	return Get(ctx, id)
}

func Update(ctx context.Context, id, actorID string, input Input) (*Row, error) {
	clean, err := validate(input)
	if err != nil {
		return nil, err
	}
	if err = assertCodeFree(ctx, clean.Code, id); err != nil {
		return nil, err
	}
	data := templateFields(clean)
	data["updated_at"], data["updated_by"] = gtime.Now(), actorID
	result, err := g.DB().Model("sys_notice_template").Ctx(ctx).Where("id", id).WhereNull("deleted_at").Data(data).Update()
	if err != nil {
		return nil, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "模板不存在")
	}
	return Get(ctx, id)
}

func Remove(ctx context.Context, id string) error {
	result, err := g.DB().Model("sys_notice_template").Ctx(ctx).Where("id", id).WhereNull("deleted_at").Data(g.Map{
		"deleted_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Update()
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return gerror.NewCode(consts.CodeNotFound, "模板不存在")
	}
	return nil
}
