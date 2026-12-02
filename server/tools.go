//go:build tools

// Package tools 只用来固定「后续模块会用到」的依赖,
// 避免 go mod tidy 把它们当未使用模块删掉。不参与正常构建。
package tools

import (
	_ "github.com/casbin/casbin/v2"
	_ "github.com/robfig/cron/v3"
	_ "github.com/wneessen/go-mail"
)
