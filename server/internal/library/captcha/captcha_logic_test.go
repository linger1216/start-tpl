package captcha

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/wenlng/go-captcha/v2/slide"
)

// seedCaptchaEntry 写入一条可控目标坐标的验证码缓存，并在测试结束时清理。
func seedCaptchaEntry(t *testing.T, id string, expires time.Time, block *slide.Block) {
	t.Helper()
	mu.Lock()
	entries[id] = entry{block: block, expires: expires}
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		delete(entries, id)
		mu.Unlock()
	})
}

// 验证码过期后即使坐标正确也应校验失败，并删除缓存条目。
func TestVerifyAndConsumeRejectsExpiredCaptcha(t *testing.T) {
	block := &slide.Block{X: 100, Y: 90}
	seedCaptchaEntry(t, "expired-consume", time.Now().Add(-time.Second), block)
	if VerifyAndConsume("expired-consume", 100, 90) {
		t.Fatal("过期验证码不应通过")
	}
	mu.Lock()
	_, exists := entries["expired-consume"]
	mu.Unlock()
	if exists {
		t.Fatal("过期验证码应被删除")
	}
}

// 坐标错误时验证码应被消费，后续正确坐标也不能通过。
func TestVerifyAndConsumeConsumesWrongCoordinates(t *testing.T) {
	id := "wrong-consume"
	seedCaptchaEntry(t, id, time.Now().Add(time.Minute), &slide.Block{X: 100, Y: 90})
	if VerifyAndConsume(id, 999, 999) {
		t.Fatal("错误坐标不应通过")
	}
	if VerifyAndConsume(id, 100, 90) {
		t.Fatal("验证码无论对错都应一次性消费")
	}
}

// 带凭证的验证应在过期、坐标错误时失败，成功时签发一次性凭证。
func TestVerifyAndIssueProofLifecycle(t *testing.T) {
	seedCaptchaEntry(t, "expired-proof", time.Now().Add(-time.Second), &slide.Block{X: 50, Y: 50})
	if _, ok := VerifyAndIssueProof("expired-proof", 50, 50); ok {
		t.Fatal("过期验证码不应签发凭证")
	}
	seedCaptchaEntry(t, "wrong-proof", time.Now().Add(time.Minute), &slide.Block{X: 50, Y: 50})
	if _, ok := VerifyAndIssueProof("wrong-proof", 500, 50); ok {
		t.Fatal("错误坐标不应签发凭证")
	}
	if _, ok := VerifyAndIssueProof("wrong-proof", 50, 50); ok {
		t.Fatal("失败校验后验证码应已被消费")
	}
	seedCaptchaEntry(t, "ok-proof", time.Now().Add(time.Minute), &slide.Block{X: 50, Y: 50})
	proof, ok := VerifyAndIssueProof("ok-proof", 50, 50)
	if !ok || proof == "" {
		t.Fatal("正确坐标应签发凭证")
	}
	if !ConsumeProof(proof) {
		t.Fatal("新凭证应可消费")
	}
	if ConsumeProof(proof) {
		t.Fatal("凭证只能消费一次")
	}
}

// 空凭证、过期凭证与重复消费的凭证都应被 ConsumeProof 拒绝。
func TestConsumeProofRejectsBlankExpiredAndReused(t *testing.T) {
	if ConsumeProof("") {
		t.Fatal("空凭证不应通过")
	}
	mu.Lock()
	proofs["expired-proof-token"] = time.Now().Add(-time.Second)
	proofs["valid-proof-token"] = time.Now().Add(time.Minute)
	mu.Unlock()
	if ConsumeProof("expired-proof-token") {
		t.Fatal("过期凭证不应通过")
	}
	t.Cleanup(func() {
		mu.Lock()
		delete(proofs, "expired-proof-token")
		delete(proofs, "valid-proof-token")
		mu.Unlock()
	})
	if !ConsumeProof("valid-proof-token") {
		t.Fatal("有效凭证应通过")
	}
	if ConsumeProof("valid-proof-token") {
		t.Fatal("有效凭证只能消费一次")
	}
}

// 清理过期缓存时只删除已过期条目，保留仍有效的验证码。
func TestPurgeExpiredEntriesKeepsValid(t *testing.T) {
	t.Cleanup(func() {
		mu.Lock()
		delete(entries, "purge-expired")
		delete(entries, "purge-valid")
		mu.Unlock()
	})
	mu.Lock()
	entries["purge-expired"] = entry{block: &slide.Block{}, expires: time.Now().Add(-time.Second)}
	entries["purge-valid"] = entry{block: &slide.Block{}, expires: time.Now().Add(time.Minute)}
	purgeExpiredEntries()
	_, expiredExists := entries["purge-expired"]
	_, validExists := entries["purge-valid"]
	mu.Unlock()
	if expiredExists || !validExists {
		t.Fatalf("清理结果不正确: expired=%v valid=%v", expiredExists, validExists)
	}
}

// 随机验证码标识应为 32 位十六进制且每次不同。
func TestRandomEntryIDFormat(t *testing.T) {
	first, err := randomEntryID()
	if err != nil {
		t.Fatalf("randomEntryID: %v", err)
	}
	second, err := randomEntryID()
	if err != nil {
		t.Fatalf("randomEntryID: %v", err)
	}
	if len(first) != 32 || first == second {
		t.Fatalf("随机标识格式不正确: %q %q", first, second)
	}
	if _, err = hex.DecodeString(first); err != nil {
		t.Fatalf("随机标识不是十六进制: %v", err)
	}
}
