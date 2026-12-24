package datasystem

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

type matchPair struct {
	attribute string
	output    string
	mode      string
	sourceY   string
}

type spatialPairIndex struct {
	Subjects  []spatialSubject
	BySubject map[*Subject]*spatialGeometry
	Grid      *spatialGridIndex
}

type strategyIndex struct {
	key   string
	pairs []matchPair
	// 每个条件单独建索引:普通条件按字段值(数组按元素展开)建倒排,
	// 空间条件预先解析主体 GeoJSON,避免每行重复解析。
	pairHits    []map[string][]*Subject
	pairSpatial []spatialPairIndex
}

type compiledMapping struct {
	mapping    Mapping
	strategies []strategyIndex
	fieldKeys  []string
	fieldTypes map[string]string
}

type candidateKey struct {
	subjectID string
	fieldKey  string
}

type fieldCandidate struct {
	Change
	valueType string
	// writeMode 决定合并候选时是否要跳过同值覆盖(overwrite 无条件写)。
	writeMode string
}

func ComputePreview(fileName string, source Source, pipeline Pipeline, mappings []Mapping, subjects []Subject, rows []GovernedRow) ([]Change, []Issue, []string) {
	changes, _, issues, matched := computeMatch(fileName, source, pipeline, mappings, subjects, rows)
	return changes, issues, matched
}

// ComputeRecordLinks 返回仅关联型映射算出的关联;复制型映射返回空。
func ComputeRecordLinks(fileName string, source Source, pipeline Pipeline, mappings []Mapping, subjects []Subject, rows []GovernedRow) ([]RecordLink, []Issue, []string) {
	_, links, issues, matched := computeMatch(fileName, source, pipeline, mappings, subjects, rows)
	return links, issues, matched
}

func computeMatch(fileName string, source Source, pipeline Pipeline, mappings []Mapping, subjects []Subject, rows []GovernedRow, schemaTypes ...map[string]map[string]string) ([]Change, []RecordLink, []Issue, []string) {
	byType := make(map[string][]*Subject)
	for i := range subjects {
		subject := &subjects[i]
		if subject.Status == 1 {
			byType[subject.SubjectType] = append(byType[subject.SubjectType], subject)
		}
	}
	var fieldTypes map[string]map[string]string
	if len(schemaTypes) > 0 {
		fieldTypes = schemaTypes[0]
	}
	compiled := make([]compiledMapping, len(mappings))
	for index, mapping := range mappings {
		compiled[index] = compileMapping(mapping, byType[mapping.TargetSubjectType])
		compiled[index].fieldTypes = fieldTypes[mapping.TargetSubjectType]
	}
	candidates := make(map[candidateKey][]fieldCandidate)
	links := make([]RecordLink, 0)
	matched := make(map[string]struct{})
	issues := make([]Issue, 0)
	for _, row := range rows {
		for _, mapping := range compiled {
			isLink := mappingMode(mapping.mapping.Mapping) == mappingModeLink
			hits, issue := findSubjects(mapping, row, matched, isLink)
			if issue != nil {
				// 未命中且配置了「新建档案」:把这一行变成一条档案的新字段值。
				if issue.Code == "subject_not_found" && mapping.mapping.Mapping.OnMissing == "create" {
					created, createdIssues := newSubjectCandidates(fileName, source, pipeline, mapping, row)
					for _, change := range created {
						key := candidateKey{subjectID: change.SubjectID, fieldKey: change.FieldKey}
						candidates[key] = append(candidates[key], change)
					}
					issues = append(issues, createdIssues...)
					// 没有任何字段可写时不会真的建档,别报「将新建」。
					if len(created) > 0 {
						issues = append(issues, mappingIssue("subject_created", "未找到档案，将新建", mapping.mapping.ID, "", row.Row))
					}
					continue
				}
				issues = append(issues, *issue)
				continue
			}
			if isLink {
				for _, subject := range hits {
					links = append(links, RecordLink{
						SubjectID: subject.ID, SubjectName: subject.SubjectName, SubjectType: subject.SubjectType,
						RawRecordID: row.RawRecordID, SourceID: source.ID, MappingID: mapping.mapping.ID, Row: row.Row,
					})
				}
				continue
			}
			subject := hits[0]
			changes, fieldIssues := rowCandidates(fileName, source, pipeline, mapping, row, subject)
			for _, change := range changes {
				key := candidateKey{subjectID: change.SubjectID, fieldKey: change.FieldKey}
				candidates[key] = append(candidates[key], change)
			}
			issues = append(issues, fieldIssues...)
		}
	}
	changes, candidateIssues := resolveCandidates(candidates)
	issues = append(issues, candidateIssues...)
	slices.SortFunc(issues, compareImportIssue)
	return changes, links, issues, sortedRuleKeys(matched)
}

