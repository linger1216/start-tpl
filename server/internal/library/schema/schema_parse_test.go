package schema_test

import (
	"strings"
	"testing"
)

// 校验迁移脚本表名解析能识别数据系统的核心表且统一为小写。
func TestMigrationTablesParsesOwnedTables(t *testing.T) {
	tables := migrationTables(t)
	for _, name := range []string{
		"data_source", "data_pipeline", "data_mapping", "data_raw",
		"data_subject", "data_subject_type", "data_subject_link",
	} {
		if !tables[name] {
			t.Errorf("迁移脚本表清单缺少 %s", name)
		}
	}
	for name := range tables {
		if name != strings.ToLower(name) {
			t.Errorf("表名应统一小写: %q", name)
		}
	}
}
