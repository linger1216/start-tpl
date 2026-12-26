package globaleye

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	globaleyesvc "stacktpl/server/internal/service/globaleye"
)

func TestClientErrorMapping(t *testing.T) {
	err := clientError(fmt.Errorf("%w: ghost", globaleyesvc.ErrUnknownAccount))
	if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("未知账户应返回 400 业务码: %v", err)
	}
	err = clientError(errors.New("平台未配置"))
	if gerror.Code(err).Code() != consts.CodeUnavailable.Code() {
		t.Fatalf("其他配置错误应返回不可用业务码: %v", err)
	}
}