func compileMapping(mapping Mapping, subjects []*Subject) compiledMapping {
	result := compiledMapping{
		mapping:    mapping,
		strategies: make([]strategyIndex, 0, len(mapping.Mapping.MatchStrategies)),
		fieldKeys:  sortedRuleKeys(mapping.Mapping.FieldMap),
	}
	for _, strategy := range mapping.Mapping.MatchStrategies {
		index := strategyIndex{
			key:         strategy.Key,
			pairs:       make([]matchPair, 0, len(strategy.Match)),
			pairHits:    make([]map[string][]*Subject, 0, len(strategy.Match)),
			pairSpatial: make([]spatialPairIndex, 0, len(strategy.Match)),
		}
		for _, attribute := range sortedRuleKeys(strategy.Match) {
			mode := matchModeOf(strategy, attribute)
			pair := matchPair{attribute: attribute, output: strategy.Match[attribute], mode: mode}
			if isSpatialMatchMode(mode) {
				pair.sourceY = strings.TrimSpace(strategy.SourceY[attribute])
			}
			index.pairs = append(index.pairs, pair)
		}
		for _, pair := range index.pairs {
			if isSpatialMatchMode(pair.mode) {
				spatial := spatialPairIndex{BySubject: map[*Subject]*spatialGeometry{}}
				for _, subject := range subjects {
					attr, exists := subject.Attrs[pair.attribute]
					if !exists {
						continue
					}
					geometry, err := parseSpatialGeometryCached(attr.Value)
					if err != nil || geometry == nil {
						continue
					}
					spatial.Subjects = append(spatial.Subjects, spatialSubject{Subject: subject, Geometry: geometry})
					spatial.BySubject[subject] = geometry
				}
				spatial.Grid = buildSpatialGridIndex(spatial.Subjects)
				index.pairHits = append(index.pairHits, nil)
				index.pairSpatial = append(index.pairSpatial, spatial)
				continue
			}
			hits := make(map[string][]*Subject)
			for _, subject := range subjects {
				attr, exists := subject.Attrs[pair.attribute]
				if !exists {
					continue
				}
				for _, value := range matchValueIdentities(attr.Value) {
					hits[value] = append(hits[value], subject)
				}
			}
			index.pairHits = append(index.pairHits, hits)
			index.pairSpatial = append(index.pairSpatial, spatialPairIndex{})
		}
		result.strategies = append(result.strategies, index)
	}
	return result
}

// matchValueIdentities 把一个字段值拆成可比对的标量身份。
// 数组按元素展开:标量 × 数组、数组 × 标量、数组 × 数组都能落到「有没有共同元素」。
func matchValueIdentities(raw json.RawMessage) []string {
	trimmed := bytes.TrimSpace(raw)
	if EmptyValue(trimmed) {
		return nil
	}
	if trimmed[0] == '[' {
		var items []json.RawMessage
		if err := json.Unmarshal(trimmed, &items); err == nil {
			seen := make(map[string]bool, len(items))
			result := make([]string, 0, len(items))
			for _, item := range items {
				if EmptyValue(item) {
					continue
				}
				identity := scalarIdentity(item)
				if seen[identity] {
					continue
				}
				seen[identity] = true
				result = append(result, identity)
			}
			return result
		}
	}
	return []string{scalarIdentity(trimmed)}
}

func rowSignature(pairs []matchPair, fields map[string]GovernedValue) (string, bool) {
	values := make([]string, 0, len(pairs)*2)
	for _, pair := range pairs {
		field := fields[pair.output]
		if EmptyValue(field.Value) {
			return "", false
		}
		values = append(values, field.Type, scalarIdentity(field.Value))
	}
	signature, _ := json.Marshal(values)
	return string(signature), true
}

