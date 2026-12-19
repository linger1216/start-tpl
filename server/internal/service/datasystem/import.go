package datasystem

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/xlsx"
	"stacktpl/server/internal/model/entity"
)

type importConfig struct {
	source   Source
	pipeline Pipeline
	mappings []Mapping
}

type workbookUpload struct {
	name string
	data []byte
	hash string
}

func decodeWorkbook(name, content string) (workbookUpload, error) {
	return decodeWorkbookLimit(name, content, xlsx.DefaultLimit)
}

// decodeWorkbookLimit 与 decodeWorkbook 相同,但按调用方给的限制校验大小
// (原始数据导入放宽到 50 MB,治理导入仍是 5 MB)。
func decodeWorkbookLimit(name, content string, limit xlsx.Limit) (workbookUpload, error) {
	name = strings.TrimSpace(name)
	if name == "" || !strings.EqualFold(path.Ext(name), ".xlsx") ||
		strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return workbookUpload{}, configError(errors.New("请选择 .xlsx 文件"))
	}
	encoding := base64.StdEncoding
	tooLarge := configError(fmt.Errorf("Excel 文件不能超过 %d MB", limit.FileBytes/(1024*1024)))
	if int64(len(content)) > int64(encoding.EncodedLen(int(limit.FileBytes))) {
		return workbookUpload{}, tooLarge
	}
	data, err := encoding.DecodeString(content)
	if err != nil || len(data) == 0 {
		return workbookUpload{}, configError(errors.New("Excel 文件内容无效"))
	}
	if int64(len(data)) > limit.FileBytes {
		return workbookUpload{}, tooLarge
	}
	hash := sha256.Sum256(data)
	return workbookUpload{name: name, data: data, hash: hex.EncodeToString(hash[:])}, nil
}

func getImportConfig(ctx context.Context, actor Actor, pipelineID string) (importConfig, error) {
	pipeline, err := GetPipeline(ctx, actor, pipelineID)
	if err != nil {
		return importConfig{}, err
	}
	source, err := GetSource(ctx, actor, pipeline.SourceID)
	if err != nil {
		return importConfig{}, err
	}
	if pipeline.Status != 1 || source.Status != 1 {
		return importConfig{}, gerror.NewCode(consts.CodeConflict, "请先启用数据源及数据治理配置")
	}
	var rows []entity.DataMapping
	if err = dao.DataMapping.Ctx(ctx).Where("pipeline_id", pipelineID).Where("status", 1).OrderAsc("id").Scan(&rows); err != nil {
		return importConfig{}, err
	}
	mappings, err := dataResources(rows, decodeMapping)
	if err != nil {
		return importConfig{}, err
	}
	if len(mappings) == 0 {
		return importConfig{}, gerror.NewCode(consts.CodeConflict, "请先为该治理配置建立并启用数据映射")
	}
	return importConfig{source: source, pipeline: pipeline, mappings: mappings}, nil
}

