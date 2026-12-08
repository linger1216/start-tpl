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

// 数据源的对接方式。Fields[].Header 的含义随类型变化:
// Excel 是表头文本,http 是 JSON 字段名(支持 a.b 点路径),database 是列名。
const (
	SourceTypeExcel    = "excel"
	SourceTypeHTTP     = "http"
	SourceTypeDatabase = "database"
)

// HTTPSource 描述一次接口取数。RowsPath 指向响应里放数据的字段(如 data.rows),
// 留空表示响应本身就是数组。
type HTTPSource struct {
	Method         string            `json:"method,omitempty"`
	URL            string            `json:"url,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Token          string            `json:"token,omitempty"`
	RowsPath       string            `json:"rowsPath,omitempty"`
	TimeoutSeconds int               `json:"timeoutSeconds,omitempty"`

	// 分页:页码从 PageStart 开始,每页 PageSize 条,最多 MaxPages 页。
	PageParam     string `json:"pageParam,omitempty"`
	PageSizeParam string `json:"pageSizeParam,omitempty"`
	PageStart     int    `json:"pageStart,omitempty"`
	PageSize      int    `json:"pageSize,omitempty"`
	MaxPages      int    `json:"maxPages,omitempty"`

	// 时间窗口:把窗口起止作为查询参数传给对方,只取时间列落在最近 WindowMinutes 内的行。
	// 两项缺一就走全量重灌。
	StartTimeParam string `json:"startTimeParam,omitempty"`
	EndTimeParam   string `json:"endTimeParam,omitempty"`
	TimeFormat     string `json:"timeFormat,omitempty"` // datetime | unix | unix_ms
	WindowColumn   string `json:"windowColumn,omitempty"`
	KeyColumn      string `json:"keyColumn,omitempty"`
	WindowMinutes  int    `json:"windowMinutes,omitempty"`
}

// DatabaseCondition 是数据库取数的一个筛选条件。只做「列 运算符 值」,
// 不拼裸 SQL:条件可校验、可推导,也构造不出注入。
type DatabaseCondition struct {
	Column   string `json:"column"`
	Operator string `json:"operator"`
	Value    string `json:"value,omitempty"`
}

// DatabaseSource 描述从业务库的一张表取数。条件之间 AND / OR 由 Match 决定。
type DatabaseSource struct {
	Type       string              `json:"type,omitempty"`
	Host       string              `json:"host,omitempty"`
	Port       int                 `json:"port,omitempty"`
	Name       string              `json:"name,omitempty"`
	User       string              `json:"user,omitempty"`
	Password   string              `json:"password,omitempty"`
	Table      string              `json:"table,omitempty"`
	Conditions []DatabaseCondition `json:"conditions,omitempty"`
	Match      string              `json:"match,omitempty"`
	OrderBy    string              `json:"orderBy,omitempty"`
	Limit      int                 `json:"limit,omitempty"`

	// 窗口增量:只取时间列落在最近 WindowMinutes 内的行。
	// 两项缺一就走全量重灌。
	WindowColumn  string `json:"windowColumn,omitempty"`
	KeyColumn     string `json:"keyColumn,omitempty"`
	WindowMinutes int    `json:"windowMinutes,omitempty"`
}

// SyncSchedule 决定这个数据源由谁、什么时候触发同步。manual 表示只手动或推送触发。
type SyncSchedule struct {
	Mode            string `json:"mode,omitempty"`
	IntervalSeconds int    `json:"intervalSeconds,omitempty"`
	Cron            string `json:"cron,omitempty"`
	Timezone        string `json:"timezone,omitempty"`
}

// ExcelSource 是 Excel 数据源的读取参数:工作表名、表头行、数据起始行。
type ExcelSource struct {
	Sheet        string `json:"sheet"`
	HeaderRow    int    `json:"headerRow"`
	DataStartRow int    `json:"dataStartRow"`
}

type SourceConfig struct {
	// Fields 是三种来源共用的业务键清单。Header 的含义随类型变化:
	// Excel 是表头文本,http 是 JSON 字段名(支持 a.b 点路径),database 是列名。
	Fields   []SourceField   `json:"fields"`
	Excel    *ExcelSource    `json:"excel,omitempty"`
	HTTP     *HTTPSource     `json:"http,omitempty"`
	Database *DatabaseSource `json:"database,omitempty"`
	Schedule *SyncSchedule   `json:"schedule,omitempty"`
	// HookToken 是推送同步用的口令,只在保存时由服务端写入。
	HookToken string `json:"hookToken,omitempty"`
}

// ExcelSpec 返回 Excel 读取参数;非 Excel 源返回零值。
func (c SourceConfig) ExcelSpec() ExcelSource {
	if c.Excel == nil {
		return ExcelSource{}
	}
	return *c.Excel
}

// UnmarshalJSON 兼容早期的扁平配置:sheet/headerRow/dataStartRow 曾经直接放在顶层。
func (c *SourceConfig) UnmarshalJSON(data []byte) error {
	type plain SourceConfig
	decoded := struct {
		*plain
		Sheet        string `json:"sheet"`
		HeaderRow    int    `json:"headerRow"`
		DataStartRow int    `json:"dataStartRow"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if c.Excel == nil && (decoded.Sheet != "" || decoded.HeaderRow != 0 || decoded.DataStartRow != 0) {
		c.Excel = &ExcelSource{Sheet: decoded.Sheet, HeaderRow: decoded.HeaderRow, DataStartRow: decoded.DataStartRow}
	}
	return nil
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
	// 同步状态是服务端维护的只读信息,不作为保存入参。
	NextSyncAt     *gtime.Time `json:"nextSyncAt,omitempty"`
	LastSyncedAt   *gtime.Time `json:"lastSyncedAt,omitempty"`
	LastSyncStatus string      `json:"lastSyncStatus,omitempty"`
	LastSyncError  string      `json:"lastSyncError,omitempty"`
}