func findSubjects(compiled compiledMapping, row GovernedRow, matched map[string]struct{}, allowSpatialMultiple bool) ([]*Subject, *Issue) {
	mapping := compiled.mapping
	for _, strategy := range compiled.strategies {
		candidates, complete := strategyCandidates(strategy, row)
		if !complete || len(candidates) == 0 {
			continue
		}
		hits := make([]*Subject, 0, len(candidates))
		for subject := range candidates {
			hits = append(hits, subject)
		}
		if len(hits) > 1 && !(allowSpatialMultiple && strategyHasSpatial(strategy)) {
			issue := mappingIssue("ambiguous_subject", fmt.Sprintf("策略「%s」命中 %d 条档案", strategy.key, len(hits)), mapping.ID, "", row.Row)
			return nil, &issue
		}
		for _, subject := range hits {
			matched[subject.ID] = struct{}{}
		}
		return hits, nil
	}
	issue := mappingIssue("subject_not_found", "未找到符合查找条件的主体档案", mapping.ID, "", row.Row)
	return nil, &issue
}

func strategyHasSpatial(strategy strategyIndex) bool {
	for _, pair := range strategy.pairs {
		if isSpatialMatchMode(pair.mode) {
			return true
		}
	}
	return false
}

// strategyCandidates 在一个策略内做所有条件的交集:
// 普通条件走标量/数组倒排,空间条件对源坐标做点面判断。
func strategyCandidates(strategy strategyIndex, row GovernedRow) (map[*Subject]struct{}, bool) {
	var candidates map[*Subject]struct{}
	for index, pair := range strategy.pairs {
		if isSpatialMatchMode(pair.mode) {
			sourceGeometry, ok := spatialSourceGeometryForPair(row, pair)
			if !ok {
				return nil, false
			}
			spatial := strategy.pairSpatial[index]
			if candidates == nil {
				candidates = make(map[*Subject]struct{})
				if spatial.Grid != nil {
					spatial.Grid.forEachCandidate(sourceGeometry.BBox, func(index int) bool {
						item := spatial.Subjects[index]
						if bboxIntersects(item.Geometry.BBox, sourceGeometry.BBox) &&
							spatialRelationMatch(pair.mode, sourceGeometry, item.Geometry) {
							candidates[item.Subject] = struct{}{}
						}
						return true
					})
				} else {
					for _, item := range spatial.Subjects {
						if spatialRelationMatch(pair.mode, sourceGeometry, item.Geometry) {
							candidates[item.Subject] = struct{}{}
						}
					}
				}
			} else {
				for subject := range candidates {
					subjectGeometry, exists := spatial.BySubject[subject]
					if !exists || !spatialRelationMatch(pair.mode, sourceGeometry, subjectGeometry) {
						delete(candidates, subject)
					}
				}
			}
		} else {
			keys := matchValueIdentities(row.Values[pair.output].Value)
			if len(keys) == 0 {
				return nil, false
			}
			current := make(map[*Subject]struct{})
			for _, key := range keys {
				for _, subject := range strategy.pairHits[index][key] {
					current[subject] = struct{}{}
				}
			}
			if candidates == nil {
				candidates = current
			} else {
				for subject := range candidates {
					if _, ok := current[subject]; !ok {
						delete(candidates, subject)
					}
				}
			}
		}
		if len(candidates) == 0 {
			return nil, false
		}
	}
	if candidates == nil {
		return nil, false
	}
	return candidates, true
}

// spatialSourceGeometryForPair 取源坐标:配了 Y 字段就拼成点,否则单字段自己解析 x,y / GeoJSON。
func spatialSourceGeometryForPair(row GovernedRow, pair matchPair) (*spatialGeometry, bool) {
	xValue := row.Values[pair.output].Value
	if EmptyValue(xValue) {
		return nil, false
	}
	if pair.sourceY != "" {
		yValue := row.Values[pair.sourceY].Value
		if EmptyValue(yValue) {
			return nil, false
		}
		geometry, err := parseSpatialPointPair(xValue, yValue)
		return geometry, err == nil
	}
	geometry, err := parseSpatialSourceGeometry(xValue)
	return geometry, err == nil
}

