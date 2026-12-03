package para_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	parasvc "stacktpl/server/internal/service/para"
)

func TestParaByKeyAndUpsert(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过参数集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	key := "test.para." + suffix
	second := "test.para.b." + suffix
	locked := "test.para.l." + suffix
	t.Cleanup(func() {
		cols := dao.SysPara.Columns()
		_, _ = dao.SysPara.Ctx(ctx).WhereLike(cols.ParaKey, "test.para.%"+suffix+"%").Unscoped().Delete()
	})

	if value, err := parasvc.ByKey(ctx, key); err != nil || value != "" {
		t.Fatalf("不存在的键应返回空: %q %v", value, err)
	}
	if err = parasvc.Update(ctx, key, "first", nil, nil, nil, nil, nil, nil, ""); err != nil {
		t.Fatalf("插入参数: %v", err)
	}
	if value, err := parasvc.ByKey(ctx, key); err != nil || value != "first" {
		t.Fatalf("读取参数: %q %v", value, err)
	}
	if err = parasvc.Update(ctx, key, "second", nil, nil, nil, nil, nil, nil, ""); err != nil {
		t.Fatalf("更新参数: %v", err)
	}
	if value, err := parasvc.ByKey(ctx, key); err != nil || value != "second" {
		t.Fatalf("更新后读取: %q %v", value, err)
	}
	rows, err := parasvc.List(ctx)
	if err != nil {
		t.Fatalf("列表: %v", err)
	}
	found := false
	for _, row := range rows {
		if row.ParaKey == key {
			found = true
		}
	}
	if !found {
		t.Fatal("列表应包含参数")
	}

	if err = parasvc.Create(ctx, second, "true", parasvc.TypeBool, "测试", "", 1, 1, nil, ""); err != nil {
		t.Fatalf("创建开关参数: %v", err)
	}
	if err = parasvc.Create(ctx, second, "true", parasvc.TypeBool, "", "", 1, 1, nil, ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("重复参数应 409,得到 %v", err)
	}
	badBool := parasvc.TypeBool
	if err = parasvc.Update(ctx, second, "yes", &badBool, nil, nil, nil, nil, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法开关值应 400,得到 %v", err)
	}
	if _, err = parasvc.Remove(ctx, []string{second}, ""); err != nil {
		t.Fatalf("删除参数: %v", err)
	}
	if err = parasvc.Create(ctx, second, "false", parasvc.TypeBool, "", "", 1, 1, nil, ""); err != nil {
		t.Fatalf("删除后同名应可重建: %v", err)
	}

	if err = parasvc.Create(ctx, locked, "x", parasvc.TypeString, "", "", 1, 0, nil, ""); err != nil {
		t.Fatalf("创建锁定参数: %v", err)
	}
	if _, err = parasvc.Remove(ctx, []string{locked}, ""); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("锁定参数删除应 403,得到 %v", err)
	}

	if _, err = parasvc.Remove(ctx, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空删除应 400,得到 %v", err)
	}
	if _, err = parasvc.Remove(ctx, make([]string, 101), ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超量删除应 400,得到 %v", err)
	}
	if _, err = parasvc.Remove(ctx, []string{"missing"}, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("删除不存在应 404,得到 %v", err)
	}

	// 枚举选项本身的边界
	if err = parasvc.Create(ctx, "test.para.e1."+suffix, "a", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "custom"}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空自定义枚举应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.e2."+suffix, "a", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "custom", Values: []parasvc.Option{{Label: "A", Value: "a"}, {Label: "B", Value: "a"}}}, ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("自定义枚举取值重复应 409,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.e3."+suffix, "a", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "custom", Values: []parasvc.Option{{Label: "", Value: "a"}}}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空枚举名称应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.e4."+suffix, "a", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "bad"}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法枚举来源应 400,得到 %v", err)
	}

	// 只有下拉选项类型才能配置枚举
	if err = parasvc.Create(ctx, "test.para.x."+suffix, "x", parasvc.TypeString, "", "", 1, 1, &parasvc.Options{Source: "custom", Values: []parasvc.Option{{Label: "A", Value: "a"}}}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非下拉类型配枚举应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.y."+suffix, "x", parasvc.TypeEnum, "", "", 1, 1, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("下拉类型缺枚举应 400,得到 %v", err)
	}

	// 枚举选项:自定义
	optionKey := "test.para.o." + suffix
	customOptions := &parasvc.Options{Source: "custom", Values: []parasvc.Option{
		{Label: "开", Value: "true"}, {Label: "关", Value: "false"},
	}}
	if err = parasvc.Create(ctx, optionKey, "true", parasvc.TypeEnum, "测试", "", 1, 1, customOptions, ""); err != nil {
		t.Fatalf("创建自定义枚举参数: %v", err)
	}
	if err = parasvc.Update(ctx, optionKey, "yes", nil, nil, nil, nil, nil, customOptions, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("枚举外取值应 400,得到 %v", err)
	}
	stringKey := "test.para.s." + suffix
	if err = parasvc.Create(ctx, stringKey, "b", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "custom", Values: []parasvc.Option{{Label: "A", Value: "a"}}}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("自定义枚举外值应 400,得到 %v", err)
	}
	dictKey := "test.para.d." + suffix
	if err = parasvc.Create(ctx, dictKey, "true", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "dict", Code: "common_bool"}, ""); err != nil {
		t.Fatalf("创建字典引用参数: %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.d2."+suffix, "yes", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "dict", Code: "common_bool"}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("字典枚举外值应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.bad."+suffix, "true", parasvc.TypeEnum, "", "", 1, 1, &parasvc.Options{Source: "dict", Code: "missing"}, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("引用不存在字典应 404,得到 %v", err)
	}
	rows, err = parasvc.List(ctx)
	if err != nil {
		t.Fatalf("枚举参数列表: %v", err)
	}
	for _, row := range rows {
		if row.ParaKey == optionKey && (row.Options == nil || row.Options.Source != "custom") {
			t.Fatalf("枚举选项未返回: %+v", row.Options)
		}
	}

	// 类型切换:改成非下拉会清空枚举
	if err = parasvc.Update(ctx, dictKey, "true", ptrType(parasvc.TypeBool), nil, nil, nil, nil, nil, ""); err != nil {
		t.Fatalf("切换为开关: %v", err)
	}
	rows, err = parasvc.List(ctx)
	if err != nil {
		t.Fatalf("切换后列表: %v", err)
	}
	for _, row := range rows {
		if row.ParaKey == dictKey && row.Options != nil {
			t.Fatalf("切换类型后枚举应清空: %+v", row.Options)
		}
	}

	// 迁移后的内置枚举参数
	for _, row := range rows {
		switch row.ParaKey {
		case "login.captcha_enabled":
			if row.ParaType != parasvc.TypeEnum || row.Options == nil || row.Options.Code != "common_bool" {
				t.Fatalf("登录验证码参数类型/字典不正确: %+v %+v", row.ParaType, row.Options)
			}
		case "page.filters":
			if row.ParaType != parasvc.TypeJSON {
				t.Fatalf("page.filters 应为 JSON 类型: %d", row.ParaType)
			}
		}
	}

	// 类型/键校验
	if err = parasvc.Create(ctx, "1bad", "x", parasvc.TypeString, "", "", 1, 1, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法键应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.t."+suffix, "-1", parasvc.TypeInt, "", "", 1, 1, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("负数整数应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.t."+suffix, "{bad", parasvc.TypeJSON, "", "", 1, 1, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("坏 JSON 应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.t."+suffix, "x", 9, "", "", 1, 1, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法类型应 400,得到 %v", err)
	}
	if err = parasvc.Create(ctx, "test.para.t."+suffix, "x", parasvc.TypeString, "", "", 2, 1, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法状态应 400,得到 %v", err)
	}

	// 不存在时带完整字段走创建分支
	typInt := parasvc.TypeInt
	group := "自动"
	remark := "自动创建"
	statusOne, editableOne := 1, 1
	missingKey := "test.para.m." + suffix
	if err = parasvc.Update(ctx, missingKey, "5", &typInt, &group, &remark, &statusOne, &editableOne, nil, ""); err != nil {
		t.Fatalf("不存在参数全字段更新应创建: %v", err)
	}

	// 锁定参数不可更新
	badStatus := 2
	if err = parasvc.Update(ctx, locked, "x", nil, nil, nil, &badStatus, nil, nil, ""); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("锁定参数更新应 403,得到 %v", err)
	}

	if _, err = parasvc.Import(ctx, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空导入应 400,得到 %v", err)
	}
	if _, err = parasvc.Import(ctx, make([]map[string]string, 2001), ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超量导入应 400,得到 %v", err)
	}
	result, err := parasvc.Import(ctx, []map[string]string{
		{"key": "test.para.i1." + suffix, "value": "3", "type": "整数", "group": "导入", "status": "0"},
		{"key": "test.para.i2." + suffix, "value": "not-bool", "type": "开关"},
		{"key": "test.para.i3." + suffix, "value": "true", "type": "bool"},
		{"key": "test.para.i3." + suffix, "value": "true", "type": "bool"},
		{"key": locked, "value": "x", "type": "string"},
		{"key": "1bad", "value": "x", "type": "string"},
	}, "")
	if err != nil || result.Created != 2 || len(result.Duplicates) != 1 || len(result.Errors) != 3 {
		t.Fatalf("导入结果不符: %+v %v", result, err)
	}
}

func ptrType(value int) *int {
	return &value
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
