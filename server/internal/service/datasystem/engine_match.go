package datasystem

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type matchPair struct {
	attribute string
	output    string
}

type strategyIndex struct {
	key   string
	pairs []matchPair
	hits  map[string][]*Subject
}

type compiledMapping struct {
	mapping    Mapping
	strategies []strategyIndex
	fieldKeys  []string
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
	byType := make(map[string][]*Subject)
	for i := range subjects {
		subject := &subjects[i]
		if subject.Status == 1 {
			byType[subject.SubjectType] = append(byType[subject.SubjectType], subject)
		}
	}
	compiled := make([]compiledMapping, len(mappings))
	for index, mapping := range mappings {
		compiled[index] = compileMapping(mapping, byType[mapping.TargetSubjectType])
	}
	candidates := make(map[candidateKey][]fieldCandidate)
	matched := make(map[string]struct{})
	issues := make([]Issue, 0)
	for _, row := range rows {
		for _, mapping := range compiled {
			subject, issue := findSubject(mapping, row, matched)
			if issue != nil {
				issues = append(issues, *issue)
				continue
			}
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
	return changes, issues, sortedRuleKeys(matched)
}

func compileMapping(mapping Mapping, subjects []*Subject) compiledMapping {
	result := compiledMapping{
		mapping:    mapping,
		strategies: make([]strategyIndex, 0, len(mapping.Mapping.MatchStrategies)),
		fieldKeys:  sortedRuleKeys(mapping.Mapping.FieldMap),
	}
	for _, strategy := range mapping.Mapping.MatchStrategies {
		index := strategyIndex{
			key:   strategy.Key,
			pairs: make([]matchPair, 0, len(strategy.Match)),
			hits:  make(map[string][]*Subject),
		}
		for _, attribute := range sortedRuleKeys(strategy.Match) {
			index.pairs = append(index.pairs, matchPair{attribute: attribute, output: strategy.Match[attribute]})
		}
		for _, subject := range subjects {
			signature, complete := subjectSignature(index.pairs, subject.Attrs)
			if complete {
				index.hits[signature] = append(index.hits[signature], subject)
			}
		}
		result.strategies = append(result.strategies, index)
	}
	return result
}

func subjectSignature(pairs []matchPair, attrs map[string]Attribute) (string, bool) {
	values := make([]string, 0, len(pairs)*2)
	for _, pair := range pairs {
		attr := attrs[pair.attribute]
		if !attr.Lookup || EmptyValue(attr.Value) {
			return "", false
		}
		values = append(values, attr.Type, scalarIdentity(attr.Value))
	}
	signature, _ := json.Marshal(values)
	return string(signature), true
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

func findSubject(compiled compiledMapping, row GovernedRow, matched map[string]struct{}) (*Subject, *Issue) {
	mapping := compiled.mapping
	for index, strategy := range compiled.strategies {
		signature, complete := rowSignature(strategy.pairs, row.Values)
		if !complete {
			continue
		}
		hits := strategy.hits[signature]
		if len(hits) == 0 {
			continue
		}
		for _, subject := range hits {
			matched[subject.ID] = struct{}{}
		}
		if len(hits) > 1 {
			issue := mappingIssue("ambiguous_subject", fmt.Sprintf("策略「%s」命中 %d 条档案", strategy.key, len(hits)), mapping.ID, "", row.Row)
			return nil, &issue
		}
		subject := hits[0]
		if index > 0 && mapping.Mapping.MatchStrategies[0].Primary && conflictsWithPrimary(compiled.strategies[0].pairs, subject, row) {
			issue := mappingIssue("primary_conflict", fmt.Sprintf("策略「%s」匹配的档案与主标识不一致", strategy.key), mapping.ID, "", row.Row)
			return nil, &issue
		}
		return subject, nil
	}
	issue := mappingIssue("subject_not_found", "未找到符合查找条件的主体档案", mapping.ID, "", row.Row)
	return nil, &issue
}

func conflictsWithPrimary(pairs []matchPair, subject *Subject, row GovernedRow) bool {
	for _, pair := range pairs {
		field := row.Values[pair.output]
		attr := subject.Attrs[pair.attribute]
		if !EmptyValue(field.Value) && !EmptyValue(attr.Value) && (field.Type != attr.Type || !EqualValue(field.Value, attr.Value)) {
			return true
		}
	}
	return false
}

func rowCandidates(fileName string, source Source, pipeline Pipeline, compiled compiledMapping, row GovernedRow, subject *Subject) ([]fieldCandidate, []Issue) {
	mapping := compiled.mapping
	var changes []fieldCandidate
	var issues []Issue
	for _, key := range compiled.fieldKeys {
		fieldMap := mapping.Mapping.FieldMap[key]
		value := row.Values[fieldMap.From]
		if EmptyValue(value.Value) {
			issues = append(issues, mappingIssue("empty_input", "来源字段为空，跳过写入", mapping.ID, key, row.Row))
			continue
		}
		attr, exists := subject.Attrs[key]
		if exists && attr.Lookup {
			issues = append(issues, mappingIssue("lookup_field", "查找字段由人工维护，跳过写入", mapping.ID, key, row.Row))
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
		if fieldMap.WriteMode == "create_missing" && exists {
			issues = append(issues, mappingIssue("target_exists", "档案已有该字段，跳过创建", mapping.ID, key, row.Row))
			continue
		}
		changes = append(changes, fieldCandidate{
			Change: Change{
				SubjectID: subject.ID, SubjectName: subject.SubjectName, FieldKey: key,
				BeforePresent: len(attr.Value) > 0, Before: attr.Value, Value: value.Value,
				Source: Origin{
					Kind: "import", SourceID: source.ID, SourceName: source.Name, PipelineID: pipeline.ID, MappingID: mapping.ID,
					FileName: fileName, Sheet: source.Config.ExcelSpec().Sheet, Row: row.Row, InputHeaders: value.InputHeaders, OutputField: fieldMap.From,
				},
			},
			valueType: value.Type,
			writeMode: fieldMap.WriteMode,
		})
	}
	return changes, issues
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