// 档案名只认映射到姓名/名称字段的值,没有就留空。

func subjectNameFromRow(mapping compiledMapping, row GovernedRow) string {
	keys := make([]string, 0, len(mapping.mapping.Mapping.FieldMap))
	for key := range mapping.mapping.Mapping.FieldMap {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	// 档案名只认映射到「姓名/名称」这类字段的值。映射里没有这类字段、或值为空,
	// 名称就留空;不再拿地址、手机号、行号兜底 —— 那样会造出看起来像名字的业务数据。
	for _, key := range keys {
		if !subjectNameKey(key) {
			continue
		}
		field := mapping.mapping.Mapping.FieldMap[key]
		value, _, _ := combineFieldValue(field.From, row, OutputSchema{}, "")
		if text := governedText(value.Value); text != "" {
			return text
		}
	}
	return ""
}

// subjectNameKey 识别常见的姓名字段键;中文键直接命中,英文/拼音键按后缀判断。
func subjectNameKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	switch lower {
	case "name", "xing_ming", "ming_cheng", "subject_name", "姓名", "名称":
		return true
	}
	return strings.HasSuffix(lower, "_name") || strings.HasSuffix(lower, "_ming_cheng")
}

// newSubjectCandidates 把未命中的一行转成新档案的字段值。
// 档案名从要写入的值里挑一个最像名字的(姓名 > 名称 > 地址 > 编号),取不到就用行号兜底 ——
// 名称是数据本身的属性,不该在映射里再配一遍。
func newSubjectCandidates(fileName string, source Source, pipeline Pipeline, mapping compiledMapping, row GovernedRow) ([]fieldCandidate, []Issue) {
	name := subjectNameFromRow(mapping, row)
	// 同一个主体的多行要落进同一份新档案:按查找条件的值做组键,而不是每行一份。
	subjectID := fmt.Sprintf("new:row:%d", row.Row)
	for _, strategy := range mapping.strategies {
		if signature, ok := rowSignature(strategy.pairs, row.Values); ok {
			subjectID = fmt.Sprintf("new:%s:%s", strategy.key, signature)
			break
		}
	}
	var changes []fieldCandidate
	var issues []Issue
	for _, key := range mapping.fieldKeys {
		fieldMap := mapping.mapping.Mapping.FieldMap[key]
		normalizePresence(&fieldMap)
		value, issueCode, issueMessage := combineFieldValue(fieldMap.From, row, pipeline.Output, mapping.fieldTypes[key])
		if issueCode != "" {
			issues = append(issues, mappingIssue(issueCode, issueMessage, mapping.mapping.ID, key, row.Row))
			continue
		}
		if fieldMap.Presence == presenceExisting {
			issues = append(issues, mappingIssue("field_missing", "新档案没有该字段，跳过写入", mapping.mapping.ID, key, row.Row))
			continue
		}
		changes = append(changes, fieldCandidate{
			Change: Change{
				SubjectID: subjectID, SubjectName: name, SubjectType: mapping.mapping.TargetSubjectType, FieldKey: key,
				Value: value.Value, ValueType: combinedValueType(fieldMap.From, value),
				Source: Origin{
					Kind: "import", SourceID: source.ID, SourceName: source.Name, PipelineID: pipeline.ID, MappingID: mapping.mapping.ID,
					FileName: fileName, Sheet: source.Config.ExcelSpec().Sheet, Row: row.Row, InputHeaders: value.InputHeaders, OutputField: fieldMap.From[0],
				},
			},
			valueType: value.Type,
			writeMode: fieldMap.WriteMode,
		})
	}
	return changes, issues
}

