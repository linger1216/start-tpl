package v1_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	v1 "stacktpl/server/api/v1"
)

// requestRouteOf 读取请求结构体上嵌入 g.Meta 的路由路径与 HTTP 方法。
func requestRouteOf(t *testing.T, req any) (string, string) {
	t.Helper()
	typ := reflect.TypeOf(req)
	metaType := reflect.TypeOf(g.Meta{})
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Anonymous && field.Type == metaType {
			return field.Tag.Get("path"), field.Tag.Get("method")
		}
	}
	t.Fatalf("%T 缺少 g.Meta 路由声明", req)
	return "", ""
}

// 认证接口路由应符合约定的 REST 路径与动词（集合会话、邮箱换绑、密码重置等）。
func TestAuthAPIRouteContract(t *testing.T) {
	cases := []struct {
		req         any
		method, uri string
	}{
		{v1.CaptchaReq{}, "get", "/auth/captcha"},
		{v1.VerifyCaptchaReq{}, "post", "/auth/captcha/verify"},
		{v1.LoginReq{}, "post", "/auth/login"},
		{v1.LogoutReq{}, "delete", "/auth/session"},
		{v1.SessionReq{}, "get", "/auth/session"},
		{v1.ProfileReq{}, "get", "/auth/profile"},
		{v1.UpdateProfileReq{}, "put", "/auth/profile"},
		{v1.UpdateAvatarReq{}, "put", "/auth/profile/avatar"},
		{v1.SendEmailVerificationReq{}, "post", "/auth/email/verification"},
		{v1.ChangeEmailReq{}, "post", "/auth/email/change"},
		{v1.VerifyEmailReq{}, "post", "/auth/email/verify"},
		{v1.ListSessionsReq{}, "get", "/auth/sessions"},
		{v1.RemoveSessionReq{}, "delete", "/auth/sessions/{id}"},
		{v1.RemoveOtherSessionsReq{}, "delete", "/auth/sessions/others"},
		{v1.ForgotPasswordReq{}, "post", "/auth/password/forgot"},
		{v1.ResetPasswordReq{}, "post", "/auth/password/reset"},
		{v1.ChangePasswordReq{}, "post", "/auth/password"},
		{v1.AccessCheckReq{}, "get", "/auth/access"},
	}
	for _, c := range cases {
		path, method := requestRouteOf(t, c.req)
		if path != c.uri || method != c.method {
			t.Fatalf("%T 路由应 %s %s，实际 %s %s", c.req, c.method, c.uri, method, path)
		}
	}
}

// 用户管理接口路由应符合约定的 REST 路径与动词（分页查询、批量删除、子资源会话等）。
func TestUserAPIRouteContract(t *testing.T) {
	cases := []struct {
		req         any
		method, uri string
	}{
		{v1.PageUsersReq{}, "get", "/users"},
		{v1.AllUsersReq{}, "get", "/users/all"},
		{v1.CreateUserReq{}, "post", "/users"},
		{v1.ImportUsersReq{}, "post", "/users/import"},
		{v1.UpdateUserReq{}, "patch", "/users/{id}"},
		{v1.RemoveUsersReq{}, "delete", "/users"},
		{v1.UserRolesReq{}, "get", "/users/{id}/roles"},
		{v1.ResetUserPasswordReq{}, "put", "/users/{id}/password"},
		{v1.IssueUserTokenReq{}, "post", "/users/{id}/token"},
		{v1.ListUserSessionsReq{}, "get", "/users/{id}/sessions"},
		{v1.RevokeUserSessionsReq{}, "delete", "/users/{id}/sessions"},
		{v1.RevokeUserSessionReq{}, "delete", "/users/{id}/sessions/{sessionId}"},
		{v1.UnlockUserReq{}, "delete", "/users/{id}/lockout"},
	}
	for _, c := range cases {
		path, method := requestRouteOf(t, c.req)
		if path != c.uri || method != c.method {
			t.Fatalf("%T 路由应 %s %s，实际 %s %s", c.req, c.method, c.uri, method, path)
		}
	}
}

