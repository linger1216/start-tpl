package datasystem

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/dbconn"
)

const dbProbeTimeout = 10 * time.Second

// ProbeDatabaseSource 连一次数据库,列出目标表的列;不读数据。
// 连不上或表不存在只写 Error,不当作调用失败:界面要把对方的错误原文摆出来。
func ProbeDatabaseSource(ctx context.Context, config *DatabaseSource) (DatabaseProbe, error) {
	if err := validateDatabaseSource(config); err != nil {
		return DatabaseProbe{}, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	result := DatabaseProbe{Table: strings.TrimSpace(config.Table), Columns: []string{}}
	started := time.Now()
	db, err := dbconn.Open(dbconn.Config{
		Type:     dbconn.EngineMySQL,
		Host:     config.Host,
		Port:     config.Port,
		Database: config.Name,
		Username: config.User,
		Password: config.Password,
	})
	if err != nil {
		result.ElapsedMS = time.Since(started).Milliseconds()
		result.Error = fmt.Sprintf("连接数据库失败: %v", err)
		return result, nil
	}
	defer func() { _ = db.Close() }()
	probeCtx, cancel := context.WithTimeout(ctx, dbProbeTimeout)
	defer cancel()
	if err = dbconn.Probe(probeCtx, db); err != nil {
		result.ElapsedMS = time.Since(started).Milliseconds()
		result.Error = fmt.Sprintf("连接数据库失败: %v", err)
		return result, nil
	}
	columns, err := dbconn.TableColumns(probeCtx, db, dbconn.EngineMySQL, result.Table)
	result.ElapsedMS = time.Since(started).Milliseconds()
	if err != nil {
		result.Error = err.Error()
		return result, nil
	}
	result.Columns = columns
	if len(result.Columns) == 0 {
		result.Error = "表里没有列,请确认表名"
	}
	return result, nil
}
