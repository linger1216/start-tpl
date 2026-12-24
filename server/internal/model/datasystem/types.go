// Package datasystem defines the shared data-system configuration and value types.
package datasystem

import (
	"encoding/json"

	"github.com/gogf/gf/v2/os/gtime"
)

// Actor 是调用方身份。ID 是登录用户;Admin 表示管理员,可见全部资源、可改他人配置。
// 调度等没有会话的内部调用用「资源创建者 ID + Admin=true」构造(可信内部调用)。
type Actor struct {
	ID    string
	Admin bool
}

// Metadata 是所有业务表共有的审计字段,只在服务端内部使用,不对外输出。
type Metadata struct {
	CreatedBy string      `json:"-"`
	UpdatedBy string      `json:"-"`
	CreatedAt *gtime.Time `json:"-"`
	UpdatedAt *gtime.Time `json:"-"`
}

// SourceField 是数据源的一个有效列。
// Key 是业务键,原始数据、治理输出、映射和档案都用它;Excel 直接取表头,
// http/database 取属性名或列名。Label 是界面显示名(中文名),留空时回落到 Key。
// 必填与否不在这里管:源只管把数据接进来,档案要不要这个字段由映射决定。
type SourceField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// 数据源的对接方式。Fields[].Key 的含义随类型变化:
// Excel 是表头文本,http 是 JSON 字段名(支持 a.b 点路径),database 是列名;
// Fields[].Label 统一是界面显示的中文名。
const (
	SourceTypeExcel    = "excel"
	SourceTypeHTTP     = "http"
	SourceTypeDatabase = "database"
)

// HTTPSource 描述「从一个 HTTP 接口拉数据」的全部参数。取数过程见
// source_window.go 的 fetchHTTP,按顺序是:
//
//  1. 组装 URL:保留原地址已有的查询串,再追加分页参数与时间窗口起止;
//  2. 发请求:配了口令就用 Token 走 Bearer;
//     响应体上限 32MB,超时按 TimeoutSeconds;
//  3. 解析 JSON:按 RowsPath 点路径下钻到数组,空路径表示响应本身就是数组;
//  4. 逐行取值:每行按 Fields[].Label 取字段(支持 a.b 点路径),空值不写;
//  5. 翻页:一页页取,直到本页条数少于 PageSize 或达到 MaxPages;
//     总行数超过 5 万、或页数用尽仍可能更多时标记截断 —— 窗口模式下整轮不写。
//
// 只支持 http/https 与 GET/POST(不带请求体),不认别的协议。
type HTTPSource struct {
	Method string `json:"method,omitempty"` // GET 或 POST,空值按 GET
	URL    string `json:"url,omitempty"`    // 只允许 http/https
	// Token 会以 Authorization: Bearer 发送;读取配置时由服务端打码,保存时收到掩码表示沿用原值。
	Token          string `json:"token,omitempty"`
	RowsPath       string `json:"rowsPath,omitempty"`       // 如 data.rows;空表示响应本身是数组
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty"` // 1..300,空值按 30 秒

	// 分页:页码从 PageStart 开始,每页 PageSize 条,最多 MaxPages 页。
	// PageParam 为空表示接口不分页,只请求一次。
	PageParam     string `json:"pageParam,omitempty"`     // 页码参数名,如 page;空=不分页
	PageSizeParam string `json:"pageSizeParam,omitempty"` // 每页条数参数名,如 size;空=只传页码
	PageStart     int    `json:"pageStart,omitempty"`     // 起始页码,默认 1
	PageSize      int    `json:"pageSize,omitempty"`      // 每页条数,默认 200,1..1000
	MaxPages      int    `json:"maxPages,omitempty"`      // 最多翻几页,默认 50,1..500

	// 时间窗口:把窗口起止作为查询参数传给对方,只取时间列落在最近 WindowMinutes 内的行。
	// 两项缺一就走全量重灌。窗口内本次没返回的行会被当成「源里已删除」。
	StartTimeParam string `json:"startTimeParam,omitempty"` // 开始时间参数名,如 start
	EndTimeParam   string `json:"endTimeParam,omitempty"`   // 结束时间参数名,如 end
	TimeFormat     string `json:"timeFormat,omitempty"`     // datetime | unix | unix_ms,默认 datetime
	WindowColumn   string `json:"windowColumn,omitempty"`   // 每行里表示时间的字段,如 updated_at
	KeyColumn      string `json:"keyColumn,omitempty"`      // 每行里唯一标识一行的字段,如 id
	WindowMinutes  int    `json:"windowMinutes,omitempty"`  // 窗口长度,5..43200 分钟;0=全量

	// FullStart 是「首次同步」的起点(按 TimeFormat 写),起止分别用 StartTimeParam/EndTimeParam。
	// 留空表示不带时间参数,由对方接口自己决定给多少;对方默认只返回最近一段时就必须填。
	FullStart string `json:"fullStart,omitempty"`
}

