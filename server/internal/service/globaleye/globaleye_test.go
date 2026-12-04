package globaleye

import "testing"

func TestSignature(t *testing.T) {
	got := Signature("user", "pass", "realm", "random")
	want := "69a6c3b218016aa6b55c25ee7cefb1a5"
	if got != want {
		t.Fatalf("Signature=%s, want %s", got, want)
	}
}

func TestBuildTree(t *testing.T) {
	org := "org-1"
	device := "device-1"
	rows := []NodeRow{
		{Id: "channel-1", ParentId: &device, Name: "通道", Sort: 2, Kind: "channel"},
		{Id: "org-1", Name: "组织", Sort: 0, Kind: "org"},
		{Id: "device-1", ParentId: &org, Name: "设备", Sort: 1, Kind: "device"},
	}
	tree := buildTree(rows)
	if len(tree) != 1 || tree[0].Id != "org-1" || len(tree[0].Children) != 1 {
		t.Fatalf("根节点不正确: %+v", tree)
	}
	deviceNode := tree[0].Children[0]
	if deviceNode.Id != "device-1" || deviceNode.Depth != 1 || len(deviceNode.Children) != 1 {
		t.Fatalf("设备节点不正确: %+v", deviceNode)
	}
	if deviceNode.Children[0].Depth != 2 || deviceNode.Children[0].Id != "channel-1" {
		t.Fatalf("通道节点不正确: %+v", deviceNode.Children[0])
	}
}

func TestBuildTreePromotesOrphan(t *testing.T) {
	missing := "missing"
	rows := []NodeRow{{Id: "channel-1", ParentId: &missing, Name: "孤儿通道", Kind: "channel"}}
	tree := buildTree(rows)
	if len(tree) != 1 || tree[0].Id != "channel-1" || tree[0].Depth != 0 {
		t.Fatalf("孤儿节点应提升为根: %+v", tree)
	}
}
