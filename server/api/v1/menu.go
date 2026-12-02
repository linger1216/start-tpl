package v1

import "github.com/gogf/gf/v2/frame/g"

type MineMenusReq struct {
	g.Meta `path:"/menus/mine" method:"get" tags:"Menu" summary:"当前用户可见菜单与权限码"`
}

type MenuItem struct {
	Id         string  `json:"id"`
	ParentId   *string `json:"parentId"`
	Name       string  `json:"name"`
	Path       string  `json:"path"`
	Icon       *string `json:"icon"`
	Sort       int     `json:"sort"`
	Visible    int     `json:"visible"`
	Type       int     `json:"type"`
	Perm       *string `json:"perm"`
	CreateTime *string `json:"createTime"`
	UpdateTime *string `json:"updateTime"`
}

type MineMenusRes struct {
	Rows  []MenuItem `json:"rows"`
	Perms []string   `json:"perms"`
}
