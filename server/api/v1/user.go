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
	LockedUntil     *string  `json:"lockedUntil"`
}

type UserStats struct {
	Total    int `json:"total"`
	Assigned int `json:"assigned"`
}

type PageUsersReq struct {
	g.Meta   `path:"/users" method:"get" tags:"User" summary:"用户分页"`
	Keyword  string `json:"keyword"`
	Page     int    `json:"page" v:"between:0,100000"`
	PageSize int    `json:"pageSize" v:"between:0,100"`
	Status   *int   `json:"status" p:"状态" v:"in:0,1"`
}

type PageUsersRes struct {
	Rows     []UserItem `json:"rows"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
	Stats    UserStats  `json:"stats"`
}

type AllUsersReq struct {
	g.Meta `path:"/users/all" method:"get" tags:"User" summary:"全部用户"`
}

type ListUsersRes struct {
	Rows []UserItem `json:"rows"`
}

type CreateUserReq struct {
	g.Meta   `path:"/users" method:"post" tags:"User" summary:"新建账号"`
	Name     string `json:"name" p:"姓名" v:"required|max-length:128"`
	Email    string `json:"email" p:"邮箱" v:"required|email|max-length:255"`
	Password string `json:"password" p:"密码" v:"required|min-length:8|max-length:128"`
}

type ImportUsersReq struct {
	g.Meta `path:"/users/import" method:"post" tags:"User" summary:"批量导入账号"`
	Rows   []map[string]string `json:"rows" p:"导入行" v:"required|min-length:1|max-length:500"`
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

type CreateUserRes = UserItem

type UpdateUserReq struct {
	g.Meta        `path:"/users/{id}" method:"patch" tags:"User" summary:"修改账号"`
	Id            string   `json:"id" in:"path" p:"ID" v:"required"`
	Name          string   `json:"name" p:"姓名" v:"required|max-length:128"`
	Email         string   `json:"email" p:"邮箱" v:"required|email|max-length:255"`
	Phone         *string  `json:"phone" p:"电话" v:"max-length:32"`
	Image         *string  `json:"image" p:"头像" v:"max-length:512"`
	Status        *int     `json:"status" p:"状态" v:"in:0,1"`
	EmailVerified *bool    `json:"emailVerified" p:"邮箱已验证"`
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
	Ids    string `json:"ids" in:"query" p:"ID列表" v:"required"`
}

type RemoveUsersRes struct {
	Removed int `json:"removed"`
}

type UserRolesReq struct {
	g.Meta `path:"/users/{id}/roles" method:"get" tags:"User" summary:"用户的直接角色"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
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
	Id       string `json:"id" in:"path" p:"ID" v:"required"`
	Password string `json:"password" p:"新密码" v:"required|min-length:8|max-length:128"`
}

type ResetUserPasswordRes struct {
	Success bool `json:"success"`
}

type IssueUserTokenReq struct {
	g.Meta `path:"/users/{id}/token" method:"post" tags:"User" summary:"签发演示外链 token"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
	Days   *int   `json:"days" p:"有效天数" v:"between:1,3650"`
}

type IssueUserTokenRes struct {
	Token     string  `json:"token"`
	ExpiresAt *string `json:"expiresAt"`
}

type UserSessionItem struct {
	Id          string   `json:"id"`
	Ip          string   `json:"ip"`
	UserAgent   string   `json:"userAgent"`
	CreatedAt   *string  `json:"createdAt"`
	ExpiresAt   *string  `json:"expiresAt"`
	RiskLevel   string   `json:"riskLevel"`
	RiskReasons []string `json:"riskReasons"`
}

type ListUserSessionsReq struct {
	g.Meta `path:"/users/{id}/sessions" method:"get" tags:"User" summary:"用户登录设备"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type ListUserSessionsRes struct {
	Rows []UserSessionItem `json:"rows"`
}

type RevokeUserSessionsReq struct {
	g.Meta `path:"/users/{id}/sessions" method:"delete" tags:"User" summary:"强制下线全部设备"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type RevokeUserSessionsRes struct {
	Removed int `json:"removed"`
}

type RevokeUserSessionReq struct {
	g.Meta    `path:"/users/{id}/sessions/{sessionId}" method:"delete" tags:"User" summary:"强制下线指定设备"`
	Id        string `json:"id" in:"path" p:"用户 ID" v:"required|max-length:36"`
	SessionId string `json:"sessionId" in:"path" p:"会话 ID" v:"required|max-length:36"`
}
type RevokeUserSessionRes struct {
	Success bool `json:"success"`
}

type UnlockUserReq struct {
	g.Meta `path:"/users/{id}/lockout" method:"delete" tags:"User" summary:"解除账号锁定"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type UnlockUserRes struct {
	Success bool `json:"success"`
}