// SyncRun 是一次同步执行的记录:谁触发、取到多少、写了多少、成功还是失败。
type SyncRun struct {
	Metadata
	ID              string `json:"-"`
	SourceID        string `json:"sourceId"`
	TriggerKind     string `json:"triggerKind"`
	RunStatus       string `json:"runStatus"`
	FetchedRows     int    `json:"fetchedRows"`
	UpdatedSubjects int    `json:"updatedSubjects"`
	UpdatedFields   int    `json:"updatedFields"`
	// DataChanged 表示这次取到的数据和上次不同,前端用来区分「没变化」。
	DataChanged bool        `json:"dataChanged"`
	Error       string      `json:"error,omitempty"`
	StartedAt   *gtime.Time `json:"startedAt"`
	FinishedAt  *gtime.Time `json:"finishedAt,omitempty"`
	DurationMs  int         `json:"durationMs"`
}

// 同步触发来源与运行状态。
const (
	SyncTriggerHook     = "hook"
	SyncTriggerSchedule = "schedule"
	SyncTriggerManual   = "manual"

	SyncStatusPending = "pending"
	SyncStatusRunning = "running"
	SyncStatusSuccess = "success"
	SyncStatusFailed  = "failed"
)

// OperatorSlot 是算子上的一个输入/输出槽:Key 给程序用,Label 给人看。
type OperatorSlot struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// OperatorParam 是算子的一个参数槽:注册项给默认值,治理步骤可按需覆盖。
type OperatorParam struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Default  string `json:"default,omitempty"`
	Hint     string `json:"hint,omitempty"`
	Required bool   `json:"required,omitempty"`
}

// OperatorDef 是写在 Go 代码里的算子定义。新增算子只需在注册表里加一条,不用改 API 或数据库。
//
// Params 声明算子可接受的参数及其默认值;Run 收到的 params 已合并好默认值。
type OperatorDef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
	// Type 是输出值的类型建议(text/date/number/boolean),治理步骤默认采用它。
	Type    string                                                            `json:"type,omitempty"`
	Params  []OperatorParam                                                   `json:"params,omitempty"`
	Inputs  []OperatorSlot                                                    `json:"inputs"`
	Outputs []OperatorSlot                                                    `json:"outputs"`
	Samples []map[string]string                                               `json:"samples,omitempty"`
	Run     func(inputs, params map[string]string) (map[string]string, error) `json:"-"`
}

// RawRecord 是一条原始数据记录:cells 的键是数据源业务键,值是该单元格的原始文本。
// 没有行号:原始数据不定义业务字段,顺序由写入时间决定。
type RawRecord struct {
	Metadata
	ID       string            `json:"-"`
	SourceID string            `json:"sourceId"`
	Cells    map[string]string `json:"cells"`
	Status   int               `json:"-"`
}

