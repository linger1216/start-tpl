package auth

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/do"
)

// UpdateProfileAvatar 更新当前用户头像地址；空字符串表示恢复首字头像。
func UpdateProfileAvatar(ctx context.Context, token, image string) error {
	identity, err := CurrentIdentity(ctx, token)
	if err != nil {
		return err
	}
	image = strings.TrimSpace(image)
	if utf8.RuneCountInString(image) > 512 {
		return gerror.NewCode(consts.CodeBadRequest, "头像地址不能超过 512 个字符")
	}
	if image != "" && !strings.HasPrefix(image, "http://") && !strings.HasPrefix(image, "https://") && !strings.HasPrefix(image, "/") {
		return gerror.NewCode(consts.CodeBadRequest, "头像地址格式不正确")
	}
	_, err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, identity.ID).
		Data(do.SysUser{Image: image, UpdatedBy: convert.NullableActor(identity.ID)}).
		Update()
	return err
}
