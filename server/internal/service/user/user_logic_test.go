package user

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

func userStrPtr(value string) *string { return &value }

// 邮箱格式校验应要求本地部分、域名与顶级域齐全，并限制长度不超过 255。
func boolRef(value bool) *bool { return &value }

func TestIsValidEmailRules(t *testing.T) {
	valid := []string{
		"a@b.co",
		"user.name+tag@example.com",
		"用户@例子.公司",
		strings.Repeat("a", 250) + "@b.co",
	}
	for _, email := range valid {
		if !IsValidEmail(email) {
			t.Fatalf("邮箱 %q 应合法", email)
		}
	}
	invalid := []string{
		"",
		"bad",
		"a@b",
		"a@b.",
		"a@.com",
		"a b@c.com",
		"a@@b.com",
		"@b.com",
		strings.Repeat("a", 251) + "@b.co",
	}
	for _, email := range invalid {
		if IsValidEmail(email) {
			t.Fatalf("邮箱 %q 应非法", email)
		}
	}
}

// 资料校验应覆盖姓名长度、邮箱、电话格式与头像地址长度边界。
func TestValidateUserProfileBoundaries(t *testing.T) {
	if err := validateUserProfile("张三", "a@b.co", nil, nil); err != nil {
		t.Fatalf("基础合法资料不应报错: %v", err)
	}
	if err := validateUserProfile(strings.Repeat("名", 128), strings.Repeat("a", 250)+"@b.co", nil, nil); err != nil {
		t.Fatalf("边界姓名与邮箱应合法: %v", err)
	}
	okPhone := []string{"", "+86 138 0000 0000", "123456", "1" + strings.Repeat("2", 30)}
	for _, phone := range okPhone {
		if err := validateUserProfile("张三", "a@b.co", userStrPtr(phone), nil); err != nil {
			t.Fatalf("电话 %q 应合法: %v", phone, err)
		}
	}
	badCases := []struct {
		name, email  string
		phone, image *string
	}{
		{"", "a@b.co", nil, nil},
		{"   ", "a@b.co", nil, nil},
		{strings.Repeat("名", 129), "a@b.co", nil, nil},
		{"张三", "", nil, nil},
		{"张三", strings.Repeat("a", 251) + "@b.co", nil, nil},
		{"张三", "a@b.co", userStrPtr("12345"), nil},
		{"张三", "a@b.co", userStrPtr("1" + strings.Repeat("2", 32)), nil},
		{"张三", "a@b.co", userStrPtr("phone-12345"), nil},
		{"张三", "a@b.co", nil, userStrPtr(strings.Repeat("a", 513))},
	}
	for _, c := range badCases {
		if err := validateUserProfile(c.name, c.email, c.phone, c.image); err == nil {
			t.Fatalf("应拒绝资料: name=%q email=%q phone=%v image=%v", c.name, c.email, c.phone, c.image)
		}
	}
	if err := validateUserProfile("张三", "a@b.co", nil, userStrPtr(strings.Repeat("a", 512))); err != nil {
		t.Fatalf("512 字符头像应合法: %v", err)
	}
}

// 密码策略按字符数限制 8-128 位，中文字符同样逐个计数。
func TestValidatePasswordPolicyBoundaries(t *testing.T) {
	valid := []string{"12345678", strings.Repeat("a", 128), "八个中文字符密码"}
	for _, password := range valid {
		if err := validatePasswordPolicy(password); err != nil {
			t.Fatalf("密码 %q 应合法: %v", password, err)
		}
	}
	for _, password := range []string{"1234567", strings.Repeat("a", 129), strings.Repeat("密", 129)} {
		err := validatePasswordPolicy(password)
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("密码 %q 应被 400 拒绝，得到 %v", password, err)
		}
	}
}

// 去空去重应保留首次出现顺序，并统计唯一非空值数量。
func TestDedupeStringsPreservesOrder(t *testing.T) {
	got := dedupeStrings([]string{"b", "", "a", "b", "c", "a", ""})
	if len(got) != 3 || got[0] != "b" || got[1] != "a" || got[2] != "c" {
		t.Fatalf("去重结果不正确: %v", got)
	}
	if countUniqueStrings([]string{"x", "x", "", "y", "z", "y"}) != 3 {
		t.Fatal("唯一值数量统计不正确")
	}
	if dedupeStrings(nil) == nil {
		t.Fatal("空输入应返回非 nil 空切片")
	}
}

// 多值拆分应识别中英文逗号、顿号、分号和空白并忽略空片段。
func TestSplitMultiValuesSeparators(t *testing.T) {
	got := splitMultiValues("角色甲、角色乙,角色丙;角色丁，角色戊；角色己 角色庚\t角色辛")
	if len(got) != 8 || got[0] != "角色甲" || got[7] != "角色辛" {
		t.Fatalf("多值拆分不正确: %v", got)
	}
	empty := splitMultiValues("  ,、;，；  ")
	if len(empty) != 0 || empty == nil {
		t.Fatalf("空内容应返回空切片: %v", empty)
	}
}