// HTTPProbe 是一次「试调接口」的结果:按当前配置真实请求一次,
// 顺带把地址与响应里能推断出的参数回填给表单(推断不出的留空,由人决定)。
// Error 只表示这次请求或解析失败;此时 Status/Body 仍尽量回填,方便直接看对方返回了什么。
type HTTPProbe struct {
	URL       string `json:"url"` // 实际请求的地址(含分页与窗口参数)
	Status    int    `json:"status"`
	ElapsedMS int64  `json:"elapsedMs"`
	Error     string `json:"error,omitempty"`
	// RowsPath 是推断出的数据路径;根就是数组时为空。
	RowsPath string              `json:"rowsPath,omitempty"`
	RowCount int                 `json:"rowCount"`
	Fields   []string            `json:"fields"`
	Rows     []map[string]string `json:"rows"` // 前几行,键同 Fields
	Body     string              `json:"body"` // 响应原文截断,便于直接看返回

	PageParam      string `json:"pageParam,omitempty"`
	PageSizeParam  string `json:"pageSizeParam,omitempty"`
	StartTimeParam string `json:"startTimeParam,omitempty"`
	EndTimeParam   string `json:"endTimeParam,omitempty"`
	WindowColumn   string `json:"windowColumn,omitempty"`
	KeyColumn      string `json:"keyColumn,omitempty"`
}

// DatabaseCondition 是数据库取数的一个筛选条件。只做「列 运算符 值」,
// 不接收裸 SQL;多个条件按 AND 组合。
// Operator 取值:= != > >= < <= in not_in like not_like is_null is_not_null;
// in/not_in 的 Value 用英文或中文逗号分隔多个值。
type DatabaseCondition struct {
	Column   string `json:"column"`
	Operator string `json:"operator"`
	Value    string `json:"value,omitempty"`
}

// DatabaseSource 描述从业务库的一张表取数,取数过程见 source_window.go 的 fetchDatabase:
//
//  1. 用 Host/Port/Name/User/Password 建一条临时连接(不进全局连接池,用完即弃);
//  2. SELECT Fields[].Key 列,配了窗口时再自动加上 WindowColumn、KeyColumn;
//  3. 窗口模式追加 windowColumn >= 起点 AND < 终点,并默认按该列升序;
//  4. 按 OrderBy(没填就用唯一列)排序,分页把整张表读全,不设行数上限。
//
// 只支持 MySQL。
type DatabaseSource struct {
	Type     string `json:"type,omitempty"` // 只支持 mysql
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Name     string `json:"name,omitempty"`
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"` // 读取时打码,保存时收到掩码表示沿用原值
	Table    string `json:"table,omitempty"`
	OrderBy  string `json:"orderBy,omitempty"` // 只允许「列名 [asc|desc]」列表

	// 窗口增量:只取时间列落在最近 WindowMinutes 内的行。
	// 两项缺一就走全量重灌。窗口内本次没返回的行会被当成「源里已删除」。
	WindowColumn  string `json:"windowColumn,omitempty"`
	KeyColumn     string `json:"keyColumn,omitempty"`
	WindowMinutes int    `json:"windowMinutes,omitempty"`

	// Conditions 是附加在取数查询上的筛选条件,多个条件 AND 组合。
	Conditions []DatabaseCondition `json:"conditions,omitempty"`
}

