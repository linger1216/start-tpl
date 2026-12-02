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
	ShareTokenRowShape,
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

type List<T> = { rows: T[] };

export const apiTables = {
	menu: {
		pathFilter: () => filter("menu"),
		list: {
			queryOptions: () =>
				query<MenuRow[]>(["menu", "list"], async () => (await apiRequest<List<MenuRow>>("GET", "/menus")).rows),
		},
		mine: { queryOptions: () => query<MenuMine>(["menu", "mine"], () => apiRequest<MenuMine>("GET", "/menus/mine")) },
		create: {
			mutationOptions: mutation(
				async (input: Record<string, unknown>) =>
					(await apiRequest<{ menu: MenuRow }>("POST", "/menus", { body: input })).menu,
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return (await apiRequest<{ menu: MenuRow }>("PUT", `/menus/${id}`, { body })).menu;
			}),
		},
		remove: { mutationOptions: mutation((input: { id: string }) => apiRequest("DELETE", `/menus/${input.id}`)) },
		reorder: {
			mutationOptions: mutation((input: { parentId: string | null; orderedIds: string[] }) =>
				apiRequest<{ updated: number; rows: MenuRow[] }>("POST", "/menus/reorder", { body: input }),
			),
		},
	},
	department: {
		pathFilter: () => filter("department"),
		tree: {
			queryOptions: () =>
				query<DepartmentRow[]>(
					["department", "tree"],
					async () => (await apiRequest<List<DepartmentRow>>("GET", "/departments")).rows,
				),
		},
		members: {
			queryOptions: (input: { departmentId: string }) =>
				query<DepartmentMember[]>(
					["department", "members", input.departmentId],
					async () =>
						(await apiRequest<List<DepartmentMember>>("GET", `/departments/${input.departmentId}/members`)).rows,
				),
		},
		create: {
			mutationOptions: mutation(
				async (input: Record<string, unknown>) =>
					(await apiRequest<{ department: DepartmentRow }>("POST", "/departments", { body: input })).department,
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return (await apiRequest<{ department: DepartmentRow }>("PUT", `/departments/${id}`, { body })).department;
			}),
		},
		remove: { mutationOptions: mutation((input: { id: string }) => apiRequest("DELETE", `/departments/${input.id}`)) },
		reorder: {
			mutationOptions: mutation((input: { parentId: string | null; orderedIds: string[] }) =>
				apiRequest("POST", "/departments/reorder", { body: input }),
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
				query<RoleRow[]>(["role", "list"], async () => (await apiRequest<List<RoleRow>>("GET", "/roles")).rows),
		},
		create: {
			mutationOptions: mutation(
				async (input: Record<string, unknown>) =>
					(await apiRequest<{ role: RoleRow }>("POST", "/roles", { body: input })).role,
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return (await apiRequest<{ role: RoleRow }>("PUT", `/roles/${id}`, { body })).role;
			}),
		},
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ removed: number }>("POST", "/roles/batch-delete", { body: input }),
			),
		},
		users: {
			queryOptions: (input: { roleId: string }) =>
				query<RoleUser[]>(
					["role", "users", input.roleId],
					async () => (await apiRequest<List<RoleUser>>("GET", `/roles/${input.roleId}/users`)).rows,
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
					async () => (await apiRequest<{ ids: string[] }>("GET", `/roles/${input.roleId}/menu-ids`)).ids,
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
			queryOptions: (input: { keyword?: string; page?: number; pageSize?: number }) =>
				query<UserPage>(["user", "page", input], () => apiRequest<UserPage>("GET", "/users/page", { query: input })),
		},
		list: {
			queryOptions: () =>
				query<UserRow[]>(["user", "list"], async () => (await apiRequest<List<UserRow>>("GET", "/users")).rows),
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
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ removed: number }>("POST", "/users/batch-delete", { body: input }),
			),
		},
		roles: {
			queryOptions: (input: { userId: string }) =>
				query<UserRoleRef[]>(
					["user", "roles", input.userId],
					async () => (await apiRequest<List<UserRoleRef>>("GET", `/users/${input.userId}/roles`)).rows,
				),
		},
		import: {
			mutationOptions: mutation((_input: { rows: Record<string, string>[] }) =>
				Promise.reject(new Error("用户导入暂未迁移")),
			),
		},
		// 访客外链模块尚未迁移:页面暂时拿到空列表。
		shareToken: undefined,
	},
	shareToken: {
		pathFilter: () => filter("shareToken"),
		list: {
			queryOptions: () =>
				query<ShareTokenRowShape[]>(
					["shareToken", "list"],
					async () => (await apiRequest<List<ShareTokenRowShape>>("GET", "/share-tokens")).rows,
				),
		},
		create: {
			mutationOptions: mutation((input: { remark: string; allowedPaths: string[]; expiresAt: string | null }) =>
				apiRequest("POST", "/share-tokens", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation(
				(input: { id: string; remark: string; allowedPaths: string[]; expiresAt: string | null }) => {
					const { id, ...body } = input;
					return apiRequest("PUT", `/share-tokens/${id}`, { body });
				},
			),
		},
		toggle: {
			mutationOptions: mutation((input: { id: string; enabled: boolean }) =>
				apiRequest<{ enabled: boolean }>("POST", `/share-tokens/${input.id}/toggle`, {
					body: { enabled: input.enabled },
				}),
			),
		},
		remove: {
			mutationOptions: mutation((input: { id: string }) => apiRequest("DELETE", `/share-tokens/${input.id}`)),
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
