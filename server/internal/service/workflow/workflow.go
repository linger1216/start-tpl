// Package workflow 管理任务闭环的状态图模板。
package workflow

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

const (
	// DefaultID 是内置默认流程模板。
	DefaultID = "wf-default"
	// MaxStatuses 是单个模板的状态上限。
	MaxStatuses = 30
	// MaxEdges 是单个模板的转移边上限。
	MaxEdges = 200
)

var validWho = map[string]bool{"creator": true, "participant": true, "executor": true}
var validVia = map[string]bool{"direct": true, "action": true}

// Status 是流程状态。
type Status struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	Terminal bool   `json:"terminal,omitempty"`
}

// Edge 是状态转移边。
type Edge struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	Who  []string `json:"who"`
	Via  string   `json:"via"`
}

// Payload 是模板 payload。
type Payload struct {
	Name     string   `json:"name"`
	Statuses []Status `json:"statuses"`
	Initial  string   `json:"initial"`
	Edges    []Edge   `json:"edges"`
}

// Row 是模板清单行。
type Row struct {
	Id        string      `json:"id"`
	Name      string      `json:"name"`
	Payload   Payload     `json:"payload"`
	Builtin   bool        `json:"builtin"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
}

// Input 是创建/修改模板入参；字段与 Payload 完全一致，保留独立名字表达入参语义。
type Input = Payload

// List 返回未删除的模板。
func List(ctx context.Context) ([]Row, error) {
	cols := dao.TcWorkflow.Columns()
	records, err := dao.TcWorkflow.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.CreatedAt).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		var item entity.TcWorkflow
		if err = record.Struct(&item); err != nil {
			return nil, err
		}
		payload, err := decodePayload(item.Payload)
		if err != nil {
			return nil, err
		}
		name := payload.Name
		if name == "" {
			name = item.Id
		}
		rows = append(rows, Row{
			Id: item.Id, Name: name, Payload: payload, Builtin: item.Id == DefaultID,
			CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		})
	}
	return rows, nil
}

// Create 新建模板。
func Create(ctx context.Context, input Input, actorID string) (string, error) {
	payload, err := normalize(input)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	id := ids.New()
	now := gtime.Now()
	_, err = dao.TcWorkflow.Ctx(ctx).Data(do.TcWorkflow{
		Id: id, Payload: string(body), Status: 1,
		CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: now, UpdatedAt: now,
	}).Insert()
	if err != nil {
		return "", err
	}
	return id, nil
}

// Update 整份替换模板 payload。
func Update(ctx context.Context, id string, input Input, actorID string) error {
	payload, err := normalize(input)
	if err != nil {
		return err
	}
	cols := dao.TcWorkflow.Columns()
	if id == DefaultID {
		value, queryErr := dao.TcWorkflow.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).Value(cols.Payload)
		if queryErr != nil {
			return queryErr
		}
		if value.IsNil() {
			return gerror.NewCode(consts.CodeNotFound, "流程模板不存在")
		}
		previous, decodeErr := decodePayload(value.String())
		if decodeErr != nil {
			return decodeErr
		}
		if previous.Initial != payload.Initial || !sameStatusValues(previous.Statuses, payload.Statuses) {
			return gerror.NewCode(consts.CodeBadRequest, "内置默认模板不能修改状态标识或初始态")
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	result, err := dao.TcWorkflow.Ctx(ctx).
		Where(cols.Id, id).WhereNull(cols.DeletedAt).
		Data(do.TcWorkflow{Payload: string(body), UpdatedBy: actorID, UpdatedAt: gtime.Now()}).
		Update()
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		exists, countErr := dao.TcWorkflow.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).Count()
		if countErr != nil {
			return countErr
		}
		if exists == 0 {
			return gerror.NewCode(consts.CodeNotFound, "流程模板不存在")
		}
	}
	return nil
}

func sameStatusValues(left, right []Status) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].Value != right[index].Value {
			return false
		}
	}
	return true
}

// Remove 软删模板;内置模板禁止删除。
func Remove(ctx context.Context, id, actorID string) error {
	if id == DefaultID {
		return gerror.NewCode(consts.CodeBadRequest, "内置默认模板不能删除")
	}
	cols := dao.TcWorkflow.Columns()
	result, err := dao.TcWorkflow.Ctx(ctx).
		Where(cols.Id, id).WhereNull(cols.DeletedAt).
		Data(do.TcWorkflow{DeletedAt: gtime.Now(), UpdatedBy: actorID, UpdatedAt: gtime.Now()}).
		Update()
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return gerror.NewCode(consts.CodeNotFound, "流程模板不存在")
	}
	return nil
}

func decodePayload(raw string) (Payload, error) {
	var payload Payload
	if strings.TrimSpace(raw) == "" {
		return payload, nil
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return Payload{}, gerror.New("流程模板 payload 无法解析")
	}
	return payload, nil
}

func normalize(input Input) (Payload, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 100 {
		return Payload{}, gerror.NewCode(consts.CodeBadRequest, "模板名称不能为空且最长 100 字")
	}
	if len(input.Statuses) == 0 || len(input.Statuses) > MaxStatuses {
		return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "状态数量必须在 1..%d", MaxStatuses)
	}
	if len(input.Edges) > MaxEdges {
		return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "转移边最多 %d 条", MaxEdges)
	}
	statuses := make([]Status, 0, len(input.Statuses))
	values := map[string]bool{}
	for _, item := range input.Statuses {
		value := strings.TrimSpace(item.Value)
		if value == "" {
			return Payload{}, gerror.NewCode(consts.CodeBadRequest, "状态标识不能为空")
		}
		if len([]rune(value)) > 32 {
			return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "状态标识最长 32 字符:%s", value)
		}
		if values[value] {
			return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "状态标识重复:%s", value)
		}
		label := strings.TrimSpace(item.Label)
		if label == "" {
			label = value
		}
		values[value] = true
		statuses = append(statuses, Status{Value: value, Label: label, Terminal: item.Terminal})
	}
	initial := strings.TrimSpace(input.Initial)
	if !values[initial] {
		return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "初始态「%s」不在状态集合里", initial)
	}
	seen := map[string]string{}
	edges := make([]Edge, 0, len(input.Edges))
	for _, item := range input.Edges {
		from, to := strings.TrimSpace(item.From), strings.TrimSpace(item.To)
		if !values[from] || !values[to] {
			return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "转移边引用了未知状态:%s", from)
		}
		key := from + "->" + to
		if seen[key] != "" {
			return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "同一对状态只能有一条边:%s → %s", from, to)
		}
		seen[key] = item.Via
		if !validVia[item.Via] {
			return Payload{}, gerror.NewCode(consts.CodeBadRequest, "转移方式只能是 direct 或 action")
		}
		if len(item.Who) == 0 || len(item.Who) > 3 {
			return Payload{}, gerror.NewCode(consts.CodeBadRequest, "每条边必须有 1..3 个可发起角色")
		}
		who := make([]string, 0, len(item.Who))
		for _, role := range item.Who {
			if !validWho[role] {
				return Payload{}, gerror.NewCodef(consts.CodeBadRequest, "不支持的 who 角色:%s", role)
			}
			who = append(who, role)
		}
		edges = append(edges, Edge{From: from, To: to, Who: who, Via: item.Via})
	}
	return Payload{Name: name, Statuses: statuses, Initial: initial, Edges: edges}, nil
}
