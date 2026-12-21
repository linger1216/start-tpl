package importparse

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"stacktpl/server/internal/library/xlsx"
)

// ColumnProfile 是一列的值画像（供合并决策与前端展示）。
type ColumnProfile struct {
	Type       string
	NonEmpty   int
	Total      int
	Unique     int
	ImageCount int
	Samples    []string
}

// MergeSourcePlan 描述某个来源子表的列如何映射到合并列。
type MergeSourcePlan struct {
	SheetIndex  int
	SheetName   string
	ColumnIndex int
	SourceLabel string
	Match       string
	Confidence  float64
	Profile     ColumnProfile
}

// MergeColumnPlan 描述合并结果中的一列及其来源、匹配依据和画像。
type MergeColumnPlan struct {
	Key        string
	Label      string
	Sources    []MergeSourcePlan
	FilledRows int
	TotalRows  int
	Type       string
	NonEmpty   int
	Unique     int
	ImageCount int
	Samples    []string
	Warnings   []string
}

// MergeIgnoredColumn 描述合并时被忽略的来源列。
type MergeIgnoredColumn struct {
	SheetIndex  int
	SheetName   string
	ColumnIndex int
	SourceLabel string
	Reason      string
}

// MergePlan 是合并后的列映射方案摘要。
type MergePlan struct {
	Columns       []MergeColumnPlan
	Ignored       []MergeIgnoredColumn
	SheetCount    int
	TemplateCount int
}

// MergeOverride 是用户对某张表某列的手动合并指定。
// Action: map(合并到 TargetLabel), separate(独立成列), ignore(忽略此列)。
type MergeOverride struct {
	SheetIndex  int
	ColumnIndex int
	Action      string
	TargetLabel string
}

var (
	profileNumberPattern = regexp.MustCompile(`^[+-]?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?%?$`)
	profileDatePattern   = regexp.MustCompile(`^\d{4}[-/年.]\d{1,2}(?:[-/月.]\d{1,2}日?)?`)
)

// BuildColumnProfiles 计算每列的值画像。
func BuildColumnProfiles(columns []xlsx.ImportColumn, rows []DatasetRow) []ColumnProfile {
	profiles := make([]ColumnProfile, len(columns))
	total := len(rows)
	for col := range columns {
		accumulator := newProfileAccumulator(total)
		for _, row := range rows {
			if col < len(row.Cells) {
				accumulator.add(row.Cells[col])
			} else {
				accumulator.add(DatasetCell{})
			}
		}
		profiles[col] = accumulator.result()
	}
	return profiles
}

type profileAccumulator struct {
	total      int
	nonEmpty   int
	unique     map[string]struct{}
	typeCounts map[string]int
	images     int
	samples    []string
}

func newProfileAccumulator(total int) *profileAccumulator {
	return &profileAccumulator{total: total, unique: map[string]struct{}{}, typeCounts: map[string]int{}}
}

func (a *profileAccumulator) add(cell DatasetCell) {
	if len(cell.Images) > 0 {
		a.images += len(cell.Images)
	}
	text := strings.TrimSpace(cell.Text)
	if text == "" {
		return
	}
	a.nonEmpty++
	a.typeCounts[classifyProfileValue(text)]++
	if _, exists := a.unique[text]; !exists {
		a.unique[text] = struct{}{}
		if len(a.samples) < 5 {
			a.samples = append(a.samples, truncateSample(text))
		}
	}
}

func (a *profileAccumulator) result() ColumnProfile {
	profile := ColumnProfile{
		Total: a.total, NonEmpty: a.nonEmpty, Unique: len(a.unique),
		ImageCount: a.images, Samples: append([]string{}, a.samples...),
	}
	if a.nonEmpty == 0 {
		if a.images > 0 {
			profile.Type = "image"
		} else {
			profile.Type = "empty"
		}
		return profile
	}
	dominant := "text"
	best := 0
	for valueType, count := range a.typeCounts {
		if count > best {
			best, dominant = count, valueType
		}
	}
	profile.Type = dominant
	return profile
}

