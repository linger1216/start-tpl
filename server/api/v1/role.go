package v1

import "github.com/gogf/gf/v2/frame/g"

type RoleItem struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Sort        int     `json:"sort"`
	Status      int     `json:"status"`
	Remark      *string `json:"remark"`
	CreateTime  *string `json:"createTime"`
	UpdateTime  *string `json:"updateTime"`
	MemberCount int     `json:"memberCount"`
}

type ListRolesReq struct {
	g.Meta `path:"/roles" method:"get" tags:"Role" summary:"全部角色"`
}

type ListRolesRes struct {
	Rows []RoleItem `json:"rows"`
}

type CreateRoleReq struct {
	g.Meta `path:"/roles" method:"post" tags:"Role" summary:"新增角色"`
	Name   string  `json:"name"`
	Sort   *int    `json:"sort"`
	Remark *string `json:"remark"`
}

type RoleRes struct {
	Role RoleItem `json:"role"`
}

type UpdateRoleReq struct {
	g.Meta `path:"/roles/{id}" method:"put" tags:"Role" summary:"修改角色"`
	Id     string  `json:"id" in:"path"`
	Name   string  `json:"name"`
	Sort   *int    `json:"sort"`
	Status bool    `json:"status"`
	Remark *string `json:"remark"`
}

type RemoveRolesReq struct {
	g.Meta `path:"/roles/batch-delete" method:"post" tags:"Role" summary:"批量删除角色"`
	Ids    []string `json:"ids"`
}

type RemoveRolesRes struct {
	Removed int `json:"removed"`
}

type RoleUsersReq struct {
	g.Meta `path:"/roles/{id}/users" method:"get" tags:"Role" summary:"角色成员"`
	Id     string `json:"id" in:"path"`
}

type RoleUserItem struct {
	Id              string   `json:"id"`
	UserId          string   `json:"userId"`
	UserName        string   `json:"userName"`
	UserEmail       string   `json:"userEmail"`
	DepartmentNames []string `json:"departmentNames"`
}

type RoleUsersRes struct {
	Rows []RoleUserItem `json:"rows"`
}

type AddRoleUserReq struct {
	g.Meta `path:"/roles/{id}/users" method:"post" tags:"Role" summary:"加入角色"`
	Id     string `json:"id" in:"path"`
	UserId string `json:"userId"`
}

type RemoveRoleUserReq struct {
	g.Meta `path:"/roles/{id}/users/{userId}" method:"delete" tags:"Role" summary:"移出角色"`
	Id     string `json:"id" in:"path"`
	UserId string `json:"userId" in:"path"`
}

type RoleMenuIdsReq struct {
	g.Meta `path:"/roles/{id}/menu-ids" method:"get" tags:"Role" summary:"角色已授权菜单"`
	Id     string `json:"id" in:"path"`
}

type RoleMenuIdsRes struct {
	Ids []string `json:"ids"`
}

type SetRoleMenusReq struct {
	g.Meta  `path:"/roles/{id}/menus" method:"put" tags:"Role" summary:"全量替换菜单授权"`
	Id      string   `json:"id" in:"path"`
	MenuIds []string `json:"menuIds"`
}

type SetRoleMenusRes struct {
	Count int `json:"count"`
}