// DatabaseProbe 是一次「测试连接」的结果:连上后列出表的列,便于勾选有效列。
// Error 只表示连接或查询失败,此时 Columns 为空,错误原文给界面直接显示。
type DatabaseProbe struct {
	ElapsedMS int64    `json:"elapsedMs"`
	Table     string   `json:"table,omitempty"`
	Columns   []string `json:"columns"`
	Error     string   `json:"error,omitempty"`
}

// SyncSchedule 决定这个数据源多久拉一次。manual 表示只手动或推送触发。
// 频率固定按 Asia/Shanghai 计算;它只管「什么时候拉」,是否写入由同步时的数据指纹决定。
type SyncSchedule struct {
	Mode            string `json:"mode,omitempty"` // manual | interval | cron
	IntervalSeconds int    `json:"intervalSeconds,omitempty"`
	Cron            string `json:"cron,omitempty"`
}

// ExcelSource 是 Excel 数据源的读取参数:工作表名、表头行、数据起始行。
type ExcelSource struct {
	Sheet        string `json:"sheet"`
	HeaderRow    int    `json:"headerRow"`
	DataStartRow int    `json:"dataStartRow"`
}

// SourceConfig 是数据源的读取配置。「怎么读」按类型放在对应块里,
// 同一时刻只应有一个块非空(校验会拒绝混填);Fields 三种类型共用。
// 旧数据里 Excel 三字段曾平铺在顶层,由 UnmarshalJSON 兼容读取。
type SourceConfig struct {
	// Fields 是三种来源共用的业务键清单。Label 的含义随类型变化:
	// Excel 是表头文本,http 是 JSON 字段名(支持 a.b 点路径),database 是列名。
	Fields   []SourceField   `json:"fields"`
	Excel    *ExcelSource    `json:"excel,omitempty"`
	HTTP     *HTTPSource     `json:"http,omitempty"`
	Database *DatabaseSource `json:"database,omitempty"`
	// Schedule 是拉取频率;nil 等同 manual。
	Schedule *SyncSchedule `json:"schedule,omitempty"`
	// HookToken 是推送同步用的口令,只在保存时由服务端写入,读取时永远为空。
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

// Source 是一个数据源。Share=1 时同系统其他用户可见(但仍不能改)。
// 同步状态字段由服务端从最近一条同步记录派生,是只读信息,不作为保存入参。
type Source struct {
	Metadata
	ID         string       `json:"-"`
	Name       string       `json:"name"`
	SourceType string       `json:"sourceType"` // excel | http | database,创建后不可改
	Config     SourceConfig `json:"config"`
	Share      int          `json:"share"` // 0 私有,1 共享
	Status     int          `json:"-"`     // 0 停用,1 启用
	CanManage  bool         `json:"canManage"`
	// 同步状态是服务端维护的只读信息,不作为保存入参。
	NextSyncAt     *gtime.Time `json:"nextSyncAt,omitempty"`     // 下次定时触发时间;manual 为空
	LastSyncedAt   *gtime.Time `json:"lastSyncedAt,omitempty"`   // 最近一次跑完的时间
	LastSyncStatus string      `json:"lastSyncStatus,omitempty"` // success | failed
	LastSyncError  string      `json:"lastSyncError,omitempty"`
	// 健康状态由定时检查维护,只有接口与数据库源会检测。
	HealthStatus    string      `json:"healthStatus,omitempty"` // healthy | unhealthy,空为未检测
	HealthError     string      `json:"healthError,omitempty"`
	HealthCheckedAt *gtime.Time `json:"healthCheckedAt,omitempty"`
}

const (
	SourceHealthHealthy   = "healthy"
	SourceHealthUnhealthy = "unhealthy"
)

// SyncRun 是一次同步执行的记录:谁触发、取到多少、写了多少、成功还是失败。
// 它同时充当队列:入队时 RunStatus=pending,worker 抢占后改 running,结束写 success/failed。
type SyncRun struct {
	Metadata
	ID       string `json:"-"`
	SourceID string `json:"sourceId"`
	// MappingID 非空表示这次只跑这一条映射;空表示整个数据源的全部映射。
	MappingID string `json:"mappingId,omitempty"`
	// SourceName 只在按主体类型查在建任务时补上,列表接口不必额外查。
	SourceName  string `json:"sourceName,omitempty"`
	TriggerKind string `json:"triggerKind"` // hook | schedule | manual
	RunStatus   string `json:"runStatus"`   // pending | running | success | failed
	FetchedRows int    `json:"fetchedRows"`
	// ProcessedRows 是已经跑完治理的行数;与 FetchedRows 相除就是进度。
	ProcessedRows   int `json:"processedRows"`
	UpdatedSubjects int `json:"updatedSubjects"`
	CreatedSubjects int `json:"createdSubjects"`
	UpdatedFields   int `json:"updatedFields"`
	// SkippedFields 是因类型不符或取值冲突没写进档案的字段数。
	SkippedFields int `json:"skippedFields"`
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
	// SyncTriggerImport 是原始数据导入完成后顺带触发的建档。
	SyncTriggerImport = "import"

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
	// Options 非空时前端渲染成下拉选项,避免用户手打格式串。
	Options []string `json:"options,omitempty"`
}

// OperatorDef 是写在 Go 代码里的算子定义。新增算子只需在注册表里加一条,不用改 API 或数据库。
//
// Params 声明算子可接受的参数及其默认值;Run 收到的 params 已合并好默认值。
type OperatorDef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
	// Type 是输出值的类型建议(text/date/number/boolean/array),治理步骤默认采用它。
	Type    string          `json:"type,omitempty"`
	Params  []OperatorParam `json:"params,omitempty"`
	Inputs  []OperatorSlot  `json:"inputs"`
	Outputs []OperatorSlot  `json:"outputs"`
	// Samples 是详情页效果预览用的样例输入。
	Samples []map[string]string                                               `json:"samples,omitempty"`
	Run     func(inputs, params map[string]string) (map[string]string, error) `json:"-"`
}

