package bi

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/library/dbconn"
	"stacktpl/server/internal/model/bi"
)

const (
	// invalidReferenceName 是引用数据系统资源已失效时的展示文案。
	invalidReferenceName = "引用已失效"
	virtualRawTableName  = "data_raw"
	virtualSubjectTable  = "data_subject"
)

// resolvedField 是内置数据集虚拟表的一列定义。
type resolvedField struct {
	Key   string
	Label string
	Type  string
}

// resolvedSource 是数据源解析后的内部结构:引用型数据源会实时补全连接与字段,
// 供探测、结构读取与后续查询引擎统一使用。
type resolvedSource struct {
	ID         string
	Name       string
	SourceType string
	RefID      string
	RefName    string
	Connection bi.Connection
	Fields     []resolvedField
	TableName  string
}

// flexInt 兼容 JSON 中端口写成数字或数字字符串的情况。
type flexInt int

func (value *flexInt) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "" || text == "null" {
		*value = 0
		return nil
	}
	text = strings.Trim(text, `"`)
	text = strings.TrimSpace(text)
	if text == "" {
		*value = 0
		return nil
	}
	if number, err := strconv.Atoi(text); err == nil {
		*value = flexInt(number)
		return nil
	}
	decimal, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return fmt.Errorf("无效的端口: %s", string(data))
	}
	*value = flexInt(int(decimal))
	return nil
}

// internalSourceField 是数据系统数据源 / 主体类型的字段定义。
type internalSourceField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
}

// internalDatabaseConfig 是数据系统 database 数据源的连接配置。
type internalDatabaseConfig struct {
	Type     string  `json:"type"`
	Host     string  `json:"host"`
	Port     flexInt `json:"port"`
	Name     string  `json:"name"`
	User     string  `json:"user"`
	Password string  `json:"password"`
	Table    string  `json:"table"`
}

// internalDataSourceConfig 是 data_source.config_json 中 BI 需要的部分。
type internalDataSourceConfig struct {
	Fields   []internalSourceField   `json:"fields"`
	Database *internalDatabaseConfig `json:"database"`
}

type dataSourceConfigSnapshot struct {
	ID         string
	Name       string
	SourceType string
	ConfigRaw  string
}

func decodeInternalDataSourceConfig(raw string) (internalDataSourceConfig, error) {
	var config internalDataSourceConfig
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return config, nil
	}
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		return internalDataSourceConfig{}, err
	}
	return config, nil
}

// referencedDatabaseConnection 把数据系统 database 配置映射为 BI 连接与引擎。
func referencedDatabaseConnection(config internalDataSourceConfig) (string, bi.Connection, error) {
	if config.Database == nil {
		return "", bi.Connection{}, badRequestError("引用的数据源缺少数据库连接配置")
	}
	engine := dbconn.NormalizeEngine(config.Database.Type)
	if engine != bi.SourceTypeMySQL && engine != bi.SourceTypePostgreSQL {
		return "", bi.Connection{}, badRequestError("引用的数据源不支持该数据库类型: " + config.Database.Type)
	}
	connection := normalizeDataSourceConnection(bi.Connection{
		Host:     config.Database.Host,
		Port:     int(config.Database.Port),
		Database: config.Database.Name,
		Username: config.Database.User,
		Password: config.Database.Password,
	})
	return engine, connection, nil
}

func loadDataSourceConfigRecord(ctx context.Context, id string) (dataSourceConfigSnapshot, bool, error) {
	record, err := g.DB().Model("data_source").
		WhereNull("deleted_at").
		Where("id", id).
		Fields("id", "name", "source_type", "config_json").
		One()
	if err != nil {
		return dataSourceConfigSnapshot{}, false, err
	}
	if record.IsEmpty() {
		return dataSourceConfigSnapshot{}, false, nil
	}
	return dataSourceConfigSnapshot{
		ID:         recordString(record, "id"),
		Name:       recordString(record, "name"),
		SourceType: recordString(record, "source_type"),
		ConfigRaw:  recordString(record, "config_json"),
	}, true, nil
}

