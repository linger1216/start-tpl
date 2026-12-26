package v1

import "github.com/gogf/gf/v2/frame/g"

type DepartmentItem struct {
	CommonDto
	ParentId *string `json:"parentId"`
	Name     string  `json:"name"`
	Sort     int     `json:"sort"`
	Remark   *string `json:"remark"`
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
	Name     string  `json:"name" p:"名称" v:"required|max-length:64"`
	Remark   *string `json:"remark" p:"备注" v:"max-length:255"`
}

type DepartmentRes = DepartmentItem

type UpdateDepartmentReq struct {
	g.Meta   `path:"/departments/{id}" method:"put" tags:"Department" summary:"修改部门"`
	Id       string  `json:"id" in:"path" p:"ID" v:"required"`
	ParentId *string `json:"parentId"`
	Name     string  `json:"name" p:"名称" v:"required|max-length:64"`
	Status   int     `json:"status" p:"状态" v:"in:0,1"`
	Remark   *string `json:"remark" p:"备注" v:"max-length:255"`
}

type RemoveDepartmentReq struct {
	g.Meta `path:"/departments/{id}" method:"delete" tags:"Department" summary:"删除部门"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
}

type ReorderDepartmentsReq struct {
	g.Meta     `path:"/departments/order" method:"put" tags:"Department" summary:"同级重排"`
	ParentId   *string  `json:"parentId"`
	OrderedIds []string `json:"orderedIds" p:"排序ID" v:"required|min-length:1"`
}

type ReorderDepartmentsRes struct {
	Updated int `json:"updated"`
}

type DepartmentMembersReq struct {
	g.Meta `path:"/departments/{id}/members" method:"get" tags:"Department" summary:"部门成员"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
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
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
	UserId string `json:"userId" p:"用户ID" v:"required"`
}

type RemoveDepartmentMemberReq struct {
	g.Meta `path:"/departments/{id}/members/{userId}" method:"delete" tags:"Department" summary:"移出部门"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
	UserId string `json:"userId" in:"path" p:"用户ID" v:"required"`
}

type SuccessRes struct {
	Success bool `json:"success"`
}
