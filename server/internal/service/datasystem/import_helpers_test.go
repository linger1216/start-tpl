package datasystem

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

// 校验原始数据编码只落地数据源配置列并去除值首尾空白。
func TestEncodeCellsRetainsConfiguredFields(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}}}
	encoded, err := encodeCells(config, map[string]string{"a": " x ", "b": "", "extra": "忽略"})
	if err != nil {
		t.Fatalf("编码失败: %v", err)
	}
	if string(encoded) != `{"a":"x","b":""}` {
		t.Fatalf("编码结果不对: %s", encoded)
	}
}

// 校验元数据更新时间按 UTC RFC3339Nano 生成指纹标识，缺失时间返回空串。
func TestMetadataStampFormatsUTC(t *testing.T) {
	if metadataStamp(Metadata{}) != "" {
		t.Fatal("没有更新时间应返回空串")
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.UTC)
	stamp := metadataStamp(Metadata{UpdatedAt: gtime.New(at)})
	if stamp != "2026-01-02T03:04:05.123456789Z" {
		t.Fatalf("指纹时间戳格式错误: %q", stamp)
	}
	local := time.Date(2026, 1, 2, 11, 4, 5, 123456789, time.FixedZone("UTC+8", 8*3600))
	if got := metadataStamp(Metadata{UpdatedAt: gtime.New(local)}); got != stamp {
		t.Fatalf("同一时刻不同时区应得到相同标识: %q vs %q", got, stamp)
	}
}

// 校验导入配置指纹对源、治理步骤与映射更新时间变化敏感且同配置稳定。
func TestImportConfigFingerprintChangesWithConfig(t *testing.T) {
	at := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	config := importConfig{
		source: Source{
			Metadata: Metadata{UpdatedAt: at},
			ID:       "s1", Name: "源一", SourceType: SourceTypeExcel,
			Config: SourceConfig{Fields: []SourceField{{Key: "a", Label: "甲"}}},
		},
		pipeline: Pipeline{
			Metadata: Metadata{UpdatedAt: at},
			ID:       "p1", Name: "治理一",
			Steps:  []Step{{OperatorID: "trim", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "a"}}},
			Output: OutputSchema{Fields: []OutputField{{Key: "a", Type: "text"}}},
		},
		mappings: []Mapping{{
			Metadata: Metadata{UpdatedAt: at},
			ID:       "m1", Name: "映射一", PipelineID: "p1", TargetSubjectType: "house",
			Mapping: MappingConfig{
				MatchStrategies: []MatchStrategy{{Key: "编号", Match: map[string]string{"code": "a"}}},
				FieldMap:        map[string]FieldMap{"name": {From: []string{"a"}}},
			},
		}},
	}
	base := config.fingerprint()
	if base == "" || len(base) != 64 {
		t.Fatalf("指纹应为 64 位十六进制: %q", base)
	}
	same := config
	if same.fingerprint() != base {
		t.Fatal("相同配置指纹应稳定")
	}

	changedSource := config
	changedSource.source = config.source
	changedSource.source.Name = "源二"
	if changedSource.fingerprint() == base {
		t.Fatal("源名称变化应改变指纹")
	}

	changedSteps := config
	changedSteps.pipeline = config.pipeline
	changedSteps.pipeline.Steps = []Step{{OperatorID: "clean_text", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "a"}}}
	if changedSteps.fingerprint() == base {
		t.Fatal("治理步骤变化应改变指纹")
	}

	later := gtime.New(at.Time.Add(time.Second))
	changedMapping := config
	changedMapping.mappings = []Mapping{config.mappings[0]}
	changedMapping.mappings[0].Metadata.UpdatedAt = later
	if changedMapping.fingerprint() == base {
		t.Fatal("映射更新时间变化应改变指纹")
	}
}

// 校验数据源配置解码空文本不报错、合法 JSON 生效、损坏 JSON 返回错误。
func TestDecodeSourceConfigHandlesEmptyAndInvalid(t *testing.T) {
	var config SourceConfig
	if err := decodeSourceConfig("  ", &config); err != nil || len(config.Fields) != 0 {
		t.Fatalf("空配置不应报错: %+v %v", config, err)
	}
	if err := decodeSourceConfig(`{"fields":[{"key":"a","label":"甲"}]}`, &config); err != nil || len(config.Fields) != 1 || config.Fields[0].Key != "a" {
		t.Fatalf("合法 JSON 应解码生效: %+v %v", config, err)
	}
	if err := decodeSourceConfig(`{bad`, &config); err == nil {
		t.Fatal("损坏 JSON 应报错")
	}
}
