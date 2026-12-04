package convert_test

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/convert"
)

type mappingSource struct {
	Id      string       `json:"id"`
	Name    string       `json:"name"`
	Nested  *mappingLeaf `json:"nested"`
	Tags    []string     `json:"tags"`
	Created *gtime.Time  `json:"createdAt"`
}

type mappingLeaf struct {
	Value string `json:"value"`
}

type mappingTarget struct {
	Id      string       `json:"id"`
	Name    string       `json:"name"`
	Nested  *mappingLeaf `json:"nested"`
	Tags    []string     `json:"tags"`
	Created *gtime.Time  `json:"createdAt"`
}

func TestMapStructAndSlice(t *testing.T) {
	now := gtime.Now()
	src := mappingSource{
		Id: "id-1", Name: "名称", Nested: &mappingLeaf{Value: "leaf"},
		Tags: []string{"a", "b"}, Created: now,
	}
	dst, err := convert.MapStruct[mappingTarget](src)
	if err != nil {
		t.Fatalf("MapStruct: %v", err)
	}
	if dst.Id != src.Id || dst.Name != src.Name || dst.Nested == nil || dst.Nested.Value != "leaf" ||
		len(dst.Tags) != 2 || dst.Created == nil {
		t.Fatalf("映射结果不正确: %+v", dst)
	}
	items, err := convert.MapStructs[mappingTarget]([]mappingSource{src})
	if err != nil || len(items) != 1 || items[0].Id != src.Id {
		t.Fatalf("MapStructs: %+v %v", items, err)
	}
	empty, err := convert.MapStructs[mappingTarget]([]mappingSource{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("空切片应保持非 nil 空切片: %#v %v", empty, err)
	}
}

func TestMapStructPtr(t *testing.T) {
	if dst, err := convert.MapStructPtr[mappingTarget](nil); err != nil || dst != nil {
		t.Fatalf("nil 指针: %+v %v", dst, err)
	}
	src := &mappingSource{Id: "id", Name: "name"}
	dst, err := convert.MapStructPtr[mappingTarget](src)
	if err != nil || dst == nil || dst.Id != "id" {
		t.Fatalf("指针映射: %+v %v", dst, err)
	}
}

func TestMapStructTimeToString(t *testing.T) {
	type src struct {
		CreatedAt *gtime.Time `json:"createdAt"`
	}
	type dst struct {
		CreatedAt *string `json:"createdAt"`
	}
	at := gtime.NewFromTime(gtime.Now().Time)
	got, err := convert.MapStruct[dst](src{CreatedAt: at})
	if err != nil || got.CreatedAt == nil {
		t.Fatalf("时间转字符串: %+v %v", got, err)
	}
}
