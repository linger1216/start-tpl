package datasystem

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

// linkMappingFingerprint 把启用的仅关联映射算成一个指纹。
// 原始数据没变但只关联映射改过时,也要重新跑一轮才能把关联补齐。
func linkMappingFingerprint(ctx context.Context, sourceID string) (string, error) {
	var pipelines []entity.DataPipeline
	if err := dao.DataPipeline.Ctx(ctx).Where("source_id", sourceID).Fields("id").Scan(&pipelines); err != nil {
		return "", err
	}
	parts := make([]string, 0)
	for _, pipeline := range pipelines {
		var mappings []entity.DataMapping
		if err := dao.DataMapping.Ctx(ctx).Where("pipeline_id", pipeline.Id).Where("status", 1).OrderAsc("id").Scan(&mappings); err != nil {
			return "", err
		}
		for _, row := range mappings {
			mapping, err := decodeMapping(row)
			if err != nil {
				return "", err
			}
			if mappingMode(mapping.Mapping) != mappingModeLink {
				continue
			}
			encoded, err := json.Marshal(mapping.Mapping)
			if err != nil {
				return "", err
			}
			parts = append(parts, mapping.ID+"|"+string(encoded))
		}
	}
	if len(parts) == 0 {
		return "", nil
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x1d")))
	return hex.EncodeToString(sum[:]), nil
}

// replaceSubjectRecordLinks 用本批算出的关联替换这些原始记录上的旧关联。
// 只动当前这批 raw record 与当前映射,增量同步不会碰窗口外已有关联。
func replaceSubjectRecordLinks(ctx context.Context, tx gdb.TX, actor Actor, mappingIDs, rawIDs []string, links []RecordLink) error {
	if len(rawIDs) == 0 || len(mappingIDs) == 0 {
		return nil
	}
	if _, err := dao.DataSubjectRecordLink.Ctx(ctx).TX(tx).
		WhereIn("mapping_id", mappingIDs).WhereIn("raw_record_id", rawIDs).Unscoped().Delete(); err != nil {
		return err
	}
	for _, link := range links {
		_, err := dao.DataSubjectRecordLink.Ctx(ctx).TX(tx).Data(do.DataSubjectRecordLink{
			Id: ids.New(), SubjectId: link.SubjectID, RawRecordId: link.RawRecordID,
			SourceId: link.SourceID, MappingId: link.MappingID,
			Status: 1, CreatedBy: actor.ID, UpdatedBy: actor.ID,
		}).Insert()
		if err != nil {
			return err
		}
	}
	return nil
}

// deleteSourceRecordLinks 清掉一个数据源的全部关联;整表替换原始记录时用。
func deleteSourceRecordLinks(ctx context.Context, tx gdb.TX, sourceID string) error {
	_, err := dao.DataSubjectRecordLink.Ctx(ctx).TX(tx).Where("source_id", sourceID).Unscoped().Delete()
	return err
}

// deleteRawRecordLinks 清掉若干原始记录上的关联;记录被删除或替换前调用。
func deleteRawRecordLinks(ctx context.Context, tx gdb.TX, rawIDs []string) error {
	if len(rawIDs) == 0 {
		return nil
	}
	_, err := dao.DataSubjectRecordLink.Ctx(ctx).TX(tx).WhereIn("raw_record_id", rawIDs).Unscoped().Delete()
	return err
}

// linkMappingIDs 只取仅关联型映射的 id,复制型映射不会产生关联。
func linkMappingIDs(mappings []Mapping) []string {
	result := make([]string, 0, len(mappings))
	for _, mapping := range mappings {
		if mappingMode(mapping.Mapping) == mappingModeLink {
			result = append(result, mapping.ID)
		}
	}
	return result
}

// rawIDsOf 取分块原始记录的主键,用于替换关联。
func rawIDsOf(rows []windowRow) []string {
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.ID != "" {
			result = append(result, row.ID)
		}
	}
	return result
}
