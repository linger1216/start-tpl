// Package config 负责进程级配置:优先读环境变量,缺失时回落到本地 .env 文件。
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/joho/godotenv"
)

const envHint = "请在 server/.env.local 或 .env.local 中配置 DATABASE_URL(例如 mysql://user:pass@127.0.0.1:3306/stack_tpl_go)"

type Config struct {
	Addr          string
	Port          int
	DatabaseURL   string
	PublicOrigins []string
}

// Load 读取配置。启动时自动加载本地 env 文件:
// server/.env.local → .env.local → .env;已存在的环境变量优先。
func Load() (Config, error) {
	_ = godotenv.Load("server/.env.local", ".env.local", ".env")

	port := 8090
	if raw := os.Getenv("PORT"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > 65535 {
			return Config{}, fmt.Errorf("PORT 无效: %q", raw)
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
	return Config{Addr: addr, Port: port, DatabaseURL: os.Getenv("DATABASE_URL"), PublicOrigins: origins}, nil
}

// ApplyDB 把 DATABASE_URL 注册成 GoFrame 的默认数据库节点。
// 本期只支持 mysql://;达梦/PostgreSQL 作为远期目标,届时按 scheme 分派。
func ApplyDB(raw string) error {
	if raw == "" {
		return fmt.Errorf("缺少 DATABASE_URL:%s", envHint)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("DATABASE_URL 解析失败: %w", err)
	}
	if u.Scheme != "mysql" {
		return fmt.Errorf("暂不支持的数据库协议: %s", u.Scheme)
	}
	port := 3306
	if u.Port() != "" {
		if port, err = strconv.Atoi(u.Port()); err != nil {
			return fmt.Errorf("DATABASE_URL 端口无效: %s", u.Port())
		}
	}
	user, err := url.PathUnescape(u.User.Username())
	if err != nil {
		return fmt.Errorf("DATABASE_URL 用户名无效: %w", err)
	}
	password, _ := u.User.Password()
	name := strings.TrimPrefix(u.Path, "/")
	if name == "" {
		return fmt.Errorf("DATABASE_URL 缺少数据库名:%s", envHint)
	}

	gdb.SetConfig(gdb.Config{
		"default": gdb.ConfigGroup{
			gdb.ConfigNode{
				Type:     "mysql",
				Host:     u.Hostname(),
				Port:     strconv.Itoa(port),
				User:     user,
				Pass:     password,
				Name:     name,
				Charset:  "utf8mb4",
				Timezone: "Local",
			},
		},
	})
	return nil
}
