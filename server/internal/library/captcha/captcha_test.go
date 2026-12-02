package captcha

import "testing"

func TestSlideGenerateAndVerifyOnce(t *testing.T) {
	info, err := Generate()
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

	if !Verify(info.ID, block.X, block.Y) {
		t.Fatal("正确坐标应通过")
	}
	if Verify(info.ID, block.X, block.Y) {
		t.Fatal("验证码只能消费一次")
	}
	if Verify("not-exists", 0, 0) {
		t.Fatal("不存在的 id 不应通过")
	}
}
