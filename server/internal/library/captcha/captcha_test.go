package captcha

import "testing"

func TestSlideGenerateAndVerifyOnce(t *testing.T) {
	info, err := GenerateChallenge()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if info.ID == "" || info.Image == "" || info.Thumb == "" {
		t.Fatal("验证码数据不完整")
	}
	if info.ThumbWidth <= 0 || info.ThumbHeight <= 0 {
		t.Fatal("滑块尺寸无效")
	}

	mu.Lock()
	block := entries[info.ID].block
	mu.Unlock()
	if block == nil {
		t.Fatal("目标坐标未缓存")
	}

	if !VerifyAndConsume(info.ID, block.X, block.Y) {
		t.Fatal("正确坐标应通过")
	}
	if VerifyAndConsume(info.ID, block.X, block.Y) {
		t.Fatal("验证码只能消费一次")
	}
	if VerifyAndConsume("not-exists", 0, 0) {
		t.Fatal("不存在的 id 不应通过")
	}
}

func TestVerifyAndIssueProof(t *testing.T) {
	wrong, err := GenerateChallenge()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	mu.Lock()
	wrongBlock := entries[wrong.ID].block
	mu.Unlock()
	if _, ok := VerifyAndIssueProof(wrong.ID, wrongBlock.X+100, wrongBlock.Y); ok {
		t.Fatal("错误坐标不应通过")
	}
	if _, ok := VerifyAndIssueProof(wrong.ID, wrongBlock.X, wrongBlock.Y); ok {
		t.Fatal("验证码只能校验一次")
	}

	info, err := GenerateChallenge()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	mu.Lock()
	block := entries[info.ID].block
	mu.Unlock()
	proof, ok := VerifyAndIssueProof(info.ID, block.X, block.Y)
	if !ok || proof == "" {
		t.Fatal("正确坐标应签发凭证")
	}
	if !ConsumeProof(proof) {
		t.Fatal("凭证应可消费")
	}
	if ConsumeProof(proof) {
		t.Fatal("凭证只能消费一次")
	}
}
