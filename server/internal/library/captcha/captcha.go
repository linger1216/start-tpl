// Package captcha 封装 base64Captcha 的数字题,并读取参数开关。
package captcha

import (
	"context"
	"strings"

	"github.com/mojocn/base64Captcha"

	"stacktpl/server/internal/dao"
)

// ParaKey 是登录验证码开关的参数名;缺省视为开启。
const ParaKey = "login.captcha_enabled"

// Enabled 读取 login.captcha_enabled;参数缺失或读取失败时按开启处理。
func Enabled(ctx context.Context) bool {
	cols := dao.SysPara.Columns()
	value, err := dao.SysPara.Ctx(ctx).
		Where(cols.ParaKey, ParaKey).
		Where(cols.Status, 1).
		Value(cols.ParaValue)
	if err != nil || value.IsNil() || value.String() == "" {
		return true
	}
	switch strings.ToLower(value.String()) {
	case "false", "0":
		return false
	default:
		return true
	}
}

// Generate 生成一张数字题,返回 captchaId 与 base64 图片。
func Generate() (id, image string, err error) {
	driver := base64Captcha.NewDriverMath(
		48, 120, 2,
		base64Captcha.OptionShowSineLine,
		nil, nil, nil,
	)
	id, image, _, err = base64Captcha.NewCaptcha(driver, base64Captcha.DefaultMemStore).Generate()
	return
}

// Verify 校验答案;无论对错都会消费该题。
func Verify(id, answer string) bool {
	if id == "" || answer == "" {
		return false
	}
	return base64Captcha.DefaultMemStore.Verify(id, answer, true)
}
