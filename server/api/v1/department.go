package v1

import "github.com/gogf/gf/v2/frame/g"

type DepartmentItem struct {
	Id         string  `json:"id"`
	ParentId   *string `json:"parentId"`
	Name       string  `json:"name"`
	Sort       int     `json:"sort"`
	Status     int     `json:"status"`
	Remark     *string `json:"remark"`
	CreateTime *string `json:"createTime"`
	UpdateTime *string `json:"updateTime"`
}

type ListDepartmentsReq struct {
	g.Meta `path:"/departments" method:"get" tags:"Department" summary:"全部部门"`
}

type ListDepartmentsRes struct {
	Rows []DepartmentItem `json:"rows"`
}

type CreateDepartmentReq struct {
	g.Meta   `path:"/departments" method:"post" tags:"Department" summary:"新增部门"`
	ParentId *string `json:"parentId"`
	Name     string  `json:"name"`
	Remark   *string `json:"remark"`
}

type DepartmentRes struct {
	Department DepartmentItem `json:"department"`
}

type UpdateDepartmentReq struct {
	g.Meta   `path:"/departments/{id}" method:"put" tags:"Department" summary:"修改部门"`
	Id       string  `json:"id" in:"path"`
	ParentId *string `json:"parentId"`
	Name     string  `json:"name"`
	Status   bool    `json:"status"`
	Remark   *string `json:"remark"`
}

type RemoveDepartmentReq struct {
	g.Meta `path:"/departments/{id}" method:"delete" tags:"Department" summary:"删除部门"`
	Id     string `json:"id" in:"path"`
}

type ReorderDepartmentsReq struct {
	g.Meta     `path:"/departments/reorder" method:"post" tags:"Department" summary:"同级重排"`
	ParentId   *string  `json:"parentId"`
	OrderedIds []string `json:"orderedIds"`
}

type ReorderDepartmentsRes struct {
	Updated int `json:"updated"`
}

type DepartmentMembersReq struct {
	g.Meta `path:"/departments/{id}/members" method:"get" tags:"Department" summary:"部门成员"`
	Id     string `json:"id" in:"path"`
}

type DepartmentMember struct {
	Id        string   `json:"id"`
	UserId    string   `json:"userId"`
	UserName  string   `json:"userName"`
	UserEmail string   `json:"userEmail"`
	RoleNames []string `json:"roleNames"`
}

type DepartmentMembersRes struct {
	Rows []DepartmentMember `json:"rows"`
}

type AddDepartmentMemberReq struct {
	g.Meta `path:"/departments/{id}/members" method:"post" tags:"Department" summary:"加入部门"`
	Id     string `json:"id" in:"path"`
	UserId string `json:"userId"`
}

type RemoveDepartmentMemberReq struct {
	g.Meta `path:"/departments/{id}/members/{userId}" method:"delete" tags:"Department" summary:"移出部门"`
	Id     string `json:"id" in:"path"`
	UserId string `json:"userId" in:"path"`
}

type SuccessRes struct {
	Success bool `json:"success"`
}
