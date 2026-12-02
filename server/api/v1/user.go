package v1

import "github.com/gogf/gf/v2/frame/g"

type UserItem struct {
	CommonDto
	Name            string   `json:"name"`
	Email           string   `json:"email"`
	Phone           *string  `json:"phone"`
	EmailVerified   bool     `json:"emailVerified"`
	Image           *string  `json:"image"`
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
	g.Meta   `path:"/users" method:"get" tags:"User" summary:"用户分页"`
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Status   *int   `json:"status"`
}

type PageUsersRes struct {
	Items []UserItem `json:"items"`
	Total int        `json:"total"`
	Stats UserStats  `json:"stats"`
}

type AllUsersReq struct {
	g.Meta `path:"/users/all" method:"get" tags:"User" summary:"全部用户"`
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

type ImportUsersReq struct {
	g.Meta `path:"/users/import" method:"post" tags:"User" summary:"批量导入账号"`
	Rows   []map[string]string `json:"rows"`
}

type ImportFeedback struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

type ImportUsersRes struct {
	Total      int              `json:"total"`
	Created    int              `json:"created"`
	Errors     []ImportFeedback `json:"errors"`
	Duplicates []ImportFeedback `json:"duplicates"`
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
	Status        *int     `json:"status"`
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
	g.Meta `path:"/users" method:"delete" tags:"User" summary:"批量删除账号"`
	Ids    string `json:"ids" in:"query"`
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

type ResetUserPasswordReq struct {
	g.Meta   `path:"/users/{id}/password" method:"put" tags:"User" summary:"重置用户密码"`
	Id       string `json:"id" in:"path"`
	Password string `json:"password"`
}

type ResetUserPasswordRes struct {
	Success bool `json:"success"`
}