func classifyProfileValue(text string) string {
	switch {
	case profileNumberPattern.MatchString(text):
		return "number"
	case profileDatePattern.MatchString(text):
		return "date"
	default:
		return "text"
	}
}

func truncateSample(text string) string {
	runes := []rune(text)
	if len(runes) <= 80 {
		return text
	}
	return string(runes[:80]) + "…"
}

// cleanupMergeHeader 清洗合并时的列头：全半角归一、去掉零宽字符、
// 去掉「（下拉选）」这类格式提示后缀、折叠空白；中文/全角标点相邻的空格直接去掉。
func cleanupMergeHeader(label string) string {
	text := norm.NFKC.String(label)
	text = strings.Map(func(r rune) rune {
		switch r {
		case '\u200b', '\u200c', '\u200d', '\ufeff':
			return -1
		}
		return r
	}, text)
	text = strings.TrimSpace(strings.Join(strings.Fields(text), " "))
	text = stripHeaderHint(text)
	runes := []rune(text)
	var builder strings.Builder
	for index, r := range runes {
		if unicode.IsSpace(r) {
			prevNonASCII := index > 0 && runes[index-1] > 127
			nextNonASCII := index+1 < len(runes) && runes[index+1] > 127
			if prevNonASCII || nextNonASCII {
				continue
			}
			builder.WriteRune(' ')
			continue
		}
		builder.WriteRune(r)
	}
	return strings.TrimSpace(builder.String())
}

// stripHeaderHint 去掉表头末尾的格式提示括号，如「访问规模（下拉选）」→「访问规模」；
// 纯数字括号是重复列名序号（如「编号 (2)」）必须保留。
func stripHeaderHint(label string) string {
	cleaned := label
	for strings.HasSuffix(cleaned, ")") {
		open := strings.LastIndex(cleaned, "(")
		if open < 0 {
			break
		}
		inner := strings.TrimSpace(cleaned[open+1 : len(cleaned)-1])
		if inner == "" || isDigitsOnly(inner) || !containsHeaderHint(inner) {
			break
		}
		cleaned = strings.TrimSpace(cleaned[:open])
	}
	return cleaned
}

func isDigitsOnly(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func containsHeaderHint(inner string) bool {
	for _, hint := range []string{"下拉", "选填", "必填", "可选", "请选择"} {
		if strings.Contains(inner, hint) {
			return true
		}
	}
	return false
}

// mergeHeaderKey 用于合并匹配：列头清洗后再去掉所有空白和括号字符，
// 避免仅因空格/换行/括号不同被拆成两列。
func mergeHeaderKey(label string) string {
	cleaned := cleanupMergeHeader(label)
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '(' || r == ')' {
			return -1
		}
		return r
	}, cleaned)
}

func uniqueMergeLabel(label string, used map[string]bool) string {
	display := label
	if display == "" {
		display = "列"
	}
	if !used[display] {
		used[display] = true
		return display
	}
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s(%d)", display, suffix)
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
}

func sheetTemplateKey(columns []xlsx.ImportColumn) string {
	keys := make([]string, 0, len(columns))
	for _, column := range columns {
		keys = append(keys, mergeHeaderKey(column.Label))
	}
	return strings.Join(keys, "\x00")
}

// mergeDatasetSheets 兼容旧调用：仅返回合并后的工作表。
func mergeDatasetSheets(sources []DatasetSheet) DatasetSheet {
	merged, _ := buildMergedDataset(sources, nil)
	return merged
}

