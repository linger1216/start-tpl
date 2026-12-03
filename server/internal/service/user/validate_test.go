package user

import (
	"strings"
	"testing"
)

func TestValidateProfile(t *testing.T) {
	str := func(v string) *string { return &v }
	if err := validateUserProfile("张三", "a@b.co", nil, nil); err != nil {
		t.Fatalf("合法资料不应报错: %v", err)
	}
	if err := validateUserProfile("张三", "a@b.co", str("+86 138 0000 0000"), str("https://x/y.png")); err != nil {
		t.Fatalf("合法电话/头像不应报错: %v", err)
	}
	cases := []struct {
		name, email string
		phone       *string
	}{
		{"", "a@b.co", nil},
		{strings.Repeat("a", 129), "a@b.co", nil},
		{"张三", "", nil},
		{"张三", "not-an-email", nil},
		{"张三", "a@b", nil},
		{"张三", strings.Repeat("a", 251) + "@b.co", nil},
		{"张三", "a@b.co", str("abc")},
	}
	longImage := strings.Repeat("a", 513)
	if err := validateUserProfile("张三", "a@b.co", nil, &longImage); err == nil {
		t.Fatal("超长头像应被拒绝")
	}
	for _, c := range cases {
		if err := validateUserProfile(c.name, c.email, c.phone, nil); err == nil {
			t.Fatalf("应拒绝: name=%q email=%q phone=%v", c.name, c.email, c.phone)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := validatePasswordPolicy("Passw0rd!"); err != nil {
		t.Fatalf("合法密码不应报错: %v", err)
	}
	if err := validatePasswordPolicy("1234567"); err == nil {
		t.Fatal("7 位密码应被拒绝")
	}
	if err := validatePasswordPolicy(strings.Repeat("a", 129)); err == nil {
		t.Fatal("129 位密码应被拒绝")
	}
}