// RawArchive 是原始数据行最近一次同步的入档结果,只在详情追溯时读取。
type RawArchive struct {
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
	At      string `json:"at,omitempty"`
}

// RawRecord 是一条原始数据记录:cells 的键是数据源业务键,值是该单元格的原始文本。
// 没有行号:原始数据不定义业务字段,顺序由写入时间决定。
// 窗口增量写入的行还带 source_key/source_time,用于识别「同一行」和圈定覆盖范围。
type RawRecord struct {
	Metadata
	ID       string            `json:"-"`
	SourceID string            `json:"sourceId"`
	Cells    map[string]string `json:"cells"`
	Status   int               `json:"-"`
	// Archive 是这条原始数据最近一次同步的入档结果:
	// done 已入档 / partial 部分入档 / skipped 未入档 / failed 出错 / pending 未处理。
	Archive *RawArchive `json:"archive,omitempty"`
}

// RawImportResult 是写入原始数据的统计。覆盖导入时 Replaced 是覆盖前的行数。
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
// JSON 用短键:op/in/out。in/out 的键是算子槽位 Key,值是本数据源里的业务键。
// params 只保存被显式覆盖的参数;group 只用于编辑器把同一行的算子链还原成一行。
type Step struct {
	OperatorID string            `json:"op"`
	Inputs     map[string]string `json:"in"`
	Outputs    map[string]string `json:"out"`
	Params     map[string]string `json:"params,omitempty"`
	Group      string            `json:"group,omitempty"`
}

// OutputField 是治理的输出字段。Key 是业务键,Label 是用户写的中文名。
// FromRaw 非空时直接取原始列的值,跳过算子产出;空值不写,是否必填由映射决定。
type OutputField struct {
	Key     string `json:"key"`
	Label   string `json:"label,omitempty"`
	Type    string `json:"type"` // text | date | number | boolean | array
	FromRaw string `json:"fromRaw,omitempty"`
}

// OutputSchema 是一次治理产出的字段清单,映射只能引用这里的 Key。
// JSON 直接写成数组(字段清单),不再包一层 {"fields": ...}。
type OutputSchema struct {
	Fields []OutputField `json:"-"`
}

func (o OutputSchema) MarshalJSON() ([]byte, error) {
	if o.Fields == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(o.Fields)
}

func (o *OutputSchema) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &o.Fields)
}

