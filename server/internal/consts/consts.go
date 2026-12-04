// Package consts 放跨模块共享的错误码与常量。
package consts

import "github.com/gogf/gf/v2/errors/gcode"

var (
	// CodeBadGateway 对应 HTTP 502:上游服务异常(如视频平台)。
	CodeBadGateway = gcode.New(50200, "上游服务异常", nil)
	// CodeUnavailable 对应 HTTP 503:依赖未就绪(数据库不可达等)。
	CodeUnavailable = gcode.New(50300, "服务不可用", nil)
	// CodeBadRequest 对应 HTTP 400。
	CodeBadRequest = gcode.New(40000, "请求参数错误", nil)
	// CodeUnauthorized 对应 HTTP 401。
	CodeUnauthorized = gcode.New(40100, "请先登录", nil)
	// CodeForbidden 对应 HTTP 403。
	CodeForbidden = gcode.New(40300, "没有权限", nil)
	// CodeNotFound 对应 HTTP 404。
	CodeNotFound = gcode.New(40400, "资源不存在", nil)
	// CodeConflict 对应 HTTP 409。
	CodeConflict = gcode.New(40900, "数据冲突", nil)
	// CodePreconditionFailed 对应 HTTP 412。
	CodePreconditionFailed = gcode.New(41200, "前置条件不满足", nil)
	// CodeTooManyRequests 对应 HTTP 429。
	CodeTooManyRequests = gcode.New(42900, "请求过于频繁", nil)
)
