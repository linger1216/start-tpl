// Package quality 读取仓库内的质量用例与修复经验，并管理测试运行记录。
package quality

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// qualityCategoryOrder 与前端/运行器的六大类顺序保持一致。
var qualityCategoryOrder = []string{"functional", "permission", "security", "performance", "code-quality", "ux"}

// Case 是一条质量用例的仓库定义（来自 quality/cases/*.json）。
type Case struct {
	Id       string         `json:"id"`
	Title    string         `json:"title"`
	Checks   string         `json:"checks"`
	Standard string         `json:"standard"`
	Verify   map[string]any `json:"verify"`
}

// Category 是一类质量用例及其类别标准。
type Category struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Standard string `json:"standard"`
	Cases    []Case `json:"cases"`
}

// Knowledge 是一条修复经验（来自 quality/knowledge/*.md）。
type Knowledge struct {
	File    string `json:"file"`
	Case    string `json:"case"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// CaseSnapshot 是最近一次完成运行中单条用例的结果摘要。
type CaseSnapshot struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// CatalogOverview 是系统展示的质量用例总览。
type CatalogOverview struct {
	Categories   []Category
	Knowledge    []Knowledge
	Inventory    []InventoryItem
	LatestRun    *RunRow
	LatestByCase map[string]CaseSnapshot
	LatestByTest map[string]CaseSnapshot
}

// resolveQualityRoot 从当前目录向上查找仓库根（含 go.mod），也支持 QUALITY_ROOT 覆盖。
func resolveQualityRoot() (string, error) {
	if root := strings.TrimSpace(os.Getenv("QUALITY_ROOT")); root != "" {
		return root, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", gerror.New("找不到项目根目录（缺少 go.mod）")
		}
		dir = parent
	}
}

// loadQualityCatalogs 读取 quality/cases 下的全部用例文件并按固定类别顺序返回。
func loadQualityCatalogs() ([]Category, error) {
	root, err := resolveQualityRoot()
	if err != nil {
		return nil, err
	}
	casesDir := filepath.Join(root, "quality", "cases")
	entries, err := os.ReadDir(casesDir)
	if err != nil {
		return nil, gerror.Wrapf(err, "读取质量用例目录失败")
	}
	catalogs := make([]Category, 0, len(qualityCategoryOrder))
	seenIds := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		content, readErr := os.ReadFile(filepath.Join(casesDir, entry.Name()))
		if readErr != nil {
			return nil, gerror.Wrapf(readErr, "读取 %s 失败", entry.Name())
		}
		var category Category
		if err = json.Unmarshal(content, &category); err != nil {
			return nil, gerror.Wrapf(err, "解析 %s 失败", entry.Name())
		}
		if category.Category == "" || category.Name == "" || category.Standard == "" {
			return nil, gerror.Newf("质量用例文件 %s 缺少类别字段", entry.Name())
		}
		for _, item := range category.Cases {
			if item.Id == "" || item.Title == "" || item.Checks == "" || item.Standard == "" {
				return nil, gerror.Newf("质量用例文件 %s 存在缺少字段的用例", entry.Name())
			}
			if seenIds[item.Id] {
				return nil, gerror.Newf("质量用例 id 重复: %s", item.Id)
			}
			seenIds[item.Id] = true
		}
		catalogs = append(catalogs, category)
	}
	orderIndex := func(category string) int {
		for index, item := range qualityCategoryOrder {
			if item == category {
				return index
			}
		}
		return len(qualityCategoryOrder)
	}
	sort.SliceStable(catalogs, func(i, j int) bool {
		return orderIndex(catalogs[i].Category) < orderIndex(catalogs[j].Category)
	})
	return catalogs, nil
}

// filterQualityCatalogs 按类别/用例过滤，未知的类别或用例 id 返回 400。
func filterQualityCatalogs(catalogs []Category, categories, cases []string) ([]Category, error) {
	categorySet := makeSet(categories)
	caseSet := makeSet(cases)
	knownCategories := map[string]bool{}
	knownCases := map[string]bool{}
	for _, catalog := range catalogs {
		knownCategories[catalog.Category] = true
		for _, item := range catalog.Cases {
			knownCases[item.Id] = true
		}
	}
	for category := range categorySet {
		if !knownCategories[category] {
			return nil, gerror.NewCode(consts.CodeBadRequest, "未知质量类别: "+category)
		}
	}
	for id := range caseSet {
		if !knownCases[id] {
			return nil, gerror.NewCode(consts.CodeBadRequest, "未知质量用例: "+id)
		}
	}
	filtered := make([]Category, 0, len(catalogs))
	for _, catalog := range catalogs {
		if len(categorySet) > 0 && !categorySet[catalog.Category] {
			continue
		}
		items := make([]Case, 0, len(catalog.Cases))
		for _, item := range catalog.Cases {
			if len(caseSet) > 0 && !caseSet[item.Id] {
				continue
			}
			items = append(items, item)
		}
		if len(items) == 0 {
			continue
		}
		next := catalog
		next.Cases = items
		filtered = append(filtered, next)
	}
	return filtered, nil
}

// parseQualityKnowledge 解析修复经验 markdown 的 frontmatter（case/title）。
func parseQualityKnowledge(content, file string) (Knowledge, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(normalized, "---\n") {
		return Knowledge{}, gerror.Newf("修复经验 %s 缺少 frontmatter", file)
	}
	rest := strings.TrimPrefix(normalized, "---\n")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return Knowledge{}, gerror.Newf("修复经验 %s 的 frontmatter 未闭合", file)
	}
	meta := map[string]string{}
	for _, line := range strings.Split(rest[:end], "\n") {
		index := strings.Index(line, ":")
		if index < 0 {
			continue
		}
		key := strings.TrimSpace(line[:index])
		value := strings.TrimSpace(line[index+1:])
		if key != "" {
			meta[key] = value
		}
	}
	caseId := meta["case"]
	if caseId == "" {
		return Knowledge{}, gerror.Newf("修复经验 %s 缺少 case 字段", file)
	}
	title := meta["title"]
	if title == "" {
		title = strings.TrimSuffix(file, ".md")
	}
	return Knowledge{File: file, Case: caseId, Title: title, Content: normalized}, nil
}

// loadQualityKnowledge 读取全部修复经验并按文件名排序。
func loadQualityKnowledge() ([]Knowledge, error) {
	root, err := resolveQualityRoot()
	if err != nil {
		return nil, err
	}
	knowledgeDir := filepath.Join(root, "quality", "knowledge")
	entries, err := os.ReadDir(knowledgeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Knowledge{}, nil
		}
		return nil, gerror.Wrapf(err, "读取修复经验目录失败")
	}
	rows := make([]Knowledge, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".md") || name == "README.md" || strings.HasPrefix(name, "_") {
			continue
		}
		content, readErr := os.ReadFile(filepath.Join(knowledgeDir, name))
		if readErr != nil {
			return nil, gerror.Wrapf(readErr, "读取修复经验 %s 失败", name)
		}
		item, parseErr := parseQualityKnowledge(string(content), name)
		if parseErr != nil {
			return nil, parseErr
		}
		rows = append(rows, item)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].File < rows[j].File })
	return rows, nil
}

// buildQualityRunScope 把过滤条件转成可展示的运行范围字符串。
func buildQualityRunScope(categories, cases []string) string {
	parts := make([]string, 0, 2)
	if len(categories) > 0 {
		parts = append(parts, "categories:"+strings.Join(categories, ","))
	}
	if len(cases) > 0 {
		parts = append(parts, "cases:"+strings.Join(cases, ","))
	}
	if len(parts) == 0 {
		return "all"
	}
	return strings.Join(parts, ";")
}

func makeSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			set[trimmed] = true
		}
	}
	return set
}