// RawImportResult 是 Excel 导入原始数据的统计。
type RawImportResult struct {
	Inserted int `json:"inserted"`
	Replaced int `json:"replaced"`
	Skipped  int `json:"skipped"`
}

// OperatorSample 是算子预览的一行:同一组输入槽值,给出各输出槽的结果。
type OperatorSample struct {
	Inputs  map[string]string `json:"inputs"`
	Outputs map[string]string `json:"outputs"`
	Error   string            `json:"error,omitempty"`
}

// Step 是治理步骤:引用一个代码注册的算子,并绑定本数据源里实际的输入/输出字段。
//
// Inputs / Outputs 的键是算子槽位 Key,值是本数据源里的业务键。
// Params 只保存被显式覆盖的参数;未填的参数在运行时取注册项默认值。
type Step struct {
	OperatorID string            `json:"operatorId"`
	Inputs     map[string]string `json:"inputs"`
	Outputs    map[string]string `json:"outputs"`
	Params     map[string]string `json:"params,omitempty"`
	// Group 标记同一行里的算子链;执行与校验都不看它,只用于编辑器把多步还原成一行。
	Group string `json:"group,omitempty"`
}

// OutputField 是治理输出字段。Label 是用户写的中文名,业务键仍是 Key。
type OutputField struct {
	Key      string `json:"key"`
	Label    string `json:"label,omitempty"`
	Type     string `json:"type"`
	FromRaw  string `json:"fromRaw,omitempty"`
	Required bool   `json:"required,omitempty"`
}

type OutputSchema struct {
	Fields []OutputField `json:"fields"`
}

// StepPreviewRow 是步骤预览的一行:输入槽值与输出槽值都以槽位 Key 为键。
// Origin 是这一行进入算子链之前的原值(链首步的输入),用于展示「治理前后」。
type StepPreviewRow struct {
	Inputs  map[string]string `json:"inputs"`
	Outputs map[string]string `json:"outputs"`
	Origin  map[string]string `json:"origin,omitempty"`
	Error   string            `json:"error,omitempty"`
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
	Type   string `json:"type"`
	Lookup bool   `json:"lookup"`
	// Label 是用户写的中文名,map 的 key 仍然是对外的业务键(拼音)。
	Label string          `json:"label,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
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

// SubjectOrigin 是一组「把字段写进这份档案」的来源:数据源 → 治理 → 映射 → 档案。
// 同一组配置换文件导入就是另一条来源,所以文件与工作表也是来源身份的一部分。
type SubjectOrigin struct {
	SourceID      string   `json:"sourceId,omitempty"`
	SourceName    string   `json:"sourceName,omitempty"`
	PipelineID    string   `json:"pipelineId,omitempty"`
	PipelineName  string   `json:"pipelineName,omitempty"`
	MappingID     string   `json:"mappingId,omitempty"`
	MappingName   string   `json:"mappingName,omitempty"`
	FileName      string   `json:"fileName,omitempty"`
	Sheet         string   `json:"sheet,omitempty"`
	Fields        []string `json:"fields"`
	Rows          int      `json:"rows"`
	LastUpdatedAt string   `json:"lastUpdatedAt,omitempty"`
}

// SubjectLink 说明两份档案为什么连在一起:同一个字段(业务键或中文名相同)取了同一个值。
type SubjectLink struct {
	FieldKey         string `json:"fieldKey"`
	FieldLabel       string `json:"fieldLabel,omitempty"`
	TargetFieldKey   string `json:"targetFieldKey"`
	TargetFieldLabel string `json:"targetFieldLabel,omitempty"`
	Value            string `json:"value"`
}

// RelatedSubject 是与当前档案有共同字段值的另一份档案。
type RelatedSubject struct {
	ID          string        `json:"id"`
	SubjectName string        `json:"subjectName"`
	SubjectType string        `json:"subjectType"`
	Links       []SubjectLink `json:"links"`
	// Fields 是对方档案自己的字段值 —— 关联图上要看到的是数据,不是关系本身。
	Fields []RelatedField `json:"fields"`
}

// RelatedField 是关联档案的一个有值字段。
type RelatedField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// SubjectRelations 是一份档案的全部关联:谁构建了它(Origins)、它和谁相关(Related)。
type SubjectRelations struct {
	Origins []SubjectOrigin  `json:"origins"`
	Related []RelatedSubject `json:"related"`
}
