package globaleye

import (
	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	globaleyesvc "stacktpl/server/internal/service/globaleye"
)

func toGlobalEyeNodes(rows []*globaleyesvc.TreeNode) ([]*v1.GlobalEyeNode, error) {
	items := make([]*v1.GlobalEyeNode, 0, len(rows))
	for _, row := range rows {
		item, err := toGlobalEyeNode(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// toGlobalEyeNode 手写:gconv 会把 nil 子节点物化成零值,且递归/嵌入字段契约不如显式稳定。
func toGlobalEyeNode(row *globaleyesvc.TreeNode) (*v1.GlobalEyeNode, error) {
	if row == nil {
		return nil, nil
	}
	children, err := toGlobalEyeNodes(row.Children)
	if err != nil {
		return nil, err
	}
	return &v1.GlobalEyeNode{
		Id: row.Id, ParentId: row.ParentId, Name: row.Name, Sort: row.Sort, Kind: row.Kind,
		Online: row.Online, Raw: row.Raw, Depth: row.Depth, Children: children,
	}, nil
}

func toGlobalEyeStream(row *globaleyesvc.StreamResult) (*v1.GlobalEyeStream, error) {
	return convert.MapStructPtr[v1.GlobalEyeStream](row)
}
