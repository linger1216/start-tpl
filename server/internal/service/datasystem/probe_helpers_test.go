package datasystem

import (
	"context"
	"strings"
	"testing"
)

// 校验数据库探测在配置校验阶段拒绝缺失字段和非法表名，不发起连接。
func TestProbeDatabaseSourceRejectsInvalidConfig(t *testing.T) {
	if _, err := ProbeDatabaseSource(context.Background(), &DatabaseSource{}); err == nil {
		t.Fatal("空配置应被拒绝")
	}
	badTable := &DatabaseSource{Type: "mysql", Host: "127.0.0.1", Port: 3306, Name: "db", User: "u", Table: "bad-table"}
	if _, err := ProbeDatabaseSource(context.Background(), badTable); err == nil || !strings.Contains(err.Error(), "表名") {
		t.Fatalf("非法表名应在校验阶段被拒绝，得到 %v", err)
	}
	badPort := &DatabaseSource{Type: "mysql", Host: "127.0.0.1", Port: 70000, Name: "db", User: "u", Table: "t"}
	if _, err := ProbeDatabaseSource(context.Background(), badPort); err == nil || !strings.Contains(err.Error(), "端口") {
		t.Fatalf("非法端口应在校验阶段被拒绝，得到 %v", err)
	}
}

// 校验健康检查对不参与探测的数据源直接判健康，对缺少接口配置的源判不健康。
func TestCheckSourceHealthSkipsNonProbeSources(t *testing.T) {
	for _, source := range []Source{
		{SourceType: SourceTypeExcel},
		{SourceType: "unknown"},
	} {
		if status, message := checkSourceHealth(context.Background(), source); status != SourceHealthHealthy || message != "" {
			t.Fatalf("非探测源应直接健康: status=%q message=%q", status, message)
		}
	}
	if status, message := checkSourceHealth(context.Background(), Source{SourceType: SourceTypeHTTP}); status != SourceHealthUnhealthy || message == "" {
		t.Fatalf("缺少 HTTP 配置应判不健康: status=%q message=%q", status, message)
	}
	if status, message := checkSourceHealth(context.Background(), Source{SourceType: SourceTypeDatabase}); status != SourceHealthUnhealthy || message == "" {
		t.Fatalf("缺少数据库配置应判不健康: status=%q message=%q", status, message)
	}
}
