package dict_test

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	dictsvc "stacktpl/server/internal/service/dict"
)

func TestDictCRUDAndImport(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过字典集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	code := "test_dict_" + suffix
	second := "test_dict_b_" + suffix
	t.Cleanup(func() {
		cols := dao.SysDict.Columns()
		_, _ = dao.SysDict.Ctx(ctx).WhereLike(cols.Code, "test_dict_%"+suffix+"%").Unscoped().Delete()
	})

	row, err := dictsvc.Create(ctx, code, "测试字典", []dictsvc.Item{{Label: "甲", Value: "a"}}, nil, 1, "")
	if err != nil {
		t.Fatalf("创建字典: %v", err)
	}
	if _, err = dictsvc.Create(ctx, code, "重名", nil, nil, 1, ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("编码重复应 409,得到 %v", err)
	}
	if _, err = dictsvc.Create(ctx, "Bad-Code", "坏编码", nil, nil, 1, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法编码应 400,得到 %v", err)
	}
	badStatus := 2
	if _, err = dictsvc.Create(ctx, "test_dict_s_"+suffix, "状态", nil, nil, badStatus, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法状态应 400,得到 %v", err)
	}
	if _, err = dictsvc.Create(ctx, "test_dict_n_"+suffix, "", nil, nil, 1, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空名称应 400,得到 %v", err)
	}
	if _, err = dictsvc.Create(ctx, "test_dict_l_"+suffix, strings.Repeat("名", 33), nil, nil, 1, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超长名称应 400,得到 %v", err)
	}
	tooManyItems := make([]dictsvc.Item, 201)
	for i := range tooManyItems {
		tooManyItems[i] = dictsvc.Item{Label: "x", Value: strconv.Itoa(i)}
	}
	if _, err = dictsvc.Create(ctx, "test_dict_m_"+suffix, "多", tooManyItems, nil, 1, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超过 200 项应 400,得到 %v", err)
	}
	if _, err = dictsvc.Create(ctx, "test_dict_e_"+suffix, "空项", []dictsvc.Item{{Label: "", Value: "a"}}, nil, 1, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空字典项应 400,得到 %v", err)
	}
	if _, err = dictsvc.Create(ctx, "test_dict_bad_"+suffix, "重复项", []dictsvc.Item{
		{Label: "甲", Value: "a"}, {Label: "乙", Value: "a"},
	}, nil, 1, ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("字典项取值重复应 409,得到 %v", err)
	}
	if _, err = dictsvc.Update(ctx, "missing", "x", nil, nil, 1, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("更新不存在应 404,得到 %v", err)
	}
	if _, err = dictsvc.Update(ctx, code, "x", nil, nil, 2, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("更新非法状态应 400,得到 %v", err)
	}
	if _, err = dictsvc.Remove(ctx, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空删除应 400,得到 %v", err)
	}
	if _, err = dictsvc.Remove(ctx, make([]string, 101), ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超量删除应 400,得到 %v", err)
	}
	if _, err = dictsvc.Remove(ctx, []string{"missing"}, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("删除不存在应 404,得到 %v", err)
	}

	rows, err := dictsvc.List(ctx)
	if err != nil {
		t.Fatalf("列表: %v", err)
	}
	found := false
	for _, item := range rows {
		if item.Code == code {
			found = true
			if len(item.Items) != 1 || item.Items[0].Value != "a" {
				t.Fatalf("字典项解析不正确: %+v", item.Items)
			}
		}
	}
	if !found {
		t.Fatal("列表应包含新建字典")
	}

	reportOptions, err := dictsvc.ReportOptions(ctx)
	if err != nil {
		t.Fatalf("字典候选: %v", err)
	}
	optionFound := false
	for _, item := range reportOptions {
		if item.Code == code {
			optionFound = true
			if item.Name != "测试字典" || len(item.Labels) != 1 || item.Labels[0] != "甲" {
				t.Fatalf("字典候选不正确: %+v", item)
			}
		}
	}
	if !optionFound {
		t.Fatal("启用字典应出现在填报模板候选中")
	}
	for index := 1; index < len(reportOptions); index++ {
		if reportOptions[index-1].Code > reportOptions[index].Code {
			t.Fatalf("字典候选应按 code 升序: %+v", reportOptions)
		}
	}

	updated, err := dictsvc.Update(ctx, code, "改名", []dictsvc.Item{{Label: "甲", Value: "a"}, {Label: "乙", Value: "b"}}, nil, 0, "")
	if err != nil || updated.Name != "改名" || updated.Status != 0 {
		t.Fatalf("更新字典: %+v %v", updated, err)
	}
	reportOptions, err = dictsvc.ReportOptions(ctx)
	if err != nil {
		t.Fatalf("停用后字典候选: %v", err)
	}
	for _, item := range reportOptions {
		if item.Code == code {
			t.Fatal("停用字典不应出现在填报模板候选中")
		}
	}

	if _, err = dictsvc.Import(ctx, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空导入应 400,得到 %v", err)
	}
	if _, err = dictsvc.Import(ctx, make([]map[string]string, 2001), ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超量导入应 400,得到 %v", err)
	}
	result, err := dictsvc.Import(ctx, []map[string]string{
		{"code": second, "name": "导入字典", "label": "一", "value": "1"},
		{"code": second, "name": "导入字典", "label": "二", "value": "2"},
		{"code": code, "label": "重复", "value": "a"},
		{"code": "bad code", "label": "x", "value": "x"},
		{"code": "test_dict_empty_" + suffix, "label": "", "value": ""},
		{"code": "test_dict_noname_" + suffix, "label": "无名字典", "value": "v"},
	}, "")
	if err != nil {
		t.Fatalf("导入: %v", err)
	}
	if result.Created != 3 || len(result.Duplicates) != 1 || len(result.Errors) != 2 {
		t.Fatalf("导入结果不符: %+v", result)
	}

	if _, err = dictsvc.Remove(ctx, []string{row.Code, second}, ""); err != nil {
		t.Fatalf("删除字典: %v", err)
	}
	record, err := dao.SysDict.Ctx(ctx).Unscoped().Where(dao.SysDict.Columns().Code+" LIKE ?", code+"%").One()
	if err != nil || record.IsEmpty() || !strings.Contains(record[dao.SysDict.Columns().Code].String(), "#d#") {
		t.Fatalf("删除后应写墓碑: %v %v", record.Map(), err)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
