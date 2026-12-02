// Package config 负责进程级配置:只从环境变量读取,不依赖 config 文件。
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
)

type Config struct {
	Addr          string
	Port          int
	DatabaseURL   string
	PublicOrigins []string
}

func Load() Config {
	port := 8080
	if raw := os.Getenv("PORT"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > 65535 {
			panic(fmt.Errorf("PORT 无效: %q", raw))
		}
		port = n
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "0.0.0.0"
	}
	var origins []string
	for _, item := range strings.Split(os.Getenv("PUBLIC_ORIGIN"), ",") {
		if item = strings.TrimSpace(item); item != "" {
			origins = append(origins, item)
		}
	}
	return Config{Addr: addr, Port: port, DatabaseURL: os.Getenv("DATABASE_URL"), PublicOrigins: origins}
}

// ApplyDB 把 DATABASE_URL 注册成 GoFrame 的默认数据库节点。
// 本期只支持 mysql://;达梦/PostgreSQL 作为远期目标,届时按 scheme 分派。
func ApplyDB(raw string) {
	if raw == "" {
		panic("缺少 DATABASE_URL")
	}
	u, err := url.Parse(raw)
	if err != nil {
		panic(fmt.Errorf("DATABASE_URL 解析失败: %w", err))
	}
	if u.Scheme != "mysql" {
		panic(fmt.Errorf("暂不支持的数据库协议: %s", u.Scheme))
	}
	port := 3306
	if u.Port() != "" {
		if port, err = strconv.Atoi(u.Port()); err != nil {
			panic(fmt.Errorf("DATABASE_URL 端口无效: %s", u.Port()))
		}
	}
	user, err := url.PathUnescape(u.User.Username())
	if err != nil {
		panic(fmt.Errorf("DATABASE_URL 用户名无效: %w", err))
	}
	password, _ := u.User.Password()

	gdb.SetConfig(gdb.Config{
		"default": gdb.ConfigGroup{
			gdb.ConfigNode{
				Type:     "mysql",
				Host:     u.Hostname(),
				Port:     strconv.Itoa(port),
				User:     user,
				Pass:     password,
				Name:     trimSlash(u.Path),
				Charset:  "utf8mb4",
				Timezone: "Local",
			},
		},
	})
}

func trimSlash(path string) string {
	if len(path) > 0 && path[0] == '/' {
		return path[1:]
	}
	return path
}