// 按名称解析标识应逐个返回匹配结果，重复同名优先报错，缺失名称给出明确提示。
func TestResolveIDsByNamesFeedback(t *testing.T) {
	byName := map[string]string{"角色甲": "r1", "角色乙": "r2", "重名": "r3"}
	duplicated := map[string]bool{"重名": true}
	idsValue, message := resolveIDsByNames([]string{"角色乙", "角色甲"}, byName, duplicated, "角色")
	if message != "" || len(idsValue) != 2 || idsValue[0] != "r2" || idsValue[1] != "r1" {
		t.Fatalf("顺序解析不正确: %v %q", idsValue, message)
	}
	if _, message = resolveIDsByNames([]string{"角色甲", "不存在"}, byName, duplicated, "角色"); message != "角色「不存在」不存在" {
		t.Fatalf("缺失提示不正确: %q", message)
	}
	if _, message = resolveIDsByNames([]string{"重名"}, byName, duplicated, "角色"); message != "角色「重名」有多个同名,请先改名" {
		t.Fatalf("重名提示不正确: %q", message)
	}
	if idsValue, message = resolveIDsByNames(nil, byName, duplicated, "部门"); message != "" || len(idsValue) != 0 {
		t.Fatalf("空列表应返回空结果: %v %q", idsValue, message)
	}
}

// 空切片归一化与布尔转数字辅助函数行为应保持稳定。
func TestEmptyIfNilAndBoolToInt(t *testing.T) {
	empty := emptyIfNil(nil)
	if empty == nil || len(empty) != 0 {
		t.Fatal("nil 应转成非 nil 空切片")
	}
	items := []string{"a"}
	if got := emptyIfNil(items); len(got) != 1 || got[0] != "a" {
		t.Fatalf("非 nil 切片不应改变: %v", got)
	}
	if boolToInt(true) != 1 || boolToInt(false) != 0 {
		t.Fatal("布尔转数字不正确")
	}
}

// 新建用户应在触库前拦截非法姓名、邮箱与短密码。
func TestCreateRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name, email, password, message string
	}{
		{"   ", "new@example.com", "Passw0rd!123", "姓名不能为空"},
		{"新用户", "bad-email", "Passw0rd!123", "请输入有效的邮箱地址"},
		{"新用户", "new@example.com", "1234567", "密码至少8位"},
	}
	for _, c := range cases {
		_, err := Create(context.Background(), c.name, c.email, c.password, "actor")
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != c.message {
			t.Fatalf("%s: 期望 400 %q，得到 %v", c.name, c.message, err)
		}
	}
}

// 修改用户应在触库前拦截非法资料、非法状态与停用当前登录账号。
func TestUpdateRejectsInvalidInputs(t *testing.T) {
	ctx := context.Background()
	if err := Update(ctx, "target", "  ", "a@b.co", nil, nil, nil, boolRef(false), nil, nil, "caller", true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空姓名应 400: %v", err)
	}
	if err := Update(ctx, "target", "张三", "bad-email", nil, nil, nil, boolRef(false), nil, nil, "caller", true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法邮箱应 400: %v", err)
	}
	badStatus := 2
	if err := Update(ctx, "target", "张三", "a@b.co", nil, nil, &badStatus, boolRef(false), nil, nil, "caller", true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法状态应 400: %v", err)
	}
	zero := 0
	err := Update(ctx, "caller", "张三", "a@b.co", nil, nil, &zero, boolRef(false), nil, nil, "caller", true)
	if gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "不能停用当前登录的账号" {
		t.Fatalf("停用自己应 400: %v", err)
	}
}

// 重置密码入口应先拒绝重置自己与不符合策略的新密码，再查询目标用户。
func TestResetPasswordRejectsSelfAndBadPassword(t *testing.T) {
	ctx := context.Background()
	err := ResetPassword(ctx, "u1", "Passw0rd!123", "u1", true)
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() || err.Error() != "不能重置当前登录账号的密码,请使用个人资料修改" {
		t.Fatalf("重置自己应 403: %v", err)
	}
	if err = ResetPassword(ctx, "u2", "1234567", "u1", true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "密码至少8位" {
		t.Fatalf("短密码应 400: %v", err)
	}
	if err = ResetPassword(ctx, "u2", strings.Repeat("a", 129), "u1", true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "密码不能超过 128 位" {
		t.Fatalf("超长密码应 400: %v", err)
	}
}

// 删除用户应在触库前限制空列表与单次最多 100 个标识。
func TestRemoveRejectsEmptyAndTooManyIDs(t *testing.T) {
	ctx := context.Background()
	if _, err := Remove(ctx, nil, "caller", true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "至少选一个账号" {
		t.Fatalf("空列表应 400: %v", err)
	}
	idsValue := make([]string, 101)
	for i := range idsValue {
		idsValue[i] = "u"
	}
	if _, err := Remove(ctx, idsValue, "caller", true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "一次最多删 100 个账号" {
		t.Fatalf("超过 100 个应 400: %v", err)
	}
}

// 批量导入应在触库前限制空输入与单次最多 500 行。
func TestImportRejectsEmptyAndTooManyRows(t *testing.T) {
	ctx := context.Background()
	if _, err := Import(ctx, nil, "actor"); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "没有可导入的行" {
		t.Fatalf("空导入应 400: %v", err)
	}
	rows := make([]map[string]string, 501)
	if _, err := Import(ctx, rows, "actor"); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "一次最多导入 500 行" {
		t.Fatalf("超过 500 行应 400: %v", err)
	}
}

// 没有邮箱输入时锁定映射应返回空结果且不查询数据库。
func TestLockoutMapEmptyEmails(t *testing.T) {
	for _, emails := range [][]string{nil, make([]string, 0)} {
		lockouts, err := LockoutMap(context.Background(), emails)
		if err != nil || len(lockouts) != 0 {
			t.Fatalf("空邮箱列表应返回空映射: %v %v", lockouts, err)
		}
	}
}