// buildMergedDataset 按列头清洗匹配 + 手动覆盖生成合并列、行与合并方案。
func buildMergedDataset(sources []DatasetSheet, overrides []MergeOverride) (DatasetSheet, MergePlan) {
	merged := DatasetSheet{
		Columns: []xlsx.ImportColumn{{Key: "sheet_name", Label: "子表名称"}},
		Rows:    []DatasetRow{},
	}
	plan := MergePlan{Columns: []MergeColumnPlan{}, Ignored: []MergeIgnoredColumn{}, SheetCount: len(sources)}
	usedLabels := map[string]bool{"子表名称": true}
	columnIndexByKey := map[string]int{}
	labelIndexByKey := map[string]int{}
	columnSources := [][]MergeSourcePlan{nil}
	firstRawLabels := []string{"子表名称"}
	columnWarnings := []map[string]bool{nil}
	remaps := make([][]int, len(sources))
	profiles := make([][]ColumnProfile, len(sources))
	templateKeys := map[string]bool{}

	overrideBySource := map[[2]int]MergeOverride{}
	for _, override := range overrides {
		action := strings.TrimSpace(override.Action)
		if action == "" || action == "auto" {
			continue
		}
		key := [2]int{override.SheetIndex, override.ColumnIndex}
		overrideBySource[key] = override
	}

	for sourceIndex, source := range sources {
		templateKeys[sheetTemplateKey(source.Columns)] = true
		columnProfiles := source.Profiles
		if len(columnProfiles) != len(source.Columns) {
			columnProfiles = BuildColumnProfiles(source.Columns, source.Rows)
		}
		profiles[sourceIndex] = columnProfiles
		remap := make([]int, len(source.Columns))
		for columnIndex, column := range source.Columns {
			remap[columnIndex] = -1
			sourceProfile := ColumnProfile{}
			if columnIndex < len(columnProfiles) {
				sourceProfile = columnProfiles[columnIndex]
			}
			sourcePlan := MergeSourcePlan{
				SheetIndex: source.Index, SheetName: source.Name,
				ColumnIndex: columnIndex, SourceLabel: column.Label, Profile: sourceProfile,
			}
			override, hasOverride := overrideBySource[[2]int{source.Index, columnIndex}]
			if hasOverride && strings.TrimSpace(override.Action) == "ignore" {
				plan.Ignored = append(plan.Ignored, MergeIgnoredColumn{
					SheetIndex: source.Index, SheetName: source.Name,
					ColumnIndex: columnIndex, SourceLabel: column.Label, Reason: "manual",
				})
				continue
			}
			if hasOverride && strings.TrimSpace(override.Action) == "separate" {
				display := cleanupMergeHeader(column.Label)
				display = uniqueMergeLabel(display, usedLabels)
				merged.Columns = append(merged.Columns, xlsx.ImportColumn{
					Key: fmt.Sprintf("col_%d", len(merged.Columns)), Label: display,
				})
				targetIndex := len(merged.Columns) - 1
				labelIndexByKey[mergeHeaderKey(display)] = targetIndex
				firstRawLabels = append(firstRawLabels, column.Label)
				columnSources = append(columnSources, nil)
				columnWarnings = append(columnWarnings, map[string]bool{})
				sourcePlan.Match = "manual"
				sourcePlan.Confidence = 1
				columnSources[targetIndex] = append(columnSources[targetIndex], sourcePlan)
				remap[columnIndex] = targetIndex
				continue
			}
			if hasOverride && strings.TrimSpace(override.Action) == "map" && strings.TrimSpace(override.TargetLabel) != "" {
				targetLabel := cleanupMergeHeader(override.TargetLabel)
				targetKey := mergeHeaderKey(targetLabel)
				targetIndex, exists := labelIndexByKey[targetKey]
				if !exists {
					targetIndex, exists = columnIndexByKey[targetKey]
				}
				if !exists {
					if targetLabel == "" {
						targetLabel = override.TargetLabel
					}
					targetLabel = uniqueMergeLabel(targetLabel, usedLabels)
					merged.Columns = append(merged.Columns, xlsx.ImportColumn{
						Key: fmt.Sprintf("col_%d", len(merged.Columns)), Label: targetLabel,
					})
					targetIndex = len(merged.Columns) - 1
					labelIndexByKey[targetKey] = targetIndex
					firstRawLabels = append(firstRawLabels, override.TargetLabel)
					columnSources = append(columnSources, nil)
					columnWarnings = append(columnWarnings, map[string]bool{})
				}
				sourcePlan.Match = "manual"
				sourcePlan.Confidence = 1
				columnSources[targetIndex] = append(columnSources[targetIndex], sourcePlan)
				remap[columnIndex] = targetIndex
				continue
			}

			key := mergeHeaderKey(column.Label)
			if targetIndex, exists := columnIndexByKey[key]; exists {
				sourcePlan.Match = "header"
				sourcePlan.Confidence = 1
				if source.Columns[columnIndex].Label != "" && targetIndex < len(firstRawLabels) &&
					column.Label != firstRawLabels[targetIndex] {
					sourcePlan.Match = "header-normalized"
					sourcePlan.Confidence = 0.95
				}
				columnSources[targetIndex] = append(columnSources[targetIndex], sourcePlan)
				remap[columnIndex] = targetIndex
				continue
			}
			display := cleanupMergeHeader(column.Label)
			display = uniqueMergeLabel(display, usedLabels)
			merged.Columns = append(merged.Columns, xlsx.ImportColumn{
				Key: fmt.Sprintf("col_%d", len(merged.Columns)), Label: display,
			})
			targetIndex := len(merged.Columns) - 1
			columnIndexByKey[key] = targetIndex
			labelIndexByKey[mergeHeaderKey(display)] = targetIndex
			firstRawLabels = append(firstRawLabels, column.Label)
			columnSources = append(columnSources, nil)
			columnWarnings = append(columnWarnings, map[string]bool{})
			sourcePlan.Match = "header"
			sourcePlan.Confidence = 1
			columnSources[targetIndex] = append(columnSources[targetIndex], sourcePlan)
			remap[columnIndex] = targetIndex
		}
		remaps[sourceIndex] = remap
		// 同表多列映射到同一字段时给出提示（手动合并常见）。
		counts := map[int]int{}
		for _, target := range remap {
			if target >= 0 {
				counts[target]++
			}
		}
		for target, count := range counts {
			if count > 1 && target < len(columnWarnings) {
				if columnWarnings[target] == nil {
					columnWarnings[target] = map[string]bool{}
				}
				columnWarnings[target][fmt.Sprintf("源表「%s」有 %d 列映射到该字段，已有文本以 / 拼接", source.Name, count)] = true
			}
		}
	}
	plan.TemplateCount = len(templateKeys)

	for sourceIndex, source := range sources {
		remap := remaps[sourceIndex]
		for _, row := range source.Rows {
			cells := make([]DatasetCell, len(merged.Columns))
			cells[0] = DatasetCell{Text: source.Name}
			for sourceColumnIndex, cell := range row.Cells {
				if sourceColumnIndex >= len(remap) {
					continue
				}
				targetIndex := remap[sourceColumnIndex]
				if targetIndex < 0 {
					continue
				}
				if cell.Text != "" {
					if cells[targetIndex].Text == "" {
						cells[targetIndex].Text = cell.Text
					} else {
						cells[targetIndex].Text += " / " + cell.Text
					}
				}
				if len(cell.Images) > 0 {
					cells[targetIndex].Images = append(cells[targetIndex].Images, cell.Images...)
				}
			}
			flat := DatasetRow{ExcelRow: row.ExcelRow, Cells: cells}
			if len(row.Flags) > 0 {
				flat.Flags = append([]string{}, row.Flags...)
			}
			merged.Rows = append(merged.Rows, flat)
		}
	}

	merged, plan = finalizeMergedColumns(merged, plan, columnSources, columnWarnings)
	return merged, plan
}

