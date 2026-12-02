package password

import "testing"

// 由 @better-auth/utils 1.0 的 hashPassword 生成,用于证明旧库密码可直接校验。
const (
	betterAuthHash = "f0c42af4f7256d086a79bb744a8bc6e5:55e2d011e8f5b44f99024343a959608f8777c1034cfd94e5e886d57ff4cafab2dbbbbf2ddf31e5dadb06e36443cf9fc3786980a2b695dd2eb058726a9306f937"
	betterAuthPass = "Passw0rd!测试"

	fullWidthHash = "08a3e91c785da64ea6a06f388efc7350:ceea020dad4b2a0acee8c4596da6dd68b2fcb01a78327efa6d5144d57b4be4328627b24c7bcba9a8bc7066416fab216b8ea9bbde8544a43cdd5d8b1d8af29917"
)

func TestVerifyBetterAuthHash(t *testing.T) {
	ok, err := Verify(betterAuthHash, betterAuthPass)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !ok {
		t.Fatal("旧库哈希校验失败")
	}
	if ok, _ := Verify(betterAuthHash, "wrong-password"); ok {
		t.Fatal("错误密码不应通过")
	}
}

func TestVerifyNormalizesNFKC(t *testing.T) {
	// 旧哈希来自全角密码;NFKC 后应与 ASCII "fullwidth123" 等价。
	ok, err := Verify(fullWidthHash, "fullwidth123")
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !ok {
		t.Fatal("NFKC 归一后应校验通过")
	}
}

func TestHashRoundTrip(t *testing.T) {
	hash, err := Hash("新密码!123")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	ok, err := Verify(hash, "新密码!123")
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !ok {
		t.Fatal("新哈希应可校验")
	}
}

func TestVerifyRejectsMalformed(t *testing.T) {
	for _, hash := range []string{"", "no-colon", ":abc", "abc:", "abc:zz"} {
		if _, err := Verify(hash, "x"); err == nil {
			t.Fatalf("格式 %q 应报错", hash)
		}
	}
}
