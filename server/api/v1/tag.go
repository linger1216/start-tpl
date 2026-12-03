package v1

import "github.com/gogf/gf/v2/frame/g"

type TagItem struct {
	CommonDto
	ParentId *string `json:"parentId"`
	Label    string  `json:"label"`
	Value    *string `json:"value"`
	Desc     *string `json:"desc"`
	Sort     int     `json:"sort"`
}

type ListTagsReq struct {
	g.Meta `path:"/tags" method:"get" tags:"Tag" summary:"标签列表"`
}

type ListTagsRes struct {
	Rows []TagItem `json:"rows"`
}

type CreateTagReq struct {
	g.Meta   `path:"/tags" method:"post" tags:"Tag" summary:"新建标签维度/标签"`
	ParentId *string `json:"parentId" p:"父节点"`
	Label    string  `json:"label" p:"名称" v:"required|max-length:32"`
	Value    string  `json:"value" p:"取值" v:"max-length:32"`
	Desc     string  `json:"desc" p:"说明" v:"max-length:500"`
}

type CreateTagRes = TagItem

type UpdateTagReq struct {
	g.Meta `path:"/tags/{id}" method:"put" tags:"Tag" summary:"修改标签"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
	Label  string `json:"label" p:"名称" v:"required|max-length:32"`
	Value  string `json:"value" p:"取值" v:"max-length:32"`
	Desc   string `json:"desc" p:"说明" v:"max-length:500"`
}

type UpdateTagRes = TagItem

type RemoveTagReq struct {
	g.Meta `path:"/tags/{id}" method:"delete" tags:"Tag" summary:"删除标签子树"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
}

type RemoveTagRes struct {
	Deleted      int `json:"deleted"`
	RemovedLinks int `json:"removedLinks"`
}

type MoveTagReq struct {
	g.Meta     `path:"/tags/{id}/move" method:"put" tags:"Tag" summary:"移动/排序标签"`
	Id         string   `json:"id" in:"path" p:"ID" v:"required"`
	ParentId   *string  `json:"parentId" p:"父节点"`
	OrderedIds []string `json:"orderedIds" p:"排序ID" v:"required|min-length:1"`
}

type MoveTagRes struct {
	Updated int `json:"updated"`
}