func loadVisibleDataSourceConfigRecord(ctx context.Context, actor Actor, id string) (dataSourceConfigSnapshot, bool, error) {
	model := g.DB().Model("data_source").WhereNull("deleted_at").Where("id", id)
	if !actor.Admin {
		model = model.Where("(created_by = ? OR share = 1)", actor.ID)
	}
	record, err := model.Fields("id", "name", "source_type", "config_json").One()
	if err != nil {
		return dataSourceConfigSnapshot{}, false, err
	}
	if record.IsEmpty() {
		return dataSourceConfigSnapshot{}, false, nil
	}
	return dataSourceConfigSnapshot{
		ID:         recordString(record, "id"),
		Name:       recordString(record, "name"),
		SourceType: recordString(record, "source_type"),
		ConfigRaw:  recordString(record, "config_json"),
	}, true, nil
}

// resolveReferencedDatabaseSource 实时解析引用数据系统 database 数据源的连接。
func resolveReferencedDatabaseSource(ctx context.Context, item DataSource) (resolvedSource, error) {
	snapshot, found, err := loadDataSourceConfigRecord(ctx, item.RefID)
	if err != nil {
		return resolvedSource{}, err
	}
	if !found {
		return resolvedSource{}, notFoundError("引用的数据源")
	}
	if snapshot.SourceType != "" && snapshot.SourceType != "database" {
		return resolvedSource{}, badRequestError("引用的数据源不是数据库类型")
	}
	config, err := decodeInternalDataSourceConfig(snapshot.ConfigRaw)
	if err != nil {
		return resolvedSource{}, badRequestError("引用的数据源配置格式无效")
	}
	engine, connection, err := referencedDatabaseConnection(config)
	if err != nil {
		return resolvedSource{}, err
	}
	return resolvedSource{
		ID:         item.ID,
		Name:       item.Name,
		SourceType: engine,
		RefID:      item.RefID,
		RefName:    snapshot.Name,
		Connection: connection,
	}, nil
}

func resolveInternalRawSource(ctx context.Context, item DataSource) (resolvedSource, error) {
	refID := strings.TrimSpace(item.RefID)
	if refID == "" {
		return resolvedSource{}, badRequestError("内置原始数据未指定引用数据源")
	}
	snapshot, found, err := loadDataSourceConfigRecord(ctx, refID)
	if err != nil {
		return resolvedSource{}, err
	}
	if !found {
		return resolvedSource{}, notFoundError("引用的数据源")
	}
	config, err := decodeInternalDataSourceConfig(snapshot.ConfigRaw)
	if err != nil {
		return resolvedSource{}, badRequestError("引用的数据源配置格式无效")
	}
	fields := make([]resolvedField, 0, len(config.Fields))
	for _, field := range config.Fields {
		key := strings.TrimSpace(field.Key)
		if key == "" {
			continue
		}
		fields = append(fields, resolvedField{Key: key, Label: field.Label, Type: "text"})
	}
	return resolvedSource{
		ID:         item.ID,
		Name:       item.Name,
		SourceType: SourceTypeInternalRaw,
		RefID:      refID,
		RefName:    snapshot.Name,
		Fields:     fields,
		TableName:  virtualRawTableName,
	}, nil
}

func resolveInternalSubjectSource(ctx context.Context, item DataSource) (resolvedSource, error) {
	code := strings.TrimSpace(item.RefID)
	if code == "" {
		return resolvedSource{}, badRequestError("主体档案未指定引用主体类型")
	}
	record, err := g.DB().Model("data_subject_type").
		WhereNull("deleted_at").
		Where("code", code).
		Fields("code", "name", "fields_json").
		One()
	if err != nil {
		return resolvedSource{}, err
	}
	if record.IsEmpty() {
		return resolvedSource{}, notFoundError("引用的主体类型")
	}
	var subjectFields []internalSourceField
	if raw := strings.TrimSpace(recordString(record, "fields_json")); raw != "" {
		if err = json.Unmarshal([]byte(raw), &subjectFields); err != nil {
			return resolvedSource{}, badRequestError("引用的主体类型字段定义无效")
		}
	}
	fields := make([]resolvedField, 0, len(subjectFields))
	for _, field := range subjectFields {
		key := strings.TrimSpace(field.Key)
		if key == "" {
			continue
		}
		fieldType := strings.TrimSpace(field.Type)
		if fieldType == "" {
			fieldType = "text"
		}
		fields = append(fields, resolvedField{Key: key, Label: field.Label, Type: fieldType})
	}
	return resolvedSource{
		ID:         item.ID,
		Name:       item.Name,
		SourceType: SourceTypeInternalSubject,
		RefID:      code,
		RefName:    recordString(record, "name"),
		Fields:     fields,
		TableName:  virtualSubjectTable,
	}, nil
}

