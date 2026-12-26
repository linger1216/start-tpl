package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// hashVerificationToken 应对令牌做 SHA-256 十六进制摘要，防止明文入库。
func TestHashVerificationTokenMatchesSHA256(t *testing.T) {
	got := hashVerificationToken("abc")
	want := sha256.Sum256([]byte("abc"))
	if got != hex.EncodeToString(want[:]) {
		t.Fatalf("令牌摘要不正确: got %s", got)
	}
	if got == hashVerificationToken("abcd") {
		t.Fatal("不同令牌摘要不应相同")
	}
	if strings.Contains(got, "abc") {
		t.Fatal("摘要不应包含明文")
	}
}

// 新验证令牌应为 64 位十六进制随机串且每次不同。
func TestNewVerificationTokenFormat(t *testing.T) {
	first, err := newVerificationToken()
	if err != nil {
		t.Fatalf("newVerificationToken: %v", err)
	}
	second, err := newVerificationToken()
	if err != nil {
		t.Fatalf("newVerificationToken: %v", err)
	}
	if len(first) != 64 || first == second {
		t.Fatalf("验证令牌格式不正确: %q %q", first, second)
	}
	if _, err = hex.DecodeString(first); err != nil {
		t.Fatalf("验证令牌不是十六进制: %v", err)
	}
}

// 站点基址应优先读取 SITE_URL 并去除首尾空白与末尾斜杠，缺失时回落本地默认地址。
func TestSiteBaseURLReadsEnvAndTrimsSlash(t *testing.T) {
	cases := []struct {
		value string
		want  string
	}{
		{"", "http://localhost:3000"},
		{"   ", "http://localhost:3000"},
		{"https://app.example.com/", "https://app.example.com"},
		{"  https://app.example.com///  ", "https://app.example.com"},
		{"http://localhost:3000/", "http://localhost:3000"},
	}
	for _, c := range cases {
		t.Setenv("SITE_URL", c.value)
		if got := siteBaseURL(); got != c.want {
			t.Fatalf("SITE_URL=%q 得到 %q，期望 %q", c.value, got, c.want)
		}
	}
}

// 验证邮件模板应对标题、正文、姓名和链接做 HTML 转义，避免注入。
func TestVerificationMailHTMLEscapesInputs(t *testing.T) {
	html := verificationMailHTML(
		`<script>alert(1)</script>`,
		"你好 & <b>",
		"https://app.example.com/go?a=1&b=2",
		"A&B",
	)
	for _, raw := range []string{"<script>", "<b>", "A&B"} {
		if strings.Contains(html, raw) {
			t.Fatalf("模板不应包含未转义内容 %q", raw)
		}
	}
	for _, escaped := range []string{
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		"你好 &amp; &lt;b&gt;",
		"https://app.example.com/go?a=1&amp;b=2",
		"A&amp;B",
		"24 小时内有效",
	} {
		if !strings.Contains(html, escaped) {
			t.Fatalf("模板应包含转义内容 %q", escaped)
		}
	}
}

// 空令牌换身份应直接返回 401，不访问会话表。
func TestCurrentIdentityRejectsEmptyToken(t *testing.T) {
	identity, err := CurrentIdentity(context.Background(), "")
	if identity != nil || gerror.Code(err).Code() != consts.CodeUnauthorized.Code() || err.Error() != "请先登录" {
		t.Fatalf("空令牌应 401: %+v %v", identity, err)
	}
}

// 重置密码入口应先校验新密码长度（按字符数）与空令牌，再访问数据库。
func TestResetPasswordByTokenValidatesInput(t *testing.T) {
	cases := []struct {
		name     string
		token    string
		password string
		message  string
	}{
		{"7 位密码过短", "token", "1234567", "新密码至少 8 位"},
		{"129 位密码过长", "token", strings.Repeat("a", 129), "密码不能超过 128 位"},
		{"8 个中文字符合法但空令牌被拒", "   ", "八个中文字符密码", "重置链接无效或已过期"},
		{"128 位密码合法但空令牌被拒", "", strings.Repeat("a", 128), "重置链接无效或已过期"},
	}
	for _, c := range cases {
		userID, email, err := ResetPasswordByToken(context.Background(), c.token, c.password)
		if userID != "" || email != "" || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != c.message {
			t.Fatalf("%s: 期望 400 %q，得到 user=%q email=%q err=%v", c.name, c.message, userID, email, err)
		}
	}
}

// 邮箱验证接口应拒绝空白令牌并返回链接无效。
func TestVerifyEmailRejectsBlankToken(t *testing.T) {
	for _, token := range []string{"", "   "} {
		userID, email, err := VerifyEmail(context.Background(), token)
		if userID != "" || email != "" || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "验证链接无效或已过期" {
			t.Fatalf("令牌 %q 应 400: %q %q %v", token, userID, email, err)
		}
	}
}

// 申请重置密码遇到格式非法或超长邮箱时应静默成功，不暴露账号是否存在。
func TestRequestPasswordResetIgnoresInvalidEmail(t *testing.T) {
	for _, email := range []string{"", "bad", "a@b", "a b@c.com", strings.Repeat("a", 251) + "@b.co"} {
		token, err := RequestPasswordReset(context.Background(), email)
		if token != "" || err != nil {
			t.Fatalf("非法邮箱 %q 应静默忽略: %q %v", email, token, err)
		}
	}
}

// 未登录调用邮箱换绑、发送验证邮件、改密、改资料与头像更新时应返回 401。
func TestAccountSelfServiceRequiresSession(t *testing.T) {
	ctx := context.Background()
	checks := []struct {
		name string
		err  error
	}{
		{"发送验证邮件", func() error { _, err := SendEmailVerification(ctx, ""); return err }()},
		{"申请换绑邮箱", func() error {
			_, err := RequestEmailChange(ctx, "", "new@example.com", "Passw0rd!123")
			return err
		}()},
		{"修改姓名", UpdateProfile(ctx, "", "新名字")},
		{"修改头像", UpdateProfileAvatar(ctx, "", "https://example.com/a.png")},
		{"修改密码", ChangePassword(ctx, "", "OldPass!123", "NewPass!123")},
	}
	for _, c := range checks {
		if code, msg := gerror.Code(c.err).Code(), c.err.Error(); code != consts.CodeUnauthorized.Code() || msg != "请先登录" {
			t.Fatalf("%s 应 401，得到 %d %q", c.name, code, msg)
		}
	}
}

// 空令牌登出应为空操作并成功返回。
func TestLogoutWithEmptyTokenSucceeds(t *testing.T) {
	if err := Logout(context.Background(), ""); err != nil {
		t.Fatalf("空令牌登出不应报错: %v", err)
	}
}

// 登录凭据错误应统一返回 401 与模糊提示，避免暴露账号是否存在。
func TestErrInvalidCredentialsMapping(t *testing.T) {
	err := errInvalidCredentials()
	if gerror.Code(err).Code() != consts.CodeUnauthorized.Code() || err.Error() != "邮箱或密码错误" {
		t.Fatalf("凭据错误映射不正确: %d %q", gerror.Code(err).Code(), err.Error())
	}
}