func rowCandidates(fileName string, source Source, pipeline Pipeline, compiled compiledMapping, row GovernedRow, subject *Subject) ([]fieldCandidate, []Issue) {
	mapping := compiled.mapping
	var changes []fieldCandidate
	var issues []Issue
	for _, key := range compiled.fieldKeys {
		fieldMap := mapping.Mapping.FieldMap[key]
		normalizePresence(&fieldMap)
		attr, exists := subject.Attrs[key]
		targetType := compiled.fieldTypes[key]
		if targetType == "" && exists {
			targetType = attr.Type
		}
		value, issueCode, issueMessage := combineFieldValue(fieldMap.From, row, pipeline.Output, targetType)
		if issueCode != "" {
			issues = append(issues, mappingIssue(issueCode, issueMessage, mapping.ID, key, row.Row))
			continue
		}
		if exists && attr.Type != value.Type {
			issues = append(issues, mappingIssue("type_mismatch", fmt.Sprintf("治理输出类型为 %s，档案属性类型为 %s", value.Type, attr.Type), mapping.ID, key, row.Row))
			continue
		}
		if fieldMap.WriteMode == "fill_empty" && !EmptyValue(attr.Value) {
			issues = append(issues, mappingIssue("target_filled", "档案字段已有值，跳过填充", mapping.ID, key, row.Row))
			continue
		}
		if fieldMap.Presence == presenceExisting && !exists {
			issues = append(issues, mappingIssue("field_missing", "档案没有该字段，跳过写入", mapping.ID, key, row.Row))
			continue
		}
		if fieldMap.Presence == presenceMissing && exists {
			issues = append(issues, mappingIssue("target_exists", "档案已有该字段，跳过创建", mapping.ID, key, row.Row))
			continue
		}
		changes = append(changes, fieldCandidate{
			Change: Change{
				SubjectID: subject.ID, SubjectName: subject.SubjectName, FieldKey: key,
				BeforePresent: len(attr.Value) > 0, Before: attr.Value, Value: value.Value,
				ValueType: combinedValueType(fieldMap.From, value),
				Source: Origin{
					Kind: "import", SourceID: source.ID, SourceName: source.Name, PipelineID: pipeline.ID, MappingID: mapping.ID,
					FileName: fileName, Sheet: source.Config.ExcelSpec().Sheet, Row: row.Row, InputHeaders: value.InputHeaders, OutputField: fieldMap.From[0],
				},
			},
			valueType: value.Type,
			writeMode: fieldMap.WriteMode,
		})
	}
	return changes, issues
}

// combinedValueType 只在多字段合并时带出结果类型,单字段仍沿用治理输出声明。
func combinedValueType(froms []string, value GovernedValue) string {
	if len(froms) <= 1 {
		return ""
	}
	return value.Type
}

// combineFieldValue 把一个写入规则的多来源字段合成一个值:
// 目标类型为数字(或未指定目标类型且所有来源都是数字)时按数值加和,否则按顺序拼接文本。
// 空来源值跳过;全部为空时报 empty_input。
func combineFieldValue(froms []string, row GovernedRow, output OutputSchema, targetType string) (GovernedValue, string, string) {
	if len(froms) == 0 {
		return GovernedValue{}, "empty_input", "来源字段为空，跳过写入"
	}
	if len(froms) == 1 {
		value, ok := row.Values[froms[0]]
		if !ok || EmptyValue(value.Value) {
			return GovernedValue{}, "empty_input", "来源字段为空，跳过写入"
		}
		return value, "", ""
	}
	headers := make([]string, 0)
	if targetType == "number" || (targetType == "" && sourcesAllNumbers(froms, row, output)) {
		sum := new(big.Rat)
		found := false
		for _, from := range froms {
			value, ok := row.Values[from]
			if !ok || EmptyValue(value.Value) {
				continue
			}
			decimal, ok := numericValue(bytes.TrimSpace(value.Value))
			if !ok {
				return GovernedValue{}, "invalid_input", fmt.Sprintf("字段「%s」不是有效数字，无法加和", from)
			}
			sum.Add(sum, decimal)
			found = true
			headers = append(headers, value.InputHeaders...)
		}
		if !found {
			return GovernedValue{}, "empty_input", "来源字段为空，跳过写入"
		}
		return GovernedValue{Type: "number", Value: json.RawMessage(rationalJSONNumber(sum)), InputHeaders: uniqueStrings(headers)}, "", ""
	}
	parts := make([]string, 0, len(froms))
	for _, from := range froms {
		value, ok := row.Values[from]
		if !ok || EmptyValue(value.Value) {
			continue
		}
		text := governedText(value.Value)
		if text == "" {
			continue
		}
		parts = append(parts, text)
		headers = append(headers, value.InputHeaders...)
	}
	if len(parts) == 0 {
		return GovernedValue{}, "empty_input", "来源字段为空，跳过写入"
	}
	encoded, _ := json.Marshal(strings.Join(parts, ""))
	return GovernedValue{Type: "text", Value: encoded, InputHeaders: uniqueStrings(headers)}, "", ""
}