func (config importConfig) fingerprint() string {
	type configState struct {
		ID        string
		UpdatedAt string
		Values    any
	}
	states := make([]configState, 0, 2+len(config.mappings))
	states = append(states,
		configState{config.source.ID, metadataStamp(config.source.Metadata), config.source},
		configState{config.pipeline.ID, metadataStamp(config.pipeline.Metadata), config.pipeline},
	)
	for _, mapping := range config.mappings {
		states = append(states, configState{mapping.ID, metadataStamp(mapping.Metadata), mapping})
	}
	// Persisted typed JSON objects contain only values supported by encoding/json.
	body, _ := json.Marshal(states)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func metadataStamp(metadata Metadata) string {
	if metadata.UpdatedAt == nil {
		return ""
	}
	return metadata.UpdatedAt.Time.UTC().Format(time.RFC3339Nano)
}

func importSubjects(ctx context.Context, tx gdb.TX, mappings []Mapping) ([]Subject, error) {
	types := make([]string, 0, len(mappings))
	for _, mapping := range mappings {
		types = append(types, mapping.TargetSubjectType)
	}
	slices.Sort(types)
	types = slices.Compact(types)

	model := dao.DataSubject.Ctx(ctx).FieldsEx("history_json").Where("status", 1).
		WhereIn("subject_type", types).OrderAsc("id")
	if tx != nil {
		model = model.TX(tx)
	}
	var records []entity.DataSubject
	if err := model.Scan(&records); err != nil {
		return nil, err
	}
	return dataResources(records, decodeSubject)
}

func makeImportPreview(upload workbookUpload, actor Actor, config importConfig, rows []GovernedRow, issues []Issue, subjects []Subject, fieldTypes map[string]map[string]string) (Preview, error) {
	preview := Preview{Changes: []Change{}, Issues: append([]Issue{}, issues...), RowCount: len(rows)}
	for _, issue := range issues {
		if issue.Blocking {
			return preview, nil
		}
	}
	changes, links, mappingIssues, matchedSubjects := computeMatch(upload.name, config.source, config.pipeline, config.mappings, subjects, rows, fieldTypes)
	preview.Changes = append(preview.Changes, changes...)
	preview.Links = len(links)
	preview.Issues = append(preview.Issues, mappingIssues...)
	preview.CanConfirm = len(changes) > 0
	if len(links) > 0 {
		preview.Issues = append(preview.Issues, mappingIssue("link_on_sync", "仅关联记录会在数据源同步时建立", "", "", 0))
	}

	matched := make(map[string]bool, len(matchedSubjects)+len(changes))
	for _, id := range matchedSubjects {
		matched[id] = true
	}
	for _, change := range changes {
		matched[change.SubjectID] = true
	}

	type subjectState struct {
		ID, UpdatedAt string
		Subject       Subject
	}
	states := make([]subjectState, 0, len(matched))
	for _, subject := range subjects {
		if matched[subject.ID] {
			states = append(states, subjectState{subject.ID, subject.UpdatedAt, subject})
		}
	}
	payload := struct {
		ActorID, File, FileName, Config string
		Subjects                        []subjectState
		Preview                         Preview
	}{actor.ID, upload.hash, upload.name, config.fingerprint(), states, preview}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Preview{}, err
	}
	hash := sha256.Sum256(encoded)
	preview.Digest = hex.EncodeToString(hash[:])
	return preview, nil
}

func PreviewImport(ctx context.Context, actor Actor, pipelineID, fileName, content string) (Preview, error) {
	upload, err := decodeWorkbook(fileName, content)
	if err != nil {
		return Preview{}, err
	}
	config, subjects, err := importPreviewSnapshot(ctx, actor, pipelineID)
	if err != nil {
		return Preview{}, err
	}
	rows, issues, err := GovernWorkbook(upload.data, config.source.Config, config.pipeline.Steps, config.pipeline.Output)
	if err != nil {
		return Preview{}, err
	}
	blocking := false
	for _, issue := range issues {
		if issue.Blocking {
			blocking = true
			break
		}
	}
	var fieldTypes map[string]map[string]string
	if !blocking {
		types, err := ListSubjectTypes(ctx)
		if err != nil {
			return Preview{}, err
		}
		if err = validateMappingFieldTypes(config.pipeline, config.mappings, rows, types); err != nil {
			return Preview{}, err
		}
		fieldTypes = subjectTypeFieldTypes(types)
	}
	return makeImportPreview(upload, actor, config, rows, issues, subjects, fieldTypes)
}

func importPreviewSnapshot(ctx context.Context, actor Actor, pipelineID string) (importConfig, []Subject, error) {
	dataWrites.Lock()
	defer dataWrites.Unlock()
	config, err := getImportConfig(ctx, actor, pipelineID)
	if err != nil {
		return importConfig{}, nil, err
	}
	subjects, err := importSubjects(ctx, nil, config.mappings)
	return config, subjects, err
}

