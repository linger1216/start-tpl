/**
 * 过渡期的数据访问层:保留原 `trpc.<module>.<proc>.queryOptions()` 的调用形状,
 * 实际发 REST 请求。模块迁移完成后可逐步替换为显式 hooks。
 */
import { mutationOptions, queryOptions, type UseMutationOptions } from "@tanstack/react-query";
import { apiRequest } from "./client";
import type {
	DepartmentMember,
	DepartmentRow,
	MenuMine,
	MenuRow,
	RoleRow,
	RoleUser,
	ShareLinkRowShape,
	UserPage,
	UserRoleRef,
	UserRow,
} from "./types";

const query = <T>(queryKey: unknown[], queryFn: () => Promise<T>) => queryOptions({ queryKey, queryFn });
const mutation =
	<TInput, TResult>(mutationFn: (input: TInput) => Promise<TResult>) =>
	(options?: Omit<UseMutationOptions<TResult, Error, TInput>, "mutationFn">) =>
		mutationOptions<TResult, Error, TInput>({ mutationFn, ...options });
const filter = (module: string) => ({ queryKey: [module] });

export const apiTables = {
	menu: {
		pathFilter: () => filter("menu"),
		list: {
			queryOptions: () =>
				query<MenuRow[]>(["menu", "list"], async () => (await apiRequest<{ rows: MenuRow[] }>("GET", "/menus")).rows),
		},
		mine: {
			queryOptions: () =>
				query<MenuMine>(["menu", "mine"], async () => {
					return apiRequest<MenuMine>("GET", "/menus/mine");
				}),
		},
		create: {
			mutationOptions: mutation(async (input: Record<string, unknown>) =>
				apiRequest<MenuRow>("POST", "/menus", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return apiRequest<MenuRow>("PUT", `/menus/${id}`, { body });
			}),
		},
		remove: { mutationOptions: mutation((input: { id: string }) => apiRequest("DELETE", `/menus/${input.id}`)) },
		reorder: {
			mutationOptions: mutation((input: { parentId: string | null; orderedIds: string[] }) =>
				apiRequest<{ updated: number; rows: MenuRow[] }>("PUT", "/menus/order", { body: input }),
			),
		},
	},
	department: {
		pathFilter: () => filter("department"),
		tree: {
			queryOptions: () =>
				query<DepartmentRow[]>(
					["department", "tree"],
					async () => (await apiRequest<{ rows: DepartmentRow[] }>("GET", "/departments")).rows,
				),
		},
		members: {
			queryOptions: (input: { departmentId: string }) =>
				query<DepartmentMember[]>(
					["department", "members", input.departmentId],
					async () =>
						(await apiRequest<{ rows: DepartmentMember[] }>("GET", `/departments/${input.departmentId}/members`)).rows,
				),
		},
		create: {
			mutationOptions: mutation(async (input: Record<string, unknown>) =>
				apiRequest<DepartmentRow>("POST", "/departments", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return apiRequest<DepartmentRow>("PUT", `/departments/${id}`, { body });
			}),
		},
		remove: { mutationOptions: mutation((input: { id: string }) => apiRequest("DELETE", `/departments/${input.id}`)) },
		reorder: {
			mutationOptions: mutation((input: { parentId: string | null; orderedIds: string[] }) =>
				apiRequest("PUT", "/departments/order", { body: input }),
			),
		},
		addMember: {
			mutationOptions: mutation((input: { departmentId: string; userId: string }) =>
				apiRequest("POST", `/departments/${input.departmentId}/members`, { body: { userId: input.userId } }),
			),
		},
		removeMember: {
			mutationOptions: mutation((input: { departmentId: string; userId: string }) =>
				apiRequest("DELETE", `/departments/${input.departmentId}/members/${input.userId}`),
			),
		},
	},
	role: {
		pathFilter: () => filter("role"),
		list: {
			queryOptions: () =>
				query<RoleRow[]>(["role", "list"], async () => (await apiRequest<{ rows: RoleRow[] }>("GET", "/roles")).rows),
		},
		create: {
			mutationOptions: mutation(async (input: Record<string, unknown>) =>
				apiRequest<RoleRow>("POST", "/roles", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return apiRequest<RoleRow>("PUT", `/roles/${id}`, { body });
			}),
		},
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ removed: number }>("DELETE", "/roles", { query: { ids: input.ids.join(",") } }),
			),
		},
		users: {
			queryOptions: (input: { roleId: string }) =>
				query<RoleUser[]>(
					["role", "users", input.roleId],
					async () => (await apiRequest<{ rows: RoleUser[] }>("GET", `/roles/${input.roleId}/users`)).rows,
				),
		},
		addUser: {
			mutationOptions: mutation((input: { roleId: string; userId: string }) =>
				apiRequest("POST", `/roles/${input.roleId}/users`, { body: { userId: input.userId } }),
			),
		},
		removeUser: {
			mutationOptions: mutation((input: { roleId: string; userId: string }) =>
				apiRequest("DELETE", `/roles/${input.roleId}/users/${input.userId}`),
			),
		},
		menuIds: {
			queryOptions: (input: { roleId: string }) =>
				query<string[]>(
					["role", "menuIds", input.roleId],
					async () => (await apiRequest<{ ids: string[] }>("GET", `/roles/${input.roleId}/menus`)).ids,
				),
		},
		setMenus: {
			mutationOptions: mutation((input: { roleId: string; menuIds: string[] }) =>
				apiRequest<{ count: number }>("PUT", `/roles/${input.roleId}/menus`, { body: { menuIds: input.menuIds } }),
			),
		},
		import: {
			mutationOptions: mutation((_input: { rows: Record<string, string>[] }) =>
				Promise.reject(new Error("角色导入暂未迁移")),
			),
		},
	},
	user: {
		pathFilter: () => filter("user"),
		page: {
			queryOptions: (input: { keyword?: string; page?: number; pageSize?: number; status?: number }) =>
				query<UserPage>(["user", "page", input], () => apiRequest<UserPage>("GET", "/users", { query: input })),
		},
		list: {
			queryOptions: () =>
				query<UserRow[]>(
					["user", "list"],
					async () => (await apiRequest<{ rows: UserRow[] }>("GET", "/users/all")).rows,
				),
		},
		create: {
			mutationOptions: mutation((input: { name: string; email: string; password: string }) =>
				apiRequest<{ id: string; name: string; email: string }>("POST", "/users", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation((input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return apiRequest<{ id: string; name: string; email: string }>("PUT", `/users/${id}`, { body });
			}),
		},
		resetPassword: {
			mutationOptions: mutation((input: { id: string; password: string }) =>
				apiRequest<{ success: boolean }>("PUT", `/users/${input.id}/password`, {
					body: { password: input.password },
				}),
			),
		},
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ removed: number }>("DELETE", "/users", { query: { ids: input.ids.join(",") } }),
			),
		},
		roles: {
			queryOptions: (input: { userId: string }) =>
				query<UserRoleRef[]>(
					["user", "roles", input.userId],
					async () => (await apiRequest<{ rows: UserRoleRef[] }>("GET", `/users/${input.userId}/roles`)).rows,
				),
		},
		import: {
			mutationOptions: mutation((input: { rows: Record<string, string>[] }) =>
				apiRequest<{
					total: number;
					created: number;
					errors: { index: number; message: string }[];
					duplicates: { index: number; message: string }[];
				}>("POST", "/users/import", { body: input }),
			),
		},
		// 访客外链模块尚未迁移:页面暂时拿到空列表。
	},
	shareLink: {
		pathFilter: () => filter("shareLink"),
		list: {
			queryOptions: () =>
				query<ShareLinkRowShape[]>(
					["shareLink", "list"],
					async () => (await apiRequest<{ rows: ShareLinkRowShape[] }>("GET", "/share-links")).rows,
				),
		},
		create: {
			mutationOptions: mutation((input: { remark: string; allowedPaths: string[]; expiresAt: string | null }) =>
				apiRequest("POST", "/share-links", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation(
				(input: { id: string; remark: string; allowedPaths: string[]; expiresAt: string | null }) => {
					const { id, ...body } = input;
					return apiRequest("PUT", `/share-links/${id}`, { body });
				},
			),
		},
		toggle: {
			mutationOptions: mutation((input: { id: string; status: number }) =>
				apiRequest<{ status: number }>("PUT", `/share-links/${input.id}/status`, {
					body: { status: input.status },
				}),
			),
		},
		remove: {
			mutationOptions: mutation((input: { id: string }) => apiRequest("DELETE", `/share-links/${input.id}`)),
		},
	},
	para: {
		pathFilter: () => filter("para"),
		byKey: {
			queryOptions: (input: { key: string }) =>
				query<{ value: string }>(["para", "byKey", input.key], () =>
					apiRequest<{ value: string }>("GET", `/params/${input.key}`),
				),
		},
		update: {
			mutationOptions: mutation((input: { key: string; value: string }) =>
				apiRequest("PUT", `/params/${input.key}`, { body: { value: input.value } }),
			),
		},
	},
};

/** 临时兼容:页面继续调用 `useTRPC()` 的返回形状。 */
export function useTRPC() {
	return apiTables;
}
