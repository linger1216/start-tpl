package health

import (
	"context"
	"testing"

	"stacktpl/server/api/v1"
)

func TestHealthProbeReturnsOK(t *testing.T) {
	res, err := New().Health(context.Background(), &v1.HealthReq{})
	if err != nil {
		t.Fatalf("存活探针不应报错: %v", err)
	}
	if res == nil || res.Status != "ok" {
		t.Fatalf("存活探针应返回 ok: %+v", res)
	}
}
