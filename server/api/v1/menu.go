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

type ListMenusReq struct {
	g.Meta `path:"/menus" method:"get" tags:"Menu" summary:"全部菜单"`
}

type ListMenusRes struct {
	Rows []MenuItem `json:"rows"`
}

type CreateMenuReq struct {
	g.Meta   `path:"/menus" method:"post" tags:"Menu" summary:"新增菜单"`
	ParentId *string `json:"parentId"`
	Name     string  `json:"name"`
	Path     string  `json:"path"`
	Icon     *string `json:"icon"`
	Visible  *bool   `json:"visible"`
	Type     *int    `json:"type"`
	Perm     *string `json:"perm"`
}

type MenuRes struct {
	Menu MenuItem `json:"menu"`
}

type UpdateMenuReq struct {
	g.Meta  `path:"/menus/{id}" method:"put" tags:"Menu" summary:"修改菜单"`
	Id      string  `json:"id" in:"path"`
	Name    string  `json:"name"`
	Path    string  `json:"path"`
	Icon    *string `json:"icon"`
	Visible bool    `json:"visible"`
	Type    int     `json:"type"`
	Perm    *string `json:"perm"`
}

type RemoveMenuReq struct {
	g.Meta `path:"/menus/{id}" method:"delete" tags:"Menu" summary:"删除菜单"`
	Id     string `json:"id" in:"path"`
}

type RemoveMenuRes struct{}

type ReorderMenusReq struct {
	g.Meta     `path:"/menus/reorder" method:"post" tags:"Menu" summary:"同级重排"`
	ParentId   *string  `json:"parentId"`
	OrderedIds []string `json:"orderedIds"`
}

type ReorderMenusRes struct {
	Updated int        `json:"updated"`
	Rows    []MenuItem `json:"rows"`
}
