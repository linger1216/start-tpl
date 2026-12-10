package datasystem

import (
	"bytes"
	"context"
	"encoding/json"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// 图上放不下的量:关联主体与每个主体的连线都截断,再多也只是噪音。
const (
	relatedSubjectLimit = 60
	relatedLinkLimit    = 5
)

// SubjectOrigin 是一组「把字段写进这份档案」的来源:数据源 → 治理 → 映射 → 档案。
// 同一组配置换文件导入就是另一条来源,所以文件与工作表也是来源身份的一部分。
// SubjectLink 说明两份档案为什么连在一起:同一个字段(业务键或中文名相同)取了同一个值。
// RelatedSubject 是与当前档案有共同字段值的另一份档案。
// SubjectRelations 是一份档案的全部关联:谁构建了它(Origins)、它和谁相关(Related)。

func SubjectRelationsOf(ctx context.Context, actor Actor, id string) (SubjectRelations, error) {
	row, err := dataRecord[entity.DataSubject](dao.DataSubject.Ctx(ctx).Where("id", id), "主体档案")
	if err != nil {
		return SubjectRelations{}, err
	}
	subject, err := decodeSubject(row)
	if err != nil {
		return SubjectRelations{}, err
	}
	history := subjectHistory{}
	if err = json.Unmarshal([]byte(row.HistoryJson), &history); err != nil {
		return SubjectRelations{}, gerror.NewCode(consts.CodeBadRequest, "主体档案历史记录格式无效")
	}

	var others []Subject
	var rows []entity.DataSubject
	if err = dao.DataSubject.Ctx(ctx).FieldsEx("history_json").WhereNot("id", id).
		OrderAsc("subject_type").OrderAsc("subject_name").OrderAsc("id").Scan(&rows); err != nil {
		return SubjectRelations{}, err
	}
	if others, err = dataResources(rows, decodeSubject); err != nil {
		return SubjectRelations{}, err
	}

	origins := originGroups(subject, history)
	// 名称按当前可见性补:看不见或已删除的配置只留 id,前端就不给链接。
	fillOriginNames(ctx, actor, origins)
	return SubjectRelations{Origins: origins, Related: relatedSubjects(subject, others)}, nil
}

type originKey struct{ source, pipeline, mapping, file, sheet string }

type originDraft struct {
	origin SubjectOrigin
	fields map[string]bool
	rows   map[int]bool
}

// originGroups 把字段历史里的导入来源按「数据源 + 治理 + 映射 + 文件 + 工作表」归并。
func originGroups(subject Subject, history subjectHistory) []SubjectOrigin {
	drafts := map[originKey]*originDraft{}
	order := []originKey{}
	for fieldKey, events := range history {
		for _, event := range events {
			if event.Source.Kind != "import" {
				continue
			}
			key := originKey{event.Source.SourceID, event.Source.PipelineID, event.Source.MappingID, event.Source.FileName, event.Source.Sheet}
			draft, ok := drafts[key]
			if !ok {
				draft = &originDraft{
					origin: SubjectOrigin{
						SourceID: key.source, PipelineID: key.pipeline, MappingID: key.mapping,
						FileName: key.file, Sheet: key.sheet, SourceName: event.Source.SourceName,
					},
					fields: map[string]bool{}, rows: map[int]bool{},
				}
				drafts[key] = draft
				order = append(order, key)
			}
			draft.fields[subjectFieldLabel(subject, fieldKey)] = true
			if event.Source.Row > 0 {
				draft.rows[event.Source.Row] = true
			}
			// history 按字段映射,遍历顺序随机,所以这里要比时间,不能取「最后遍历到的」。
			if event.UpdatedAt > draft.origin.LastUpdatedAt {
				draft.origin.LastUpdatedAt = event.UpdatedAt
			}
		}
	}

	origins := make([]SubjectOrigin, 0, len(order))
	for _, key := range order {
		draft := drafts[key]
		for field := range draft.fields {
			draft.origin.Fields = append(draft.origin.Fields, field)
		}
		sort.Strings(draft.origin.Fields)
		draft.origin.Rows = len(draft.rows)
		origins = append(origins, draft.origin)
	}
	sort.SliceStable(origins, func(i, j int) bool {
		left := strings.Join([]string{origins[i].SourceName, origins[i].PipelineName, origins[i].FileName}, "\u0000")
		right := strings.Join([]string{origins[j].SourceName, origins[j].PipelineName, origins[j].FileName}, "\u0000")
		return left < right
	})
	return origins
}

func subjectFieldLabel(subject Subject, fieldKey string) string {
	if fieldKey == subjectNameHistoryKey {
		return "主体名称"
	}
	if label := subject.Attrs[fieldKey].Label; label != "" {
		return label
	}
	return fieldKey
}

func fillOriginNames(ctx context.Context, actor Actor, origins []SubjectOrigin) {
	sources, pipelines, mappings := map[string]string{}, map[string]string{}, map[string]string{}
	load := func(cache map[string]string, id string, get func() (string, error)) string {
		if id == "" {
			return ""
		}
		if name, ok := cache[id]; ok {
			return name
		}
		name, err := get()
		if err != nil {
			name = ""
		}
		cache[id] = name
		return name
	}
	for index := range origins {
		origin := &origins[index]
		origin.SourceName = load(sources, origin.SourceID, func() (string, error) {
			item, err := GetSource(ctx, actor, origin.SourceID)
			return item.Name, err
		})
		origin.PipelineName = load(pipelines, origin.PipelineID, func() (string, error) {
			item, err := GetPipeline(ctx, actor, origin.PipelineID)
			return item.Name, err
		})
		origin.MappingName = load(mappings, origin.MappingID, func() (string, error) {
			item, err := GetMapping(ctx, actor, origin.MappingID)
			return item.Name, err
		})
	}
}

type fieldRef struct{ key, label, text string }

// relatedSubjects 找出与当前档案共享字段值的其他档案。
//
// 认定规则(用户选定):两份档案的字段业务键相同、或中文名相同,并且值相同且非空,就算关联。
// 零配置:导入数据里带上对应字段,关系就自动出现;边上的「字段 = 值」说明为什么连在一起。
func relatedSubjects(subject Subject, others []Subject) []RelatedSubject {
	index := map[string][]fieldRef{}
	for key, attr := range subject.Attrs {
		if !relatableField(key, attr.Label) {
			continue
		}
		if text := attributeText(attr.Value); text != "" {
			id := scalarIdentity(attr.Value)
			index[id] = append(index[id], fieldRef{key, attr.Label, text})
		}
	}
	if len(index) == 0 {
		return []RelatedSubject{}
	}

	related := make([]RelatedSubject, 0)
	for _, other := range others {
		seen := map[string]bool{}
		links := make([]SubjectLink, 0)
		for key, attr := range other.Attrs {
			if !relatableField(key, attr.Label) {
				continue
			}
			text := attributeText(attr.Value)
			if text == "" {
				continue
			}
			ref, ok := matchField(index[scalarIdentity(attr.Value)], key, attr.Label)
			if !ok || seen[ref.key+"\u0000"+key] {
				continue
			}
			seen[ref.key+"\u0000"+key] = true
			links = append(links, SubjectLink{
				FieldKey: ref.key, FieldLabel: ref.label, TargetFieldKey: key, TargetFieldLabel: attr.Label, Value: ref.text,
			})
		}
		if len(links) == 0 {
			continue
		}
		if len(links) > relatedLinkLimit {
			links = links[:relatedLinkLimit]
		}
		related = append(related, RelatedSubject{
			ID: other.ID, SubjectName: other.SubjectName, SubjectType: other.SubjectType, Links: links,
			Fields: subjectFields(other),
		})
		if len(related) == relatedSubjectLimit {
			break
		}
	}
	return related
}

// relationFieldWords 是能说明「这是同一个人/房/企业」的字段名。
// 职业、所属街镇、面积这类低基数字段会让几乎每份档案都连在一起,不算关联。
var relationFieldWords = []string{"编号", "编码", "地址", "手机", "电话", "身份证", "证件", "代码", "名称", "姓名", "房号"}

func relatableField(key, label string) bool {
	if label == "" {
		label = key
	}
	// 「小区名称」这类分组字段人人相同,只说明住在同一小区,不算档案之间的关联。
	if strings.Contains(label, "小区") {
		return false
	}
	for _, word := range relationFieldWords {
		if strings.Contains(label, word) {
			return true
		}
	}
	return false
}

// subjectFields 取出对方档案里有值的字段,按中文名排序 —— 图上要看的是数据本身。
func subjectFields(subject Subject) []RelatedField {
	fields := make([]RelatedField, 0, len(subject.Attrs))
	for key, attr := range subject.Attrs {
		text := attributeText(attr.Value)
		if text == "" {
			continue
		}
		label := attr.Label
		if label == "" {
			label = key
		}
		fields = append(fields, RelatedField{Key: key, Label: label, Type: attr.Type, Value: text})
	}
	sort.Slice(fields, func(a, b int) bool {
		if fields[a].Label != fields[b].Label {
			return fields[a].Label < fields[b].Label
		}
		return fields[a].Key < fields[b].Key
	})
	return fields
}

// matchField 先认业务键相同,再退到中文名相同 —— 同名优先,免得「房屋编码」和「房号」互相误认。
func matchField(refs []fieldRef, key, label string) (fieldRef, bool) {
	// 只认同名业务键:按中文名猜(如「小区名称」对「安装小区」)会把同一小区的
	// 所有人、所有设备连成一片,看着像关联其实没关系。
	for _, ref := range refs {
		if ref.key == key {
			return ref, true
		}
	}
	return fieldRef{}, false
}

// attributeText 是给人看的值:文本去掉首尾空白,其余类型按 JSON 原样输出。
func attributeText(value json.RawMessage) string {
	raw := bytes.TrimSpace(value)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}
	if raw[0] == '"' {
		var text string
		if json.Unmarshal(raw, &text) == nil {
			return strings.TrimSpace(text)
		}
	}
	return string(raw)
}
