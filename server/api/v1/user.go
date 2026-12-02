package v1

import "github.com/gogf/gf/v2/frame/g"

type UserItem struct {
	Id              string   `json:"id"`
	Name            string   `json:"name"`
	Email           string   `json:"email"`
	Phone           *string  `json:"phone"`
	EmailVerified   bool     `json:"emailVerified"`
	Image           *string  `json:"image"`
	CreatedAt       *string  `json:"createdAt"`
	UpdatedAt       *string  `json:"updatedAt"`
	DepartmentIds   []string `json:"departmentIds"`
	DepartmentNames []string `json:"departmentNames"`
	RoleIds         []string `json:"roleIds"`
	RoleNames       []string `json:"roleNames"`
}

type UserStats struct {
	Total    int `json:"total"`
	Assigned int `json:"assigned"`
}

type PageUsersReq struct {
	g.Meta   `path:"/users/page" method:"get" tags:"User" summary:"用户分页"`
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type PageUsersRes struct {
	Items []UserItem `json:"items"`
	Total int        `json:"total"`
	Stats UserStats  `json:"stats"`
}

type ListUsersReq struct {
	g.Meta `path:"/users" method:"get" tags:"User" summary:"全部用户"`
}

type ListUsersRes struct {
	Rows []UserItem `json:"rows"`
}

type CreateUserReq struct {
	g.Meta   `path:"/users" method:"post" tags:"User" summary:"新建账号"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateUserRes struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UpdateUserReq struct {
	g.Meta        `path:"/users/{id}" method:"put" tags:"User" summary:"修改账号"`
	Id            string   `json:"id" in:"path"`
	Name          string   `json:"name"`
	Email         string   `json:"email"`
	Phone         *string  `json:"phone"`
	Image         *string  `json:"image"`
	EmailVerified bool     `json:"emailVerified"`
	RoleIds       []string `json:"roleIds"`
	DepartmentIds []string `json:"departmentIds"`
}

type UpdateUserRes struct {
	Id            string   `json:"id"`
	Name          string   `json:"name"`
	Email         string   `json:"email"`
	RoleIds       []string `json:"roleIds"`
	DepartmentIds []string `json:"departmentIds"`
}

type RemoveUsersReq struct {
	g.Meta `path:"/users/batch-delete" method:"post" tags:"User" summary:"批量删除账号"`
	Ids    []string `json:"ids"`
}

type RemoveUsersRes struct {
	Removed int `json:"removed"`
}

type UserRolesReq struct {
	g.Meta `path:"/users/{id}/roles" method:"get" tags:"User" summary:"用户的直接角色"`
	Id     string `json:"id" in:"path"`
}

type UserRoleItem struct {
	RoleId   string `json:"roleId"`
	RoleName string `json:"roleName"`
}

type UserRolesRes struct {
	Rows []UserRoleItem `json:"rows"`
}