func ConfirmImport(ctx context.Context, actor Actor, pipelineID, fileName, content, digest string) (ImportResult, error) {
	upload, err := decodeWorkbook(fileName, content)
	if err != nil {
		return ImportResult{}, err
	}

	dataWrites.Lock()
	config, err := getImportConfig(ctx, actor, pipelineID)
	dataWrites.Unlock()
	if err != nil {
		return ImportResult{}, importConfigChanged(err)
	}
	rows, issues, err := GovernWorkbook(upload.data, config.source.Config, config.pipeline.Steps, config.pipeline.Output)
	if err != nil {
		return ImportResult{}, err
	}
	fingerprint := config.fingerprint()

	dataWrites.Lock()
	defer dataWrites.Unlock()
	config, err = getImportConfig(ctx, actor, pipelineID)
	if err != nil {
		return ImportResult{}, importConfigChanged(err)
	}
	if fingerprint != config.fingerprint() {
		return ImportResult{}, stalePreview()
	}
	blocking := false
	for _, issue := range issues {
		if issue.Blocking {
			blocking = true
			break
		}
	}
	var fieldTypes map[string]map[string]string
	if !blocking {
		types, err := ListSubjectTypes(ctx)
		if err != nil {
			return ImportResult{}, err
		}
		if err = validateMappingFieldTypes(config.pipeline, config.mappings, rows, types); err != nil {
			return ImportResult{}, err
		}
		fieldTypes = subjectTypeFieldTypes(types)
	}
	var result ImportResult
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		subjects, err := importSubjects(ctx, tx, config.mappings)
		if err != nil {
			return err
		}
		preview, err := makeImportPreview(upload, actor, config, rows, issues, subjects, fieldTypes)
		if err != nil {
			return err
		}
		if !preview.CanConfirm || preview.Digest != digest {
			return stalePreview()
		}
		result, err = commitImportChanges(ctx, tx, actor, config.pipeline.Output, preview.Changes, subjects)
		return err
	})
	if err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

// validateChangeFieldTypes 在真正落库前再对每条变更核对主体类型字段定义，
// 覆盖预检无法枚举到的新建档案候选和多来源合并结果。
func validateChangeFieldTypes(ctx context.Context, outputTypes map[string]string, changes []Change, subjects []Subject) error {
	if len(changes) == 0 {
		return nil
	}
	types, err := ListSubjectTypes(ctx)
	if err != nil {
		return err
	}
	schemas := make(map[string]map[string]SubjectFieldSchema, len(types))
	typeLabels := make(map[string]string, len(types))
	for _, item := range types {
		fields := make(map[string]SubjectFieldSchema, len(item.Fields))
		for _, field := range item.Fields {
			fields[field.Key] = field
		}
		schemas[item.Type] = fields
		typeLabels[item.Type] = item.Label
	}
	subjectTypes := make(map[string]string, len(subjects))
	for _, subject := range subjects {
		subjectTypes[subject.ID] = subject.SubjectType
	}
	for _, change := range changes {
		subjectType := subjectTypes[change.SubjectID]
		if subjectType == "" {
			subjectType = change.SubjectType
		}
		field, ok := schemas[subjectType][change.FieldKey]
		if !ok {
			continue
		}
		actualType := changeValueType(change, outputTypes)
		if actualType == "" || actualType == field.Type {
			continue
		}
		typeName := typeLabels[subjectType]
		if typeName == "" {
			typeName = subjectType
		}
		fieldName := field.Label
		if fieldName == "" {
			fieldName = change.FieldKey
		}
		return configError(fmt.Errorf("主体类型「%s」的字段「%s」定义为%s，但映射第 %d 行实际产出%s；请先把主体类型里的该字段类型改为%s后再运行",
			typeName, fieldName, subjectValueTypeLabel(field.Type), change.Source.Row,
			subjectValueTypeLabel(actualType), subjectValueTypeLabel(actualType)))
	}
	return nil
}

func importConfigChanged(err error) error {
	switch gerror.Code(err).Code() {
	case consts.CodeNotFound.Code(), consts.CodeConflict.Code():
		return stalePreview()
	default:
		return err
	}
}

func stalePreview() error {
	return gerror.NewCode(consts.CodeConflict, "文件、配置或档案已变化，请重新预览")
}

