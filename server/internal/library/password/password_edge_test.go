package password

import (
	"encoding/hex"
	"strings"
	"testing"
)

// 同一密码两次哈希应使用不同盐，且产出的 salt:key 结构可解码。
func TestHashSaltsEveryPassword(t *testing.T) {
	first, err := Hash("SamePass!123")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	second, err := Hash("SamePass!123")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if first == second {
		t.Fatal("同一密码两次哈希不应相同")
	}
	for _, value := range []string{first, second} {
		ok, err := Verify(value, "SamePass!123")
		if err != nil || !ok {
			t.Fatalf("新哈希应校验通过: ok=%v err=%v", ok, err)
		}
		saltHex, keyHex, found := strings.Cut(value, ":")
		if !found || len(saltHex) != 32 || len(keyHex) != 128 {
			t.Fatalf("哈希格式不正确: %q", value)
		}
		if _, err = hex.DecodeString(saltHex); err != nil {
			t.Fatalf("盐不是十六进制: %v", err)
		}
		if _, err = hex.DecodeString(keyHex); err != nil {
			t.Fatalf("密钥不是十六进制: %v", err)
		}
	}
}

// 校验错误密码与空密码应返回 false 且不报错。
func TestVerifyRejectsWrongPassword(t *testing.T) {
	hash, err := Hash("Passw0rd!123")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	for _, plain := range []string{"passw0rd!123", "Passw0rd!123 ", ""} {
		ok, err := Verify(hash, plain)
		if err != nil || ok {
			t.Fatalf("错误密码 %q 应校验失败: ok=%v err=%v", plain, ok, err)
		}
	}
}

// 全角与半角密码经 NFKC 归一后，新哈希与校验应互相等价。
func TestHashAndVerifyNormalizeFullWidth(t *testing.T) {
	fullWidth := "ｆｕｌｌｗｉｄｔｈ１２３"
	fullHash, err := Hash(fullWidth)
	if err != nil {
		t.Fatalf("Hash 全角: %v", err)
	}
	if ok, err := Verify(fullHash, "fullwidth123"); err != nil || !ok {
		t.Fatalf("全角哈希应通过半角密码校验: ok=%v err=%v", ok, err)
	}
	asciiHash, err := Hash("fullwidth123")
	if err != nil {
		t.Fatalf("Hash 半角: %v", err)
	}
	if ok, err := Verify(asciiHash, fullWidth); err != nil || !ok {
		t.Fatalf("半角哈希应通过全角密码校验: ok=%v err=%v", ok, err)
	}
}

// 密钥段为奇数长度或含非十六进制字符时应返回格式错误。
func TestVerifyRejectsMalformedKeyHex(t *testing.T) {
	for _, hash := range []string{"abcd:abc", "abcd:0g", "abcd:000", "nothex:zz"} {
		if _, err := Verify(hash, "x"); err == nil {
			t.Fatalf("哈希 %q 应报错", hash)
		}
	}
}