// StepPreviewRow 是步骤预览的一行:输入槽值与输出槽值都以槽位 Key 为键。
// Origin 是这一行进入算子链之前的原值(链首步的输入),用于展示「治理前后」。
type StepPreviewRow struct {
	Inputs  map[string]string `json:"inputs"`
	Outputs map[string]string `json:"outputs"`
	Origin  map[string]string `json:"origin,omitempty"`
	Error   string            `json:"error,omitempty"`
}

// MappingPreview 是拿现有原始数据试跑一份映射后的统计,用于保存前看效果。
type MappingPreview struct {
	Rows        int                 `json:"rows"`
	Matched     int                 `json:"matched"`
	Created     int                 `json:"created"`
	Changes     int                 `json:"changes"`
	Links       int                 `json:"links"`
	IssueCounts []PreviewIssueCount `json:"issueCounts"`
}

// PreviewIssueCount 按 issue 文案归并计数,统计数字只看这个就够了。
type PreviewIssueCount struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

// PipelineRowPreview 是整条治理跑前若干行原始数据后的输出值,按输出字段 Key 取值。
type PipelineRowPreview struct {
	Fields []OutputField       `json:"fields"`
	Rows   []map[string]string `json:"rows"`
}

// Pipeline 是一条数据治理配置:一组按顺序执行的步骤,产出一份输出字段。
// 同一数据源可以有多条治理,各自映射到不同的主体类型。
type Pipeline struct {
	Metadata
	ID        string       `json:"-"`
	SourceID  string       `json:"sourceId"`
	Name      string       `json:"name"`
	Steps     []Step       `json:"steps"`
	Output    OutputSchema `json:"fields"`
	Share     int          `json:"share"`
	Status    int          `json:"-"` // 0 停用,1 启用;停用后同步会跳过
	CanManage bool         `json:"canManage"`
}

// MatchStrategy 是一条定位档案的策略。
// Match 的键是主体档案属性(业务键),值是本治理的输出字段 Key —— 方向不能反。
// Modes 可选:键同 Match,值为 value(默认值匹配)/contains(数据源包含主体)/within(数据源被主体包含);
// SourceY 可选:空间匹配时源坐标的 Y 字段,留空表示 Match 对应字段本身存 x,y 或 GeoJSON。
// 多条策略按顺序尝试,先命中先用。
type MatchStrategy struct {
	Key     string            `json:"key"`
	Match   map[string]string `json:"match"`
	Modes   map[string]string `json:"modes,omitempty"`
	SourceY map[string]string `json:"sourceY,omitempty"`
}

// FieldMap 是一条写入规则。From 是一个或多个治理输出字段 Key:
// 单字段直接取值;多字段时数字类型相加,其他类型按顺序拼接。
// WriteMode 为 fill_empty 时只在档案该字段为空时写入,否则一律覆盖。
type FieldMap struct {
	From      []string `json:"from"`
	WriteMode string   `json:"writeMode,omitempty"`
	// Presence 决定字段不存在时怎么办:any(空)更新或新建、existing 只更新已有字段、
	// missing 只新建缺失字段。它和 WriteMode 是两件事。
	Presence string `json:"presence,omitempty"`
}