func commitImportChanges(ctx context.Context, tx gdb.TX, actor Actor, output OutputSchema, changes []Change, subjects []Subject) (ImportResult, error) {
	groups := make(map[string][]Change)
	for _, change := range changes {
		groups[change.SubjectID] = append(groups[change.SubjectID], change)
	}
	outputTypes := make(map[string]string, len(output.Fields))
	outputLabels := make(map[string]string, len(output.Fields))
	for _, field := range output.Fields {
		outputTypes[field.Key] = field.Type
		outputLabels[field.Key] = field.Label
	}
	// 老治理配置的输出没有中文名:退到这次写入带回来的来源表头,别再让档案字段显示业务键。
	for _, change := range changes {
		key := change.Source.OutputField
		if outputLabels[key] != "" || len(change.Source.InputHeaders) == 0 {
			continue
		}
		outputLabels[key] = change.Source.InputHeaders[0]
	}
	if err := validateChangeFieldTypes(ctx, outputTypes, changes, subjects); err != nil {
		return ImportResult{}, err
	}

	// importSubjects orders rows by ID. Keep the same order when taking write locks.
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, expected := range subjects {
		updates, ok := groups[expected.ID]
		if !ok {
			continue
		}
		row, err := lockedSubject(ctx, tx, expected.ID)
		if err != nil {
			return ImportResult{}, importConfigChanged(err)
		}
		current, history, err := subjectSnapshot(row)
		if err != nil {
			return ImportResult{}, err
		}
		if !sameImportSubject(expected, current) {
			return ImportResult{}, stalePreview()
		}
		for _, change := range updates {
			attr, exists := current.Attrs[change.FieldKey]
			attrType := changeValueType(change, outputTypes)
			if attrType != "" && (!exists || attr.Type != attrType) {
				attr.Type = attrType
			}
			// 导入字段沿用治理输出的中文名;旧档案没存过中文名时也顺手补上,业务键不变。
			if attr.Label == "" {
				attr.Label = outputLabels[change.Source.OutputField]
			}
			if attr.Type == "" {
				return ImportResult{}, fmt.Errorf("缺少治理输出字段 %q", change.Source.OutputField)
			}
			attr.Value = change.Value
			current.Attrs[change.FieldKey] = attr
			history.appendValue(change.FieldKey, change.Value, now, actor.ID, change.Source)
		}
		data, err := subjectUpdate(current.Attrs, history, actor.ID)
		if err != nil {
			return ImportResult{}, err
		}
		if _, err = dao.DataSubject.Ctx(ctx).TX(tx).Where("id", current.ID).Data(data).Update(); err != nil {
			return ImportResult{}, err
		}
	}
	// 未命中新建的档案:分组 ID 不在已有档案里,逐份建出来再补字段。
	known := make(map[string]bool, len(subjects))
	for _, subject := range subjects {
		known[subject.ID] = true
	}
	updated := 0
	created := 0
	for id, updates := range groups {
		if known[id] {
			updated++
			continue
		}
		if len(updates) == 0 {
			continue
		}
		attrs := make(map[string]Attribute, len(updates))
		history := make(subjectHistory)
		for _, change := range updates {
			attrs[change.FieldKey] = Attribute{
				Type: changeValueType(change, outputTypes), Label: outputLabels[change.Source.OutputField], Value: change.Value,
			}
			// 建档值也记来源,档案详情才能按数据源分 Tab 展示扩展字段。
			history.appendValue(change.FieldKey, change.Value, now, actor.ID, change.Source)
		}
		data, err := subjectUpdate(attrs, history, actor.ID)
		if err != nil {
			return ImportResult{}, err
		}
		data.Id, data.CreatedBy = ids.New(), actor.ID
		data.SubjectType, data.Status = updates[0].SubjectType, 1
		if _, err = dao.DataSubject.Ctx(ctx).TX(tx).Data(data).Insert(); err != nil {
			return ImportResult{}, err
		}
		created++
	}
	return ImportResult{UpdatedSubjects: updated, UpdatedFields: len(changes), CreatedSubjects: created}, nil
}

func sameImportSubject(expected, current Subject) bool {
	if expected.UpdatedAt != current.UpdatedAt || expected.Status != current.Status ||
		expected.SubjectName != current.SubjectName || expected.SubjectType != current.SubjectType ||
		len(expected.Attrs) != len(current.Attrs) {
		return false
	}
	for key, field := range expected.Attrs {
		actual, exists := current.Attrs[key]
		if !exists || field.Type != actual.Type || field.Label != actual.Label ||
			(field.Value == nil) != (actual.Value == nil) || !EqualValue(field.Value, actual.Value) {
			return false
		}
	}
	return true
}

// changeValueType 优先采用合并写入带回来的结果类型,单字段仍按治理输出声明推断。
func changeValueType(change Change, outputTypes map[string]string) string {
	declared := change.ValueType
	if declared == "" {
		declared = outputTypes[change.Source.OutputField]
	}
	return outputTypeFor(declared, change.Value)
}

// outputTypeFor 以治理输出声明为基础;值实际是 JSON 数组时升级成 array,
// 避免用户忘了把字段类型切成数组后,档案里出现「text 类型却存数组」。
func outputTypeFor(declared string, value json.RawMessage) string {
	trimmed := bytes.TrimSpace(value)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var items []json.RawMessage
		if json.Unmarshal(trimmed, &items) == nil {
			return "array"
		}
	}
	return declared
}
