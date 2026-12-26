package v1

import "github.com/gogf/gf/v2/frame/g"

type MineMenusReq struct {
	g.Meta `path:"/menus/mine" method:"get" tags:"Menu" summary:"当前用户可见菜单与权限码"`
}

type MenuItem struct {
	CommonDto
	ParentId *string `json:"parentId"`
	Name     string  `json:"name"`
	Path     string  `json:"path"`
	Icon     *string `json:"icon"`
	Sort     int     `json:"sort"`
	Visible  int     `json:"visible"`
	Type     int     `json:"type"`
	Perm     *string `json:"perm"`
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
	Name     string  `json:"name" p:"名称" v:"required|max-length:128"`
	Path     string  `json:"path" p:"路径" v:"required|max-length:255"`
	Icon     *string `json:"icon" p:"图标" v:"max-length:128"`
	Visible  *bool   `json:"visible"`
	Type     *int    `json:"type" p:"类型" v:"in:1,2,3"`
	Perm     *string `json:"perm" p:"权限标识" v:"max-length:64"`
}

type MenuRes = MenuItem

type UpdateMenuReq struct {
	g.Meta  `path:"/menus/{id}" method:"put" tags:"Menu" summary:"修改菜单"`
	Id      string  `json:"id" in:"path" p:"ID" v:"required"`
	Name    string  `json:"name" p:"名称" v:"required|max-length:128"`
	Path    string  `json:"path" p:"路径" v:"required|max-length:255"`
	Icon    *string `json:"icon" p:"图标" v:"max-length:128"`
	Visible bool    `json:"visible"`
	Type    int     `json:"type" p:"类型" v:"required|in:1,2,3"`
	Perm    *string `json:"perm" p:"权限标识" v:"max-length:64"`
}

type RemoveMenuReq struct {
	g.Meta `path:"/menus/{id}" method:"delete" tags:"Menu" summary:"删除菜单"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
}

type RemoveMenuRes = RemovedRes

type ReorderMenusReq struct {
	g.Meta     `path:"/menus/order" method:"put" tags:"Menu" summary:"同级重排"`
	ParentId   *string  `json:"parentId"`
	OrderedIds []string `json:"orderedIds" p:"排序ID" v:"required|min-length:1"`
}

type ReorderMenusRes struct {
	Updated int        `json:"updated"`
	Rows    []MenuItem `json:"rows"`
}
