package v1_test

import (
	"reflect"
	"strings"
	"testing"

	v1 "stacktpl/server/api/v1"
)

// assertRequestFieldValidation 校验请求字段同时声明中文别名 p 与所需的 v 校验段
func assertRequestFieldValidation(t *testing.T, req any, fieldName string, tokens ...string) {
	t.Helper()
	typ := reflect.TypeOf(req)
	field, ok := typ.FieldByName(fieldName)
	if !ok {
		t.Fatalf("%s 缺少字段 %s", typ.Name(), fieldName)
	}
	if strings.TrimSpace(field.Tag.Get("p")) == "" {
		t.Fatalf("%s.%s 缺少中文别名 p 标签", typ.Name(), fieldName)
	}
	tag := field.Tag.Get("v")
	if tag == "" {
		t.Fatalf("%s.%s 缺少 v 校验标签", typ.Name(), fieldName)
	}
	parts := make(map[string]bool)
	for _, token := range strings.Split(tag, "|") {
		parts[token] = true
	}
	for _, want := range tokens {
		if !parts[want] {
			t.Fatalf("%s.%s 的 v 标签 %q 缺少 %q", typ.Name(), fieldName, tag, want)
		}
	}
}

// TestPermOrgRequestsDeclareValidationRules 验证权限、角色、菜单、部门与数据范围请求的必填/长度/枚举校验声明
func TestPermOrgRequestsDeclareValidationRules(t *testing.T) {
	checks := []struct {
		req    any
		field  string
		tokens []string
	}{
		{v1.CreateRoleReq{}, "Name", []string{"required", "max-length:32"}},
		{v1.CreateRoleReq{}, "Remark", []string{"max-length:255"}},
		{v1.UpdateRoleReq{}, "Id", []string{"required"}},
		{v1.UpdateRoleReq{}, "Name", []string{"required", "max-length:32"}},
		{v1.UpdateRoleReq{}, "Remark", []string{"max-length:255"}},
		{v1.UpdateRoleReq{}, "Status", []string{"in:0,1"}},
		{v1.RemoveRolesReq{}, "Ids", []string{"required"}},
		{v1.RoleUsersReq{}, "Id", []string{"required"}},
		{v1.AddRoleUserReq{}, "Id", []string{"required"}},
		{v1.AddRoleUserReq{}, "UserId", []string{"required"}},
		{v1.RemoveRoleUserReq{}, "Id", []string{"required"}},
		{v1.RemoveRoleUserReq{}, "UserId", []string{"required"}},
		{v1.RoleMenuIdsReq{}, "Id", []string{"required"}},
		{v1.SetRoleMenusReq{}, "Id", []string{"required"}},

		{v1.CreateMenuReq{}, "Name", []string{"required", "max-length:128"}},
		{v1.CreateMenuReq{}, "Path", []string{"required", "max-length:255"}},
		{v1.CreateMenuReq{}, "Type", []string{"in:1,2,3"}},
		{v1.CreateMenuReq{}, "Icon", []string{"max-length:128"}},
		{v1.CreateMenuReq{}, "Perm", []string{"max-length:64"}},
		{v1.UpdateMenuReq{}, "Id", []string{"required"}},
		{v1.UpdateMenuReq{}, "Name", []string{"required", "max-length:128"}},
		{v1.UpdateMenuReq{}, "Path", []string{"required", "max-length:255"}},
		{v1.UpdateMenuReq{}, "Type", []string{"required", "in:1,2,3"}},
		{v1.UpdateMenuReq{}, "Icon", []string{"max-length:128"}},
		{v1.UpdateMenuReq{}, "Perm", []string{"max-length:64"}},
		{v1.RemoveMenuReq{}, "Id", []string{"required"}},
		{v1.ReorderMenusReq{}, "OrderedIds", []string{"required", "min-length:1"}},

		{v1.CreateDepartmentReq{}, "Name", []string{"required", "max-length:64"}},
		{v1.CreateDepartmentReq{}, "Remark", []string{"max-length:255"}},
		{v1.UpdateDepartmentReq{}, "Id", []string{"required"}},
		{v1.UpdateDepartmentReq{}, "Name", []string{"required", "max-length:64"}},
		{v1.UpdateDepartmentReq{}, "Remark", []string{"max-length:255"}},
		{v1.UpdateDepartmentReq{}, "Status", []string{"in:0,1"}},
		{v1.RemoveDepartmentReq{}, "Id", []string{"required"}},
		{v1.ReorderDepartmentsReq{}, "OrderedIds", []string{"required", "min-length:1"}},
		{v1.DepartmentMembersReq{}, "Id", []string{"required"}},
		{v1.AddDepartmentMemberReq{}, "Id", []string{"required"}},
		{v1.AddDepartmentMemberReq{}, "UserId", []string{"required"}},
		{v1.RemoveDepartmentMemberReq{}, "Id", []string{"required"}},
		{v1.RemoveDepartmentMemberReq{}, "UserId", []string{"required"}},

		{v1.CreateDataScopePolicyReq{}, "Subject", []string{"required", "max-length:48"}},
		{v1.CreateDataScopePolicyReq{}, "Resource", []string{"required", "max-length:64"}},
		{v1.CreateDataScopePolicyReq{}, "Column", []string{"max-length:64"}},
		{v1.CreateDataScopePolicyReq{}, "ValueKey", []string{"max-length:64"}},
		{v1.CreateDataScopePolicyReq{}, "PluginKey", []string{"max-length:64"}},
		{v1.CreateDataScopePolicyReq{}, "Remark", []string{"max-length:255"}},
		{v1.CreateDataScopePolicyReq{}, "Status", []string{"in:0,1,2"}},
		{v1.UpdateDataScopePolicyReq{}, "Id", []string{"required"}},
		{v1.UpdateDataScopePolicyReq{}, "Subject", []string{"max-length:48"}},
		{v1.UpdateDataScopePolicyReq{}, "Resource", []string{"max-length:64"}},
		{v1.UpdateDataScopePolicyReq{}, "Column", []string{"max-length:64"}},
		{v1.UpdateDataScopePolicyReq{}, "ValueKey", []string{"max-length:64"}},
		{v1.UpdateDataScopePolicyReq{}, "PluginKey", []string{"max-length:64"}},
		{v1.UpdateDataScopePolicyReq{}, "Remark", []string{"max-length:255"}},
		{v1.UpdateDataScopePolicyReq{}, "Status", []string{"in:0,1,2"}},
		{v1.RemoveDataScopePoliciesReq{}, "Ids", []string{"required"}},
		{v1.PreviewDataScopeReq{}, "Resource", []string{"required", "max-length:64"}},
		{v1.PreviewDataScopeReq{}, "RuleId", []string{"max-length:36"}},
		{v1.PreviewDataScopeReq{}, "UserId", []string{"max-length:36"}},
		{v1.PreviewDataScopeReq{}, "SampleLimit", []string{"between:0,20"}},
		{v1.TestDataPluginReq{}, "PluginKey", []string{"required", "max-length:64"}},
		{v1.CreateDataPluginReq{}, "PluginKey", []string{"required", "max-length:64"}},
		{v1.CreateDataPluginReq{}, "Label", []string{"required", "max-length:64"}},
		{v1.CreateDataPluginReq{}, "Remark", []string{"max-length:255"}},
		{v1.CreateDataPluginReq{}, "Status", []string{"in:0,1"}},
		{v1.UpdateDataPluginReq{}, "PluginKey", []string{"required"}},
		{v1.UpdateDataPluginReq{}, "Label", []string{"max-length:64"}},
		{v1.UpdateDataPluginReq{}, "Remark", []string{"max-length:255"}},
		{v1.UpdateDataPluginReq{}, "Status", []string{"in:0,1"}},
		{v1.RemoveDataPluginsReq{}, "PluginKeys", []string{"required"}},
	}
	for _, c := range checks {
		assertRequestFieldValidation(t, c.req, c.field, c.tokens...)
	}
}
