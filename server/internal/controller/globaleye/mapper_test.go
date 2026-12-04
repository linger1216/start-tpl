package globaleye

import (
	"reflect"
	"testing"

	globaleyesvc "stacktpl/server/internal/service/globaleye"
)

func TestGlobalEyeMappers(t *testing.T) {
	parent := "org-1"
	child := &globaleyesvc.TreeNode{NodeRow: globaleyesvc.NodeRow{
		Id: "dev-1", ParentId: &parent, Name: "设备", Sort: 1, Kind: "device",
	}, Depth: 1, Children: []*globaleyesvc.TreeNode{}}
	root := &globaleyesvc.TreeNode{NodeRow: globaleyesvc.NodeRow{
		Id: "org-1", Name: "组织", Sort: 0, Kind: "org", Raw: map[string]any{"id": "org-1"},
	}, Depth: 0, Children: []*globaleyesvc.TreeNode{child}}
	got, err := toGlobalEyeNodes([]*globaleyesvc.TreeNode{root, nil})
	if err != nil || len(got) != 2 || got[1] != nil {
		t.Fatalf("toGlobalEyeNodes: %+v %v", got, err)
	}
	if got[0].Id != "org-1" || len(got[0].Children) != 1 || got[0].Children[0].Id != "dev-1" || got[0].Children[0].Depth != 1 {
		t.Fatalf("树映射不正确: %+v", got[0])
	}
	if !reflect.DeepEqual(got[0].Raw, map[string]any{"id": "org-1"}) {
		t.Fatalf("raw 未保留: %+v", got[0].Raw)
	}
	stream, err := toGlobalEyeStream(&globaleyesvc.StreamResult{URL: "http://media/x.m3u8"})
	if err != nil || stream == nil || stream.URL != "http://media/x.m3u8" {
		t.Fatalf("toGlobalEyeStream: %+v %v", stream, err)
	}
}