// resolveDataSourceItem 把一条 BI 数据源记录解析为可执行的数据源结构。
func resolveDataSourceItem(ctx context.Context, item DataSource) (resolvedSource, error) {
	sourceType := normalizeSourceType(item.SourceType)
	switch sourceType {
	case SourceTypeInternalRaw:
		return resolveInternalRawSource(ctx, item)
	case SourceTypeInternalSubject:
		return resolveInternalSubjectSource(ctx, item)
	case SourceTypeMySQL, SourceTypePostgreSQL:
		if strings.TrimSpace(item.RefID) != "" {
			return resolveReferencedDatabaseSource(ctx, item)
		}
		return resolvedSource{
			ID:         item.ID,
			Name:       item.Name,
			SourceType: sourceType,
			Connection: normalizeDataSourceConnection(item.Connection),
		}, nil
	default:
		return resolvedSource{}, badRequestError("暂不支持的数据源类型: " + item.SourceType)
	}
}

// loadResolvedDataSource 读取数据源并解析引用(内部查询用,不做可见性过滤)。
func loadResolvedDataSource(ctx context.Context, id string) (resolvedSource, error) {
	record, err := g.DB().Model(dataSourceKind.table).WhereNull("deleted_at").Where("id", id).One()
	if err != nil {
		return resolvedSource{}, err
	}
	if record.IsEmpty() {
		return resolvedSource{}, notFoundError("数据源")
	}
	item, err := decodeDataSourceRecord(record)
	if err != nil {
		return resolvedSource{}, err
	}
	return resolveDataSourceItem(ctx, item)
}

// loadVisibleResolvedDataSource 在可见性校验后读取并解析数据源。
func loadVisibleResolvedDataSource(ctx context.Context, actor Actor, id string) (resolvedSource, error) {
	record, err := visibleResourceRecord(ctx, dataSourceKind, actor, id, "数据源")
	if err != nil {
		return resolvedSource{}, err
	}
	item, err := decodeDataSourceRecord(record)
	if err != nil {
		return resolvedSource{}, err
	}
	return resolveDataSourceItem(ctx, item)
}

// attachDataSourceRefNames 批量补全数据源行的引用名称与引用型数据库的实时连接。
func attachDataSourceRefNames(ctx context.Context, items []DataSource) error {
	sourceIDs := make([]string, 0, len(items))
	subjectCodes := make([]string, 0, len(items))
	seenSources := map[string]bool{}
	seenSubjects := map[string]bool{}
	for _, item := range items {
		refID := strings.TrimSpace(item.RefID)
		if refID == "" {
			continue
		}
		if item.SourceType == SourceTypeInternalSubject {
			if !seenSubjects[refID] {
				seenSubjects[refID] = true
				subjectCodes = append(subjectCodes, refID)
			}
			continue
		}
		if !seenSources[refID] {
			seenSources[refID] = true
			sourceIDs = append(sourceIDs, refID)
		}
	}
	sourceSnapshots := map[string]dataSourceConfigSnapshot{}
	if len(sourceIDs) > 0 {
		records, err := g.DB().Model("data_source").
			WhereNull("deleted_at").
			WhereIn("id", sourceIDs).
			Fields("id", "name", "source_type", "config_json").
			All()
		if err != nil {
			return err
		}
		for _, record := range records {
			snapshot := dataSourceConfigSnapshot{
				ID:         recordString(record, "id"),
				Name:       recordString(record, "name"),
				SourceType: recordString(record, "source_type"),
				ConfigRaw:  recordString(record, "config_json"),
			}
			sourceSnapshots[snapshot.ID] = snapshot
		}
	}
	subjectNames := map[string]string{}
	if len(subjectCodes) > 0 {
		records, err := g.DB().Model("data_subject_type").
			WhereNull("deleted_at").
			WhereIn("code", subjectCodes).
			Fields("code", "name").
			All()
		if err != nil {
			return err
		}
		for _, record := range records {
			subjectNames[recordString(record, "code")] = recordString(record, "name")
		}
	}
	for index := range items {
		item := &items[index]
		refID := strings.TrimSpace(item.RefID)
		if refID == "" {
			item.RefName = ""
			continue
		}
		if item.SourceType == SourceTypeInternalSubject {
			if name, found := subjectNames[refID]; found {
				item.RefName = name
			} else {
				item.RefName = invalidReferenceName
			}
			continue
		}
		snapshot, found := sourceSnapshots[refID]
		if !found {
			item.RefName = invalidReferenceName
			continue
		}
		item.RefName = snapshot.Name
		if item.SourceType != SourceTypeMySQL && item.SourceType != SourceTypePostgreSQL {
			continue
		}
		config, err := decodeInternalDataSourceConfig(snapshot.ConfigRaw)
		if err != nil || config.Database == nil {
			continue
		}
		engine, connection, err := referencedDatabaseConnection(config)
		if err != nil {
			continue
		}
		connection.Password = ""
		item.SourceType = engine
		item.Connection = connection
	}
	return nil
}

