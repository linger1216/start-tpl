package datasystem

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

const (
	sourceHealthTimeout  = 10 * time.Second
	sourceHealthErrorCap = 500
)

// ProcessSourceHealth 是调度器入口:检查启用的接口与数据库数据源是否可用,并写回健康状态。
// 单个源探测失败记为不健康,不影响其它源;只有数据库读写失败才返回错误。
func ProcessSourceHealth(ctx context.Context) error {
	var rows []entity.DataSource
	if err := dao.DataSource.Ctx(ctx).
		WhereIn("source_type", []string{SourceTypeHTTP, SourceTypeDatabase}).
		Where("status", 1).
		Fields("id, source_type, config_json").
		OrderAsc("id").Scan(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		var config SourceConfig
		if err := json.Unmarshal([]byte(row.ConfigJson), &config); err != nil {
			if err := saveSourceHealth(ctx, row.Id, SourceHealthUnhealthy, "读取数据源配置失败: "+err.Error()); err != nil {
				return err
			}
			continue
		}
		source := Source{ID: row.Id, SourceType: row.SourceType, Config: config}
		status, message := checkSourceHealth(ctx, source)
		if err := saveSourceHealth(ctx, row.Id, status, message); err != nil {
			return err
		}
	}
	return nil
}

func saveSourceHealth(ctx context.Context, sourceID, status, message string) error {
	_, err := dao.DataSource.Ctx(ctx).Where("id", sourceID).Data(do.DataSource{
		HealthStatus: status, HealthError: truncateRunes(message, sourceHealthErrorCap), HealthCheckedAt: gtime.Now(),
	}).Update()
	return err
}

// checkSourceHealth 检查单个数据源并返回状态与失败原因。
func checkSourceHealth(parent context.Context, source Source) (string, string) {
	ctx, cancel := context.WithTimeout(parent, sourceHealthTimeout)
	defer cancel()
	switch source.SourceType {
	case SourceTypeHTTP:
		return checkHTTPSourceHealth(ctx, source.Config.HTTP)
	case SourceTypeDatabase:
		return checkDatabaseSourceHealth(ctx, source.Config.Database)
	default:
		return SourceHealthHealthy, ""
	}
}

func checkHTTPSourceHealth(ctx context.Context, config *HTTPSource) (string, string) {
	if err := validateHTTPSource(config); err != nil {
		return SourceHealthUnhealthy, err.Error()
	}
	status, _, _, err := doHTTP(ctx, config, requestURL(config, 0, 0, nil))
	if err != nil {
		return SourceHealthUnhealthy, err.Error()
	}
	if status < 200 || status >= 300 {
		return SourceHealthUnhealthy, fmt.Sprintf("接口返回 HTTP %d", status)
	}
	return SourceHealthHealthy, ""
}

func checkDatabaseSourceHealth(ctx context.Context, config *DatabaseSource) (string, string) {
	probe, err := ProbeDatabaseSource(ctx, config)
	if err != nil {
		return SourceHealthUnhealthy, err.Error()
	}
	if probe.Error != "" {
		return SourceHealthUnhealthy, probe.Error
	}
	return SourceHealthHealthy, ""
}