// finalizeMergedColumns 删除所有行都没有文本/图片值的列（首列子表名称始终保留），
// 重排列键，并生成每列的画像和来源说明；被忽略的空列会记录到 mergePlan.Ignored。
func finalizeMergedColumns(
	merged DatasetSheet, plan MergePlan, columnSources [][]MergeSourcePlan, columnWarnings []map[string]bool,
) (DatasetSheet, MergePlan) {
	if len(merged.Columns) == 0 {
		return merged, plan
	}
	keep := make([]bool, len(merged.Columns))
	keep[0] = true
	for col := 1; col < len(merged.Columns); col++ {
		for _, row := range merged.Rows {
			if col >= len(row.Cells) {
				continue
			}
			if strings.TrimSpace(row.Cells[col].Text) != "" || len(row.Cells[col].Images) > 0 {
				keep[col] = true
				break
			}
		}
	}
	newColumns := make([]xlsx.ImportColumn, 0, len(merged.Columns))
	newColumns = append(newColumns, merged.Columns[0])
	newSources := make([][]MergeSourcePlan, 0, len(merged.Columns))
	newSources = append(newSources, columnSourcesFor(columnSources, 0))
	newWarnings := make([]map[string]bool, 0, len(merged.Columns))
	newWarnings = append(newWarnings, warningAt(columnWarnings, 0))
	indexMap := make([]int, len(merged.Columns))
	indexMap[0] = 0
	for col := 1; col < len(merged.Columns); col++ {
		if !keep[col] {
			for _, source := range columnSourcesFor(columnSources, col) {
				plan.Ignored = append(plan.Ignored, MergeIgnoredColumn{
					SheetIndex: source.SheetIndex, SheetName: source.SheetName,
					ColumnIndex: source.ColumnIndex, SourceLabel: source.SourceLabel, Reason: "empty",
				})
			}
			indexMap[col] = -1
			continue
		}
		column := merged.Columns[col]
		column.Key = fmt.Sprintf("col_%d", len(newColumns))
		indexMap[col] = len(newColumns)
		newColumns = append(newColumns, column)
		newSources = append(newSources, columnSourcesFor(columnSources, col))
		newWarnings = append(newWarnings, warningAt(columnWarnings, col))
	}
	if len(newColumns) != len(merged.Columns) {
		for rowIndex := range merged.Rows {
			oldCells := merged.Rows[rowIndex].Cells
			newCells := make([]DatasetCell, len(newColumns))
			for col, target := range indexMap {
				if target < 0 || col >= len(oldCells) {
					continue
				}
				newCells[target] = oldCells[col]
			}
			merged.Rows[rowIndex].Cells = newCells
		}
		merged.Columns = newColumns
	}
	merged.Profiles = BuildColumnProfiles(merged.Columns, merged.Rows)
	plan.Columns = make([]MergeColumnPlan, 0, len(merged.Columns))
	for col, column := range merged.Columns {
		profile := ColumnProfile{}
		if col < len(merged.Profiles) {
			profile = merged.Profiles[col]
		}
		item := MergeColumnPlan{
			Key: column.Key, Label: column.Label,
			FilledRows: profile.NonEmpty, TotalRows: profile.Total,
			Type: profile.Type, NonEmpty: profile.NonEmpty, Unique: profile.Unique,
			ImageCount: profile.ImageCount, Samples: append([]string{}, profile.Samples...),
			Sources: append([]MergeSourcePlan{}, newSources[col]...),
		}
		for warning := range newWarnings[col] {
			item.Warnings = append(item.Warnings, warning)
		}
		if item.Type == "" {
			item.Type = "empty"
		}
		plan.Columns = append(plan.Columns, item)
	}
	return merged, plan
}

func warningAt(all []map[string]bool, index int) map[string]bool {
	if index < 0 || index >= len(all) || all[index] == nil {
		return map[string]bool{}
	}
	return all[index]
}

func columnSourcesFor(all [][]MergeSourcePlan, index int) []MergeSourcePlan {
	if index < 0 || index >= len(all) {
		return nil
	}
	return all[index]
}
