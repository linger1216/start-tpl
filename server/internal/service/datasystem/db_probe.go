package datasystem

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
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
	db, err := gdb.New(gdb.ConfigNode{
		Type: "mysql", Host: config.Host, Port: strconv.Itoa(config.Port), Name: config.Name,
		User: config.User, Pass: config.Password,
	})
	if err != nil {
		result.ElapsedMS = time.Since(started).Milliseconds()
		result.Error = fmt.Sprintf("连接数据库失败: %v", err)
		return result, nil
	}
	defer db.Close(ctx)
	probeCtx, cancel := context.WithTimeout(ctx, dbProbeTimeout)
	defer cancel()
	records, err := db.GetAll(probeCtx, "SHOW COLUMNS FROM `"+result.Table+"`")
	result.ElapsedMS = time.Since(started).Milliseconds()
	if err != nil {
		result.Error = fmt.Sprintf("读取表结构失败: %v", err)
		return result, nil
	}
	for _, record := range records {
		if field := strings.TrimSpace(record["Field"].String()); field != "" {
			result.Columns = append(result.Columns, field)
		}
	}
	if len(result.Columns) == 0 {
		result.Error = "表里没有列,请确认表名"
	}
	return result, nil
}