// UnmarshalJSON 兼容旧配置里的单字符串 from。
func (f *FieldMap) UnmarshalJSON(data []byte) error {
	type plain FieldMap
	var raw struct {
		plain
		From json.RawMessage `json:"from"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*f = FieldMap(raw.plain)
	f.From = nil
	if len(raw.From) == 0 || string(raw.From) == "null" {
		return nil
	}
	var single string
	if json.Unmarshal(raw.From, &single) == nil {
		if single != "" {
			f.From = []string{single}
		}
		return nil
	}
	return json.Unmarshal(raw.From, &f.From)
}

// MappingConfig 是一条映射的匹配与写入规则。
// FieldMap 的键是主体档案属性(业务键),值描述从哪个治理字段取值。
type MappingConfig struct {
	// Mode 为空或 copy 表示把治理字段复制进主体档案;link 表示只把原始记录关联到主体档案。
	Mode            string              `json:"mode,omitempty"`
	MatchStrategies []MatchStrategy     `json:"matchStrategies"`
	FieldMap        map[string]FieldMap `json:"fieldMap"`
	// OnMissing 决定找不到主体档案时怎么办:空(或 skip)跳过该行,create 用未命中的行新建档案。
	OnMissing string `json:"onMissing,omitempty"`
}

// Mapping 把一条治理映射到一种主体类型:按 MatchStrategies 找档案,按 FieldMap 写字段。
type Mapping struct {
	Metadata
	ID                string        `json:"-"`
	PipelineID        string        `json:"pipelineId"`
	Name              string        `json:"name"`
	TargetSubjectType string        `json:"targetSubjectType"`
	Mapping           MappingConfig `json:"mapping"`
	Status            int           `json:"-"`
}

// Attribute 是档案里的一个字段。map 的键是对外业务键(拼音)。
type Attribute struct {
	Type string `json:"type"` // text | date | number | boolean | array
	// Label 是用户写的中文名,map 的 key 仍然是对外的业务键(拼音)。
	Label string          `json:"label,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
}

// SubjectTypeSchema 是一个主体类型的字段定义,映射编辑器用它把字段选择变成下拉。
// Label 是类型的中文名,取自没有字段值的占位档案(如「人」「房」);没有占位时为空。
type SubjectTypeSchema struct {
	Type  string `json:"type"`
	Label string `json:"label,omitempty"`
	// ID 是类型定义自己的 id:类型是档案的容器,不借用任何一份档案来存定义。
	ID     string               `json:"id,omitempty"`
	Fields []SubjectFieldSchema `json:"fields"`
}

// SubjectTypeCount 是某类主体档案的数量;只有一条时带 id,流程页可直接打开详情。
type SubjectTypeCount struct {
	Type    string `json:"type"`
	Total   int    `json:"total"`
	FirstID string `json:"firstId,omitempty"`
}

// SubjectFieldSchema 是字段的业务键与显示名;业务键写进映射,显示名给用户看。
type SubjectFieldSchema struct {
	Key   string `json:"key"`
	Label string `json:"label,omitempty"`
	Type  string `json:"type"`
	// Fixed 为真表示清单默认展示、参与搜索的固定字段;为假(或没在类型定义里)就是扩展字段。
	Fixed bool `json:"fixed,omitempty"`
	// Masked 为真表示页面上把值打码显示(如手机号、身份证);导出仍给原值。
	Masked bool `json:"masked,omitempty"`
}

// SubjectFieldUsage 是类型里一个扩展字段的统计:多少份档案有它的值。
type SubjectFieldUsage struct {
	SubjectFieldSchema
	Count int `json:"count"`
	Total int `json:"total"`
}

// SubjectFieldFilter 是档案清单上的一个字段筛选:字段 + 值。
type SubjectFieldFilter struct {
	Field string `json:"field"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

// SubjectFilterField 是档案清单可筛选的字段及其选项值。
type SubjectFilterField struct {
	Key    string   `json:"key"`
	Label  string   `json:"label,omitempty"`
	Type   string   `json:"type"`
	Masked bool     `json:"masked,omitempty"`
	Values []string `json:"values"`
}

// Subject 是一份主体档案。SubjectType 决定它属于哪类主体(people/house/...),
// Attrs 是字段表;属性值都是按 Type 校验过的 JSON 标量。
type Subject struct {
	Metadata
	ID          string               `json:"-"`
	SubjectName string               `json:"subjectName"`
	SubjectType string               `json:"subjectType"`
	Attrs       map[string]Attribute `json:"attrs"`
	// RemoveAttrs 是要删掉的字段;属性没出现在 Attrs 里只表示这次没改它,不算删除。
	RemoveAttrs []string `json:"removeAttrs,omitempty"`
	Status      int      `json:"-"`
	UpdatedAt   string   `json:"-"`
}

// Origin 记录一个值从哪来:哪次导入、哪份文件、文件里哪一行。
// 它随每次写入存档,是字段历史与关系图的依据。
type Origin struct {
	Kind         string   `json:"kind"` // import | manual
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

// Issue 是导入/同步过程中发现的一条问题。
// Blocking 为真的问题会中止整轮;非阻断的只跳过对应的行或字段。
type Issue struct {
	Code      string `json:"code"` // subject_not_found / ambiguous_subject / field_conflict ...
	Message   string `json:"message"`
	Blocking  bool   `json:"blocking"`
	Row       int    `json:"row,omitempty"`
	MappingID string `json:"mappingId,omitempty"`
	FieldKey  string `json:"fieldKey,omitempty"`
}

// Change 是一条待写入的字段变更。Before 是写入前的值(没有则为空),
// Value 是本次要写的值;Source 说明它来自哪次导入的哪一行。
type Change struct {
	SubjectID   string `json:"subjectId"`
	SubjectName string `json:"subjectName"`
	// SubjectType 只在未命中新建档案时填:新建需要用目标类型落库。
	SubjectType   string          `json:"subjectType,omitempty"`
	FieldKey      string          `json:"fieldKey"`
	BeforePresent bool            `json:"beforePresent"`
	Before        json.RawMessage `json:"before,omitempty"`
	Value         json.RawMessage `json:"value"`
	// ValueType 是多字段合并写入时的结果类型;单字段沿用治理输出类型,留空。
	ValueType string `json:"valueType,omitempty"`
	Source    Origin `json:"source"`
}

// Preview 是一次导入的预演结果。Digest 绑定「文件 + 配置 + 命中档案」,
// 确认导入时如果任何一项变了会被拒绝,要求重新预览。
type Preview struct {
	Digest     string   `json:"digest"`
	CanConfirm bool     `json:"canConfirm"`
	Changes    []Change `json:"changes"`
	// Links 是仅关联型映射会建立的关联条数;文件导入没有原始记录主键,只统计不落库。
	Links    int     `json:"links"`
	Issues   []Issue `json:"issues"`
	RowCount int     `json:"rowCount"`
}

// HistoryEvent 是档案字段历史里的一次写入。
type HistoryEvent struct {
	Value     json.RawMessage `json:"value"`
	UpdatedAt string          `json:"updatedAt"`
	ActorID   string          `json:"actorId"`
	Source    Origin          `json:"source"`
}

// HistoryEntry 是展示用的历史条目:在事件之上带上版本号与写入前的值。
type HistoryEntry struct {
	HistoryEvent
	Version       int             `json:"version"`
	BeforePresent bool            `json:"beforePresent"`
	Before        json.RawMessage `json:"before,omitempty"`
	// ActorName 是操作人的显示名,读取时查出来;事件里只存 actorId。
	ActorName string `json:"actorName,omitempty"`
}

// SubjectProfileField 是档案详情里的一个字段(只带展示需要的信息)。
type SubjectProfileField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

// SubjectProfileSource 是某个数据源写进这份档案的扩展字段。
type SubjectProfileSource struct {
	SourceID   string                `json:"sourceId,omitempty"`
	SourceName string                `json:"sourceName"`
	Fields     []SubjectProfileField `json:"fields"`
}

// SubjectGeometryPoint 是档案自身的点(经纬度,WGS-84)。
type SubjectGeometryPoint struct {
	Lng float64 `json:"lng"`
	Lat float64 `json:"lat"`
}

// SubjectGeometryPolygon 是一个面:外环 + 若干个洞,坐标都是 [经度, 纬度]。
type SubjectGeometryPolygon struct {
	Outer [][]float64   `json:"outer"`
	Holes [][][]float64 `json:"holes"`
}

// SubjectGeometryFace 是一张面,可能由多个多边形组成。
type SubjectGeometryFace struct {
	Polygons []SubjectGeometryPolygon `json:"polygons"`
}

// SubjectGeometryLayer 是上层面:哪个档案的面、什么类型、叫什么。
type SubjectGeometryLayer struct {
	SubjectID   string              `json:"subjectId"`
	SubjectType string              `json:"subjectType"`
	Name        string              `json:"name"`
	Face        SubjectGeometryFace `json:"face"`
}

// SubjectGeometry 是档案在地图上的样子:自身的点与面,加上上层的面。
type SubjectGeometry struct {
	SubjectID   string                 `json:"subjectId"`
	SubjectType string                 `json:"subjectType"`
	Name        string                 `json:"name"`
	Point       *SubjectGeometryPoint  `json:"point,omitempty"`
	Face        *SubjectGeometryFace   `json:"face,omitempty"`
	Layers      []SubjectGeometryLayer `json:"layers"`
}

// SubjectProfile 把档案字段按来源拆开:人工维护进公共字段,导入的按数据源分组。
type SubjectProfile struct {
	Subject Subject `json:"subject"`
	// UpdatedAt 是这份档案最后被写入的时间:Subject 的 Metadata 不出 JSON,单独提一个展示字段。
	UpdatedAt string                 `json:"updatedAt,omitempty"`
	Common    []SubjectProfileField  `json:"common"`
	Sources   []SubjectProfileSource `json:"sources"`
}

// ImportResult 是一次导入实际写入的量。
type ImportResult struct {
	UpdatedSubjects int `json:"updatedSubjects"`
	UpdatedFields   int `json:"updatedFields"`
	CreatedSubjects int `json:"createdSubjects"`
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
	Type  string `json:"type"`
	Value string `json:"value"`
}

// SubjectRelations 是一份档案的全部关联:谁构建了它(Origins)、它和谁相关(Related)。
type SubjectRelations struct {
	Origins []SubjectOrigin  `json:"origins"`
	Related []RelatedSubject `json:"related"`
}

// RecordLink 是仅关联型映射在同步时算出来的一条「原始记录 → 主体档案」关系。
// RawRecordID 在文件导入预览里为空,因为那时原始记录还没落库。
type RecordLink struct {
	SubjectID   string `json:"subjectId"`
	SubjectName string `json:"subjectName"`
	SubjectType string `json:"subjectType"`
	RawRecordID string `json:"rawRecordId"`
	SourceID    string `json:"sourceId"`
	MappingID   string `json:"mappingId"`
	Row         int    `json:"row"`
}

// SubjectRecordField 是关联记录里的一列;顺序与数据源字段定义一致。
type SubjectRecordField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// SubjectRecord 是主体档案详情里的一条关联原始记录。数据仍取自原始数据表,不复制进档案。
type SubjectRecord struct {
	ID          string `json:"id"`
	RawRecordID string `json:"rawRecordId"`
	SourceID    string `json:"sourceId"`
	SourceName  string `json:"sourceName"`
	MappingID   string `json:"mappingId"`
	MappingName string `json:"mappingName"`
	CreatedAt   string `json:"createdAt"`
	// Reason 是这条原始记录为什么关联到这份档案:按映射规则说清命中的字段或空间包含关系。
	Reason string `json:"reason"`
	// OwnRecord 为真表示这条原始记录就是本档案自己的建档来源行(自身原始记录),
	// 不是和其他档案/数据的关联,页面要分开说明。
	OwnRecord bool                 `json:"ownRecord"`
	Cells     map[string]string    `json:"cells"`
	Fields    []SubjectRecordField `json:"fields"`
}

// DeleteImpactItem 是删除影响里的一个关联对象。
type DeleteImpactItem struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

// DeleteImpactGroup 是一组阻塞删除的引用。
type DeleteImpactGroup struct {
	Kind    string             `json:"kind"`
	Label   string             `json:"label"`
	Message string             `json:"message,omitempty"`
	Count   int                `json:"count"`
	Items   []DeleteImpactItem `json:"items"`
}

// DeleteImpactEffect 是删除会连带清理或解除关联的数据。
type DeleteImpactEffect struct {
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Action string `json:"action"` // delete | detach
	Count  int    `json:"count"`
}

// DeleteImpactChoice 是管理员可选的强制处理方式。
type DeleteImpactChoice struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Danger      bool   `json:"danger"`
}

// DeleteImpact 是删除前的引用与后果预检结果。
type DeleteImpact struct {
	Target       string               `json:"target"`
	Targets      []DeleteImpactItem   `json:"targets"`
	Blockers     []DeleteImpactGroup  `json:"blockers"`
	Effects      []DeleteImpactEffect `json:"effects"`
	Choices      []DeleteImpactChoice `json:"choices"`
	ForceAllowed bool                 `json:"forceAllowed"`
}
