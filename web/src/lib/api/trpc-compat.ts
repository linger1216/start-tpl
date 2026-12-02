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

export const apiTables = {
	menu: {
		pathFilter: () => filter("menu"),
		list: {
			queryOptions: () =>
				query<MenuRow[]>(["menu", "list"], async () => (await apiRequest<{ item: MenuRow[] }>("GET", "/menus")).item),
		},
		mine: {
			queryOptions: () =>
				query<MenuMine>(["menu", "mine"], async () => {
					const data = await apiRequest<{ item: MenuRow[] | null; perms: string[] | null }>("GET", "/menus/mine");
					return { rows: data.item, perms: data.perms };
				}),
		},
		create: {
			mutationOptions: mutation(
				async (input: Record<string, unknown>) =>
					(await apiRequest<{ item: MenuRow }>("POST", "/menus", { body: input })).item,
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return (await apiRequest<{ item: MenuRow }>("PUT", `/menus/${id}`, { body })).item;
			}),
		},
		remove: { mutationOptions: mutation((input: { id: string }) => apiRequest("DELETE", `/menus/${input.id}`)) },
		reorder: {
			mutationOptions: mutation((input: { parentId: string | null; orderedIds: string[] }) =>
				apiRequest<{ updated: number; item: MenuRow[] }>("POST", "/menus/reorder", { body: input }),
			),
		},
	},
	department: {
		pathFilter: () => filter("department"),
		tree: {
			queryOptions: () =>
				query<DepartmentRow[]>(
					["department", "tree"],
					async () => (await apiRequest<{ item: DepartmentRow[] }>("GET", "/departments")).item,
				),
		},
		members: {
			queryOptions: (input: { departmentId: string }) =>
				query<DepartmentMember[]>(
					["department", "members", input.departmentId],
					async () =>
						(await apiRequest<{ item: DepartmentMember[] }>("GET", `/departments/${input.departmentId}/members`)).item,
				),
		},
		create: {
			mutationOptions: mutation(
				async (input: Record<string, unknown>) =>
					(await apiRequest<{ item: DepartmentRow }>("POST", "/departments", { body: input })).item,
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return (await apiRequest<{ item: DepartmentRow }>("PUT", `/departments/${id}`, { body })).item;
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
				query<RoleRow[]>(["role", "list"], async () => (await apiRequest<{ item: RoleRow[] }>("GET", "/roles")).item),
		},
		create: {
			mutationOptions: mutation(
				async (input: Record<string, unknown>) =>
					(await apiRequest<{ item: RoleRow }>("POST", "/roles", { body: input })).item,
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return (await apiRequest<{ item: RoleRow }>("PUT", `/roles/${id}`, { body })).item;
			}),
		},
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ item: number }>("POST", "/roles/batch-delete", { body: input }).then((data) => ({
					removed: data.item,
				})),
			),
		},
		users: {
			queryOptions: (input: { roleId: string }) =>
				query<RoleUser[]>(
					["role", "users", input.roleId],
					async () => (await apiRequest<{ item: RoleUser[] }>("GET", `/roles/${input.roleId}/users`)).item,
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
					async () => (await apiRequest<{ item: string[] }>("GET", `/roles/${input.roleId}/menu-ids`)).item,
				),
		},
		setMenus: {
			mutationOptions: mutation((input: { roleId: string; menuIds: string[] }) =>
				apiRequest<{ item: number }>("PUT", `/roles/${input.roleId}/menus`, { body: { menuIds: input.menuIds } }).then(
					(data) => ({ count: data.item }),
				),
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
				query<UserPage>(["user", "page", input], () =>
					apiRequest<{ item: UserPage["items"]; total: number; stats: UserPage["stats"] }>("GET", "/users/page", {
						query: input,
					}).then((data) => ({ items: data.item, total: data.total, stats: data.stats })),
				),
		},
		list: {
			queryOptions: () =>
				query<UserRow[]>(["user", "list"], async () => (await apiRequest<{ item: UserRow[] }>("GET", "/users")).item),
		},
		create: {
			mutationOptions: mutation((input: { name: string; email: string; password: string }) =>
				apiRequest<{ item: { id: string; name: string; email: string } }>("POST", "/users", { body: input }).then(
					(data) => data.item,
				),
			),
		},
		update: {
			mutationOptions: mutation((input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return apiRequest<{ item: { id: string; name: string; email: string } }>("PUT", `/users/${id}`, { body }).then(
					(data) => data.item,
				);
			}),
		},
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ item: number }>("POST", "/users/batch-delete", { body: input }).then((data) => ({
					removed: data.item,
				})),
			),
		},
		roles: {
			queryOptions: (input: { userId: string }) =>
				query<UserRoleRef[]>(
					["user", "roles", input.userId],
					async () => (await apiRequest<{ item: UserRoleRef[] }>("GET", `/users/${input.userId}/roles`)).item,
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
					async () => (await apiRequest<{ item: ShareTokenRowShape[] }>("GET", "/share-tokens")).item,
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
			mutationOptions: mutation((input: { id: string; status: number }) =>
				apiRequest<{ status: number }>("POST", `/share-tokens/${input.id}/toggle`, {
					body: { status: input.status },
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
					apiRequest<{ item: string }>("GET", `/params/${input.key}`).then((data) => ({ value: data.item })),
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
