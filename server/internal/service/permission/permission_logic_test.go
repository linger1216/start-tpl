package permission

import (
	"slices"
	"testing"

	"github.com/casbin/casbin/v2"
	casbinmodel "github.com/casbin/casbin/v2/model"
)

// TestPermissionDedupeStrings 验证权限码去重保持首次出现的顺序
func TestPermissionDedupeStrings(t *testing.T) {
	cases := []struct {
		label string
		in    []string
		want  []string
	}{
		{"保持顺序去重", []string{"a", "b", "a", "c", "b"}, []string{"a", "b", "c"}},
		{"空输入返回空切片", nil, []string{}},
		{"无重复保持原样", []string{"menu:m1", "sys:user:add"}, []string{"menu:m1", "sys:user:add"}},
	}
	for _, c := range cases {
		got := dedupeStrings(c.in)
		if !slices.Equal(got, c.want) {
			t.Fatalf("%s: dedupeStrings(%v) = %v, want %v", c.label, c.in, got, c.want)
		}
	}
}

// TestPermissionModelMatchesPolicies 验证 Casbin 模型支持角色继承、直接主体与通配授权
func TestPermissionModelMatchesPolicies(t *testing.T) {
	model, err := casbinmodel.NewModelFromString(modelText)
	if err != nil {
		t.Fatalf("解析 Casbin 模型: %v", err)
	}
	enforcer, err := casbin.NewEnforcer(model)
	if err != nil {
		t.Fatalf("创建 Casbin 执行器: %v", err)
	}
	addPolicy := func(sub, obj, act string) {
		t.Helper()
		if _, err := enforcer.AddPolicy(sub, obj, act); err != nil {
			t.Fatalf("添加策略(%s,%s,%s): %v", sub, obj, act, err)
		}
	}
	addGroup := func(sub, role string) {
		t.Helper()
		if _, err := enforcer.AddGroupingPolicy(sub, role); err != nil {
			t.Fatalf("添加角色关系(%s,%s): %v", sub, role, err)
		}
	}

	addPolicy("role:r1", "sys:user:edit", "access")
	addPolicy("role:r3", "sys:role:view", "access")
	addPolicy("role:admin", "*", "*")
	addPolicy("*", "sys:public:read", "access")
	addPolicy("user:u3", "sys:direct:view", "access")
	addGroup("role:r2", "role:r1")
	addGroup("user:u1", "role:r2")
	addGroup("user:u2", "role:r3")
	addGroup("user:admin", "role:admin")

	cases := []struct {
		sub, obj, act string
		want          bool
	}{
		{"user:u1", "sys:user:edit", "access", true},
		{"user:u1", "sys:user:edit", "delete", false},
		{"user:u1", "sys:role:view", "access", false},
		{"user:u2", "sys:role:view", "access", true},
		{"user:u2", "sys:user:edit", "access", false},
		{"user:admin", "any:object:any", "any", true},
		{"user:nobody", "sys:public:read", "access", true},
		{"user:nobody", "sys:public:read", "write", false},
		{"user:nobody", "sys:role:view", "access", false},
		{"user:u3", "sys:direct:view", "access", true},
		{"user:u1", "sys:direct:view", "access", false},
	}
	for _, c := range cases {
		got, err := enforcer.Enforce(c.sub, c.obj, c.act)
		if err != nil {
			t.Fatalf("Enforce(%q,%q,%q): %v", c.sub, c.obj, c.act, err)
		}
		if got != c.want {
			t.Fatalf("Enforce(%q,%q,%q) = %v, want %v", c.sub, c.obj, c.act, got, c.want)
		}
	}
}
