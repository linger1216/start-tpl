// Package datasystem defines the shared data-system configuration and value types.
package datasystem

import (
	"encoding/json"

	"github.com/gogf/gf/v2/os/gtime"
)

type Actor struct {
	ID    string
	Admin bool
}

type Metadata struct {
	CreatedBy string      `json:"-"`
	UpdatedBy string      `json:"-"`
	CreatedAt *gtime.Time `json:"-"`
	UpdatedAt *gtime.Time `json:"-"`
}

type SourceField struct {
	Key      string `json:"key"`
	Header   string `json:"header"`
	Required bool   `json:"required,omitempty"`
}

type SourceConfig struct {
	Sheet        string        `json:"sheet"`
	HeaderRow    int           `json:"headerRow"`
	DataStartRow int           `json:"dataStartRow"`
	Fields       []SourceField `json:"fields"`
}

type Source struct {
	Metadata
	ID         string       `json:"-"`
	Name       string       `json:"name"`
	SourceType string       `json:"sourceType"`
	Config     SourceConfig `json:"config"`
	Share      int          `json:"share"`
	Status     int          `json:"-"`
	CanManage  bool         `json:"canManage"`
}

type SplitOutputs struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type StepParams struct {
	Formats []string `json:"formats"`
}

// Operator 是可复用的治理规则模板:操作 + 参数一次配好,治理步骤只引用它。
type Operator struct {
	Metadata
	ID        string     `json:"-"`
	Name      string     `json:"name"`
	Op        string     `json:"op"`
	Params    StepParams `json:"params"`
	Share     int        `json:"share"`
	Status    int        `json:"-"`
	CanManage bool       `json:"canManage"`
}

// RawRecord 是一条原始数据记录:cells 的键是数据源业务键,值是该单元格的原始文本。
type RawRecord struct {
	Metadata
	ID        string            `json:"-"`
	SourceID  string            `json:"sourceId"`
	SourceRow int               `json:"sourceRow"`
	Cells     map[string]string `json:"cells"`
	Status    int               `json:"-"`
}

// RawImportResult 是 Excel 导入原始数据的统计。
type RawImportResult struct {
	Inserted int `json:"inserted"`
	Replaced int `json:"replaced"`
	Skipped  int `json:"skipped"`
}

// OperatorSample 是算子预览的一行:同一份输入,分别给出各输出的结果。
type OperatorSample struct {
	Input   string            `json:"input"`
	Outputs map[string]string `json:"outputs"`
	Error   string            `json:"error,omitempty"`
}

// Step 是治理步骤:引用一个算子,并绑定本数据源里实际的输入/输出字段。
//
// Op 与 Params **以算子为准**:保存与执行时都从 data_operator 重新解析并覆盖,
// 客户端传来的值与库里存的快照都不作为依据 —— 这样改算子参数,所有引用它的步骤同步生效。
type Step struct {
	OperatorID string        `json:"operatorId"`
	Input      string        `json:"input"`
	Output     string        `json:"output,omitempty"`
	Outputs    *SplitOutputs `json:"outputs,omitempty"`
	Op         string        `json:"op,omitempty"`
	Params     *StepParams   `json:"params,omitempty"`
}

type OutputField struct {
	Key      string `json:"key"`
	Type     string `json:"type"`
	FromRaw  string `json:"fromRaw,omitempty"`
	Required bool   `json:"required,omitempty"`
}

type OutputSchema struct {
	Fields []OutputField `json:"fields"`
}

type Pipeline struct {
	Metadata
	ID        string       `json:"-"`
	SourceID  string       `json:"sourceId"`
	Name      string       `json:"name"`
	Steps     []Step       `json:"steps"`
	Output    OutputSchema `json:"output"`
	Share     int          `json:"share"`
	Status    int          `json:"-"`
	CanManage bool         `json:"canManage"`
}

type MatchStrategy struct {
	Key     string            `json:"key"`
	Primary bool              `json:"primary,omitempty"`
	Match   map[string]string `json:"match"`
}

type FieldMap struct {
	From      string `json:"from"`
	WriteMode string `json:"writeMode,omitempty"`
}

type MappingConfig struct {
	MatchStrategies []MatchStrategy     `json:"matchStrategies"`
	FieldMap        map[string]FieldMap `json:"fieldMap"`
}

type Mapping struct {
	Metadata
	ID                string        `json:"-"`
	PipelineID        string        `json:"pipelineId"`
	Name              string        `json:"name"`
	TargetSubjectType string        `json:"targetSubjectType"`
	Mapping           MappingConfig `json:"mapping"`
	Status            int           `json:"-"`
}

type Attribute struct {
	Type     string          `json:"type"`
	Lookup   bool            `json:"lookup"`
	Editable bool            `json:"editable"`
	Value    json.RawMessage `json:"value,omitempty"`
}

type Subject struct {
	Metadata
	ID          string               `json:"-"`
	SubjectName string               `json:"subjectName"`
	SubjectType string               `json:"subjectType"`
	Attrs       map[string]Attribute `json:"attrs"`
	Status      int                  `json:"-"`
	UpdatedAt   string               `json:"-"`
}

type Origin struct {
	Kind         string   `json:"kind"`
	SourceID     string   `json:"sourceId,omitempty"`
	SourceName   string   `json:"sourceName,omitempty"`
	PipelineID   string   `json:"pipelineId,omitempty"`
	MappingID    string   `json:"mappingId,omitempty"`
	FileName     string   `json:"fileName,omitempty"`
	Sheet        string   `json:"sheet,omitempty"`
	Row          int      `json:"row,omitempty"`
	InputHeaders []string `json:"inputHeaders,omitempty"`
	OutputField  string   `json:"outputField,omitempty"`
}

type Issue struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Blocking  bool   `json:"blocking"`
	Row       int    `json:"row,omitempty"`
	MappingID string `json:"mappingId,omitempty"`
	FieldKey  string `json:"fieldKey,omitempty"`
}

type Change struct {
	SubjectID     string          `json:"subjectId"`
	SubjectName   string          `json:"subjectName"`
	FieldKey      string          `json:"fieldKey"`
	BeforePresent bool            `json:"beforePresent"`
	Before        json.RawMessage `json:"before,omitempty"`
	Value         json.RawMessage `json:"value"`
	Source        Origin          `json:"source"`
}

type Preview struct {
	Digest     string   `json:"digest"`
	CanConfirm bool     `json:"canConfirm"`
	Changes    []Change `json:"changes"`
	Issues     []Issue  `json:"issues"`
	RowCount   int      `json:"rowCount"`
}

type HistoryEvent struct {
	Value     json.RawMessage `json:"value"`
	UpdatedAt string          `json:"updatedAt"`
	ActorID   string          `json:"actorId"`
	Source    Origin          `json:"source"`
}

type HistoryEntry struct {
	HistoryEvent
	Version       int             `json:"version"`
	BeforePresent bool            `json:"beforePresent"`
	Before        json.RawMessage `json:"before,omitempty"`
}

type ImportResult struct {
	UpdatedSubjects int `json:"updatedSubjects"`
	UpdatedFields   int `json:"updatedFields"`
}
