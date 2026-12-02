/** 系统设置四个模块的出参形状(与旧 tRPC 契约一致)。 */

export type MenuRow = {
	id: string;
	parentId: string | null;
	name: string;
	path: string;
	icon: string | null;
	sort: number;
	visible: number;
	status: number;
	type: number;
	perm: string | null;
	createdAt: string | null;
	updatedAt: string | null;
};

export type MenuMine = { rows: MenuRow[] | null; perms: string[] | null };

export type DepartmentRow = {
	id: string;
	parentId: string | null;
	name: string;
	sort: number;
	status: number;
	remark: string | null;
	createdAt: string | null;
	updatedAt: string | null;
};

export type DepartmentMember = {
	id: string;
	userId: string;
	userName: string;
	userEmail: string;
	roleNames: string[];
};

export type RoleRow = {
	id: string;
	name: string;
	sort: number;
	status: number;
	remark: string | null;
	createdAt: string | null;
	updatedAt: string | null;
	memberCount: number;
};

export type RoleUser = {
	id: string;
	userId: string;
	userName: string;
	userEmail: string;
	departmentNames: string[];
};

export type UserRow = {
	id: string;
	name: string;
	email: string;
	phone: string | null;
	status: number;
	emailVerified: boolean;
	image: string | null;
	createdAt: string | null;
	updatedAt: string | null;
	departmentIds: string[];
	departmentNames: string[];
	roleIds: string[];
	roleNames: string[];
};

export type UserPage = {
	items: UserRow[];
	total: number;
	stats: { total: number; assigned: number };
};

export type UserRoleRef = { roleId: string; roleName: string };

export type ShareLinkRowShape = {
	id: string;
	token: string;
	remark: string;
	allowedPaths: string[];
	expiresAt: string | null;
	status: number;
	createdAt: string | null;
	updatedAt: string | null;
};