func internalSchemaColumns(fields []resolvedField, reserved map[string]bool, fallbackType string) []bi.ColumnInfo {
	columns := make([]bi.ColumnInfo, 0, len(fields)+5)
	for _, field := range fields {
		key := strings.TrimSpace(field.Key)
		if key == "" || reserved[strings.ToLower(key)] {
			continue
		}
		fieldType := strings.TrimSpace(field.Type)
		if fieldType == "" {
			fieldType = fallbackType
		}
		columns = append(columns, bi.ColumnInfo{Name: key, Type: fieldType, Comment: field.Label})
	}
	return columns
}

// buildInternalRawTableSchema 构造 internal_raw 的虚拟表 data_raw。
func buildInternalRawTableSchema(source resolvedSource) bi.TableInfo {
	reserved := map[string]bool{
		"source_time": true, "source_key": true,
		"created_at": true, "updated_at": true, "id": true,
	}
	columns := internalSchemaColumns(source.Fields, reserved, "text")
	columns = append(columns,
		bi.ColumnInfo{Name: "source_time", Type: "datetime", Comment: "源端时间"},
		bi.ColumnInfo{Name: "source_key", Type: "text", Comment: "源端唯一键"},
		bi.ColumnInfo{Name: "created_at", Type: "datetime", Comment: "创建时间"},
		bi.ColumnInfo{Name: "updated_at", Type: "datetime", Comment: "更新时间"},
		bi.ColumnInfo{Name: "id", Type: "text", Comment: "主键", IsPrimaryKey: true},
	)
	comment := "数据系统原始数据"
	if source.RefName != "" {
		comment += "：" + source.RefName
	}
	return bi.TableInfo{Name: virtualRawTableName, Comment: comment, Columns: columns}
}

// buildInternalSubjectTableSchema 构造 internal_subject 的虚拟表 data_subject。
func buildInternalSubjectTableSchema(source resolvedSource) bi.TableInfo {
	reserved := map[string]bool{
		"updated_at": true, "created_at": true, "id": true,
	}
	columns := internalSchemaColumns(source.Fields, reserved, "text")
	columns = append(columns,
		bi.ColumnInfo{Name: "updated_at", Type: "datetime", Comment: "更新时间"},
		bi.ColumnInfo{Name: "created_at", Type: "datetime", Comment: "创建时间"},
		bi.ColumnInfo{Name: "id", Type: "text", Comment: "主键", IsPrimaryKey: true},
	)
	comment := "数据系统主体档案"
	if source.RefName != "" {
		comment += "：" + source.RefName
	}
	return bi.TableInfo{Name: virtualSubjectTable, Comment: comment, Columns: columns}
}

func isInternalSourceType(sourceType string) bool {
	normalized := normalizeSourceType(sourceType)
	return normalized == SourceTypeInternalRaw || normalized == SourceTypeInternalSubject
}