func sourcesAllNumbers(froms []string, row GovernedRow, output OutputSchema) bool {
	declared := make(map[string]string, len(output.Fields))
	for _, field := range output.Fields {
		declared[field.Key] = field.Type
	}
	for _, from := range froms {
		valueType := declared[from]
		if valueType == "" {
			if value, ok := row.Values[from]; ok {
				valueType = value.Type
			}
		}
		if valueType != "number" {
			return false
		}
	}
	return true
}

// rationalJSONNumber 把有限小数 / 整数精确格式化成 JSON 数字。
func rationalJSONNumber(value *big.Rat) string {
	if value.IsInt() {
		return value.Num().String()
	}
	denom := new(big.Int).Set(value.Denom())
	two, five, one := big.NewInt(2), big.NewInt(5), big.NewInt(1)
	twos, fives := 0, 0
	for new(big.Int).Mod(denom, two).Sign() == 0 {
		denom.Div(denom, two)
		twos++
	}
	for new(big.Int).Mod(denom, five).Sign() == 0 {
		denom.Div(denom, five)
		fives++
	}
	if denom.Cmp(one) != 0 {
		f, _ := value.Float64()
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	text := value.FloatString(max(twos, fives))
	text = strings.TrimRight(text, "0")
	return strings.TrimRight(text, ".")
}

func resolveCandidates(candidates map[candidateKey][]fieldCandidate) ([]Change, []Issue) {
	changes := make([]Change, 0, len(candidates))
	var issues []Issue
	for _, group := range candidates {
		slices.SortFunc(group, compareCandidateOrigin)
		first := group[0]
		conflict := false
		for _, candidate := range group[1:] {
			if first.valueType != candidate.valueType || !EqualValue(first.Value, candidate.Value) {
				conflict = true
				break
			}
		}
		if conflict {
			for _, candidate := range group {
				issues = append(issues, mappingIssue("field_conflict", fmt.Sprintf("档案「%s」的字段存在不同候选值或类型", candidate.SubjectName), candidate.Source.MappingID, candidate.FieldKey, candidate.Source.Row))
			}
			continue
		}
		for _, duplicate := range group[1:] {
			issues = append(issues, mappingIssue("duplicate_value", "已合并同一字段的相同候选值", duplicate.Source.MappingID, duplicate.FieldKey, duplicate.Source.Row))
		}
		// overwrite 连相同值也写一次,其余方式保持「值没变就不写」的幂等。
		if first.writeMode != "overwrite" && EqualValue(first.Value, first.Before) {
			issues = append(issues, mappingIssue("same_value", "档案当前值相同，跳过写入", first.Source.MappingID, first.FieldKey, first.Source.Row))
			continue
		}
		changes = append(changes, first.Change)
	}
	slices.SortFunc(changes, func(a, b Change) int {
		if order := strings.Compare(a.SubjectID, b.SubjectID); order != 0 {
			return order
		}
		return strings.Compare(a.FieldKey, b.FieldKey)
	})
	return changes, issues
}

func compareCandidateOrigin(a, b fieldCandidate) int {
	if a.Source.Row != b.Source.Row {
		return a.Source.Row - b.Source.Row
	}
	return strings.Compare(a.Source.MappingID, b.Source.MappingID)
}

func compareImportIssue(a, b Issue) int {
	if a.Row != b.Row {
		return a.Row - b.Row
	}
	if order := strings.Compare(a.MappingID, b.MappingID); order != 0 {
		return order
	}
	if order := strings.Compare(a.FieldKey, b.FieldKey); order != 0 {
		return order
	}
	if order := strings.Compare(a.Code, b.Code); order != 0 {
		return order
	}
	return strings.Compare(a.Message, b.Message)
}

func mappingIssue(code, message, mappingID, fieldKey string, row int) Issue {
	return Issue{Code: code, Message: message, MappingID: mappingID, FieldKey: fieldKey, Row: row}
}

func sortedRuleKeys[T any](values map[string]T) []string {
	return slices.Sorted(maps.Keys(values))
}