// 认证与用户请求的必填、格式和长度校验规则应声明在 API 结构体标签上。
func TestAuthUserRequestValidationTags(t *testing.T) {
	cases := []struct {
		req    any
		field  string
		substr []string
		in     string
	}{
		{v1.VerifyCaptchaReq{}, "CaptchaId", []string{"required"}, ""},
		{v1.LoginReq{}, "Email", []string{"required", "email", "max-length:255"}, ""},
		{v1.LoginReq{}, "Password", []string{"required", "max-length:128"}, ""},
		{v1.UpdateProfileReq{}, "Name", []string{"required", "max-length:128"}, ""},
		{v1.ChangeEmailReq{}, "Email", []string{"required", "email", "max-length:255"}, ""},
		{v1.ChangeEmailReq{}, "Password", []string{"required"}, ""},
		{v1.VerifyEmailReq{}, "Token", []string{"required"}, ""},
		{v1.RemoveSessionReq{}, "Id", []string{"required", "max-length:36"}, "path"},
		{v1.ForgotPasswordReq{}, "Email", []string{"required", "email", "max-length:255"}, ""},
		{v1.ResetPasswordReq{}, "Token", []string{"required"}, ""},
		{v1.ResetPasswordReq{}, "NewPassword", []string{"required", "min-length:8", "max-length:128"}, ""},
		{v1.ChangePasswordReq{}, "OldPassword", []string{"required"}, ""},
		{v1.ChangePasswordReq{}, "NewPassword", []string{"required", "min-length:8", "max-length:128"}, ""},
		{v1.AccessCheckReq{}, "Path", []string{"required", "max-length:255"}, ""},
		{v1.UpdateAvatarReq{}, "Image", []string{"max-length:512"}, ""},
		{v1.PageUsersReq{}, "Status", []string{"in:0,1"}, ""},
		{v1.CreateUserReq{}, "Name", []string{"required", "max-length:128"}, ""},
		{v1.CreateUserReq{}, "Email", []string{"required", "email", "max-length:255"}, ""},
		{v1.CreateUserReq{}, "Password", []string{"required", "min-length:8", "max-length:128"}, ""},
		{v1.ImportUsersReq{}, "Rows", []string{"required", "min-length:1", "max-length:500"}, ""},
		{v1.UpdateUserReq{}, "Id", []string{"required"}, "path"},
		{v1.UpdateUserReq{}, "Name", []string{"required", "max-length:128"}, ""},
		{v1.UpdateUserReq{}, "Email", []string{"required", "email", "max-length:255"}, ""},
		{v1.RemoveUsersReq{}, "Ids", []string{"required"}, "query"},
		{v1.ResetUserPasswordReq{}, "Password", []string{"required", "min-length:8", "max-length:128"}, ""},
		{v1.IssueUserTokenReq{}, "Days", []string{"between:1,3650"}, ""},
		{v1.RevokeUserSessionReq{}, "SessionId", []string{"required", "max-length:36"}, "path"},
	}
	for _, c := range cases {
		field, ok := reflect.TypeOf(c.req).FieldByName(c.field)
		if !ok {
			t.Fatalf("%T 缺少字段 %s", c.req, c.field)
		}
		rule := field.Tag.Get("v")
		for _, sub := range c.substr {
			if !strings.Contains(rule, sub) {
				t.Fatalf("%T.%s 校验规则 %q 应包含 %q", c.req, c.field, rule, sub)
			}
		}
		if c.in != "" && field.Tag.Get("in") != c.in {
			t.Fatalf("%T.%s 参数位置应为 %s，实际 %q", c.req, c.field, c.in, field.Tag.Get("in"))
		}
	}
}

// 用户与个人资料响应应嵌入 CommonDto，分页响应直接返回 rows/total/page/pageSize/stats。
func TestAuthUserResponseShapes(t *testing.T) {
	var _ v1.CreateUserRes = v1.UserItem{}
	var _ v1.ProfileRes = v1.ProfileInfo{}

	commonType := reflect.TypeOf(v1.CommonDto{})
	for _, target := range []any{v1.UserItem{}, v1.ProfileInfo{}} {
		typ := reflect.TypeOf(target)
		embedded := false
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			if field.Anonymous && field.Type == commonType {
				embedded = true
			}
		}
		if !embedded {
			t.Fatalf("%T 应嵌入 v1.CommonDto", target)
		}
	}
	pageType := reflect.TypeOf(v1.PageUsersRes{})
	for _, name := range []string{"Rows", "Total", "Page", "PageSize", "Stats"} {
		if _, ok := pageType.FieldByName(name); !ok {
			t.Fatalf("PageUsersRes 缺少字段 %s", name)
		}
	}
}
