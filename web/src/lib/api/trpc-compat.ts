/**
 * 过渡期的数据访问层:保留原 `trpc.<module>.<proc>.queryOptions()` 的调用形状,
 * 实际发 REST 请求。模块迁移完成后可逐步替换为显式 hooks。
 */
import { mutationOptions, queryOptions, type UseMutationOptions } from "@tanstack/react-query";
import type { NoticeRow } from "#/components/modules/notice/notice-table";
import type { FileRow } from "#/components/modules/settings/files/table";
import { apiRequest } from "./client";
import type {
	DataBureauResource,
	DataPluginList,
	DataPluginRow,
	DataPluginTest,
	DataScopePluginOption,
	DataScopeResource,
	DataScopeRow,
	DataScopeTrial,
	DepartmentMember,
	DepartmentRow,
	DictOptionRef,
	DictRowShape,
	GlobalEyeAccount,
	GlobalEyeTreeNode,
	JobExecution,
	LogRowShape,
	MenuMine,
	MenuRow,
	ParaRowShape,
	RoleRow,
	RoleUser,
	ScheduledJob,
	TagRowShape,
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
const normalizePolicyBody = (input: Record<string, unknown>) => {
	const body = { ...input };
	for (const key of ["column", "valueKey", "pluginKey"]) {
		if (key in body && (body[key] === null || body[key] === undefined)) body[key] = "";
	}
	return body;
};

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
				apiRequest<UserRow>("POST", "/users", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation((input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return apiRequest<{ id: string; name: string; email: string }>("PATCH", `/users/${id}`, { body });
			}),
		},
		resetPassword: {
			mutationOptions: mutation((input: { id: string; password: string }) =>
				apiRequest<{ success: boolean }>("PUT", `/users/${input.id}/password`, {
					body: { password: input.password },
				}),
			),
		},
		issueToken: {
			mutationOptions: mutation((input: { id: string; days: number }) =>
				apiRequest<{ token: string; expiresAt: string | null }>("POST", `/users/${input.id}/token`, {
					body: { days: input.days },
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
	},
	dict: {
		pathFilter: () => filter("dict"),
		list: {
			queryOptions: () =>
				query<DictRowShape[]>(["dict", "list"], async () => {
					const rows = (await apiRequest<{ rows: DictRowShape[] }>("GET", "/dicts")).rows;
					return rows.map((row) => ({ ...row, createTime: row.createdAt ?? null, updateTime: row.updatedAt ?? null }));
				}),
		},
		create: {
			mutationOptions: mutation(
				(input: { code: string; name: string; remark: string; items: DictRowShape["items"]; status?: boolean }) => {
					const { status, ...body } = input;
					return apiRequest("POST", "/dicts", { body: { ...body, status: status === false ? 0 : 1 } });
				},
			),
		},
		update: {
			mutationOptions: mutation(
				(input: { code: string; name: string; remark: string; items: DictRowShape["items"]; status: boolean }) => {
					const { code, status, ...body } = input;
					return apiRequest("PUT", `/dicts/${code}`, { body: { ...body, status: status ? 1 : 0 } });
				},
			),
		},
		remove: {
			mutationOptions: mutation((input: { codes: string[] }) =>
				apiRequest("DELETE", "/dicts", { query: { codes: input.codes.join(",") } }),
			),
		},
		options: {
			queryOptions: () =>
				query<DictOptionRef[]>(
					["dict", "options"],
					async () => (await apiRequest<{ rows: DictOptionRef[] }>("GET", "/dicts/options")).rows,
				),
		},
		reportOptions: {
			queryOptions: () =>
				query<Array<{ code: string; name: string; labels: string[] }>>(["dict", "reportOptions"], () =>
					apiRequest<Array<{ code: string; name: string; labels: string[] }>>("GET", "/dicts/report-options"),
				),
		},
		byCode: {
			queryOptions: (input: { code: string }) =>
				query<DictRowShape>(["dict", "byCode", input.code], () =>
					apiRequest<DictRowShape>("GET", `/dicts/${input.code}`),
				),
		},
		import: {
			mutationOptions: mutation((input: { rows: Record<string, string>[] }) =>
				apiRequest<{
					total: number;
					created: number;
					errors: { index: number; message: string }[];
					duplicates: { index: number; message: string }[];
				}>("POST", "/dicts/import", { body: input }),
			),
		},
	},
	para: {
		pathFilter: () => filter("para"),
		list: {
			queryOptions: () =>
				query<ParaRowShape[]>(["para", "list"], async () => {
					const rows = (await apiRequest<{ rows: ParaRowShape[] }>("GET", "/params")).rows;
					return rows.map((row) => ({ ...row, id: row.key }));
				}),
		},
		byKey: {
			queryOptions: (input: { key: string }) =>
				query<{ value: string }>(["para", "byKey", input.key], () =>
					apiRequest<{ value: string }>("GET", `/params/${input.key}`),
				),
		},
		create: {
			mutationOptions: mutation((input: Record<string, unknown> & { key: string }) => {
				const { editable, ...rest } = input;
				const body: Record<string, unknown> = { ...rest };
				if (editable !== undefined) body.editable = editable ? 1 : 0;
				return apiRequest<ParaRowShape>("POST", "/params", { body });
			}),
		},
		update: {
			mutationOptions: mutation((input: Record<string, unknown> & { key: string }) => {
				const { key, editable, ...rest } = input;
				const body: Record<string, unknown> = { ...rest };
				if (editable !== undefined) body.editable = editable ? 1 : 0;
				return apiRequest<{ key: string; value: string }>("PATCH", `/params/${key}`, { body });
			}),
		},
		remove: {
			mutationOptions: mutation((input: { keys: string[] }) =>
				apiRequest<{ removed: number }>("DELETE", "/params", { query: { keys: input.keys.join(",") } }),
			),
		},
		import: {
			mutationOptions: mutation((input: { rows: Record<string, string>[] }) =>
				apiRequest<{
					total: number;
					created: number;
					errors: { index: number; message: string }[];
					duplicates: { index: number; message: string }[];
				}>("POST", "/params/import", { body: input }),
			),
		},
	},
	tag: {
		pathFilter: () => filter("tag"),
		list: {
			queryOptions: () =>
				query<TagRowShape[]>(["tag", "list"], async () => {
					const rows = (await apiRequest<{ rows: TagRowShape[] }>("GET", "/tags")).rows;
					return rows.map((row) => ({ ...row, createTime: row.createdAt ?? null, updateTime: row.updatedAt ?? null }));
				}),
		},
		create: {
			mutationOptions: mutation(
				(input: { parentId: string | null; label: string; value?: string | null; desc?: string | null }) =>
					apiRequest<TagRowShape>("POST", "/tags", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation((input: { id: string; label: string; value: string | null; desc: string | null }) => {
				const { id, ...body } = input;
				return apiRequest<TagRowShape>("PUT", `/tags/${id}`, { body });
			}),
		},
		remove: {
			mutationOptions: mutation((input: { id: string }) =>
				apiRequest<{ removed: number; removedLinks: number }>("DELETE", `/tags/${input.id}`),
			),
		},
		move: {
			mutationOptions: mutation((input: { id: string; newParentId: string | null; orderedSiblingIds: string[] }) =>
				apiRequest<{ updated: number }>("PUT", `/tags/${input.id}/move`, {
					body: { parentId: input.newParentId, orderedIds: input.orderedSiblingIds },
				}),
			),
		},
	},
	dataScope: {
		pathFilter: () => filter("dataScope"),
		resources: {
			queryOptions: () =>
				query<DataScopeResource[]>(
					["dataScope", "resources"],
					async () => (await apiRequest<{ rows: DataScopeResource[] }>("GET", "/data-scope/resources")).rows,
				),
		},
		plugins: {
			queryOptions: () =>
				query<DataScopePluginOption[]>(["dataScope", "plugins"], async () =>
					(await apiRequest<{ rows: DataScopePluginOption[] }>("GET", "/data-scope/plugins")).rows.map((item) => ({
						...item,
						impl: item.builtin ? "builtin" : "fn",
					})),
				),
		},
		list: {
			queryOptions: () =>
				query<DataScopeRow[]>(
					["dataScope", "list"],
					async () => (await apiRequest<{ rows: DataScopeRow[] }>("GET", "/data-scope/policies")).rows,
				),
		},
		create: {
			mutationOptions: mutation((input: Record<string, unknown>) =>
				apiRequest<DataScopeRow>("POST", "/data-scope/policies", { body: normalizePolicyBody(input) }),
			),
		},
		update: {
			mutationOptions: mutation(async (input: { id: string } & Record<string, unknown>) => {
				const { id, ...body } = input;
				return apiRequest<{ id: string; status: number; demoted: boolean }>("PATCH", `/data-scope/policies/${id}`, {
					body: normalizePolicyBody(body),
				});
			}),
		},
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ removed: number }>("DELETE", "/data-scope/policies", { query: { ids: input.ids.join(",") } }),
			),
		},
		trial: {
			queryOptions: (input: { resource: string; ruleId?: string; userId?: string; sampleLimit?: number }) =>
				query<DataScopeTrial>(["dataScope", "trial", input], () =>
					apiRequest<DataScopeTrial>("GET", "/data-scope/preview", {
						query: {
							resource: input.resource,
							ruleId: input.ruleId ?? "",
							userId: input.userId ?? "",
							sampleLimit: input.sampleLimit ?? 10,
							withRows: true,
						},
					}),
				),
		},
	},
	dataPlugin: {
		pathFilter: () => filter("dataPlugin"),
		list: {
			queryOptions: () =>
				query<DataPluginList>(["dataPlugin", "list"], async () => {
					const data = await apiRequest<DataPluginList>("GET", "/data-plugins");
					return {
						...data,
						builtin: data.builtin.map((item) => ({ ...item, impl: "builtin" })),
					};
				}),
		},
		test: {
			queryOptions: (input: { pluginKey: string }) =>
				query<DataPluginTest>(["dataPlugin", "test", input.pluginKey], () =>
					apiRequest<DataPluginTest>("GET", `/data-plugins/${input.pluginKey}/evaluation`),
				),
		},
		create: {
			mutationOptions: mutation((input: Record<string, unknown>) =>
				apiRequest<DataPluginRow>("POST", "/data-plugins", { body: input }),
			),
		},
		update: {
			mutationOptions: mutation(async (input: { pluginKey: string } & Record<string, unknown>) => {
				const { pluginKey, ...body } = input;
				return apiRequest<{ pluginKey: string }>("PATCH", `/data-plugins/${pluginKey}`, { body });
			}),
		},
		remove: {
			mutationOptions: mutation((input: { pluginKeys: string[]; force?: boolean }) =>
				apiRequest<{ removed: number }>("DELETE", "/data-plugins", {
					query: { pluginKeys: input.pluginKeys.join(","), force: input.force ? "true" : "false" },
				}),
			),
		},
	},
	file: {
		pathFilter: () => filter("file"),
		page: {
			queryOptions: (input: { keyword?: string; page?: number; pageSize?: number }) =>
				query<{ items: FileRow[]; total: number; stats: { total: number; ready: number; size: number } }>(
					["file", "page", input],
					() => apiRequest("GET", "/files", { query: input }),
				),
		},
		list: {
			queryOptions: (input: { keyword?: string; status?: number; limit?: number } = {}) =>
				query<FileRow[]>(["file", "list", input], async () => {
					const rows = (await apiRequest<{ rows: FileRow[] }>("GET", "/files/all", { query: input })).rows;
					return rows;
				}),
		},
		presign: {
			mutationOptions: mutation(
				(input: { name: string; size: number; contentType?: string; hash?: string; kind: "public" | "private" }) =>
					apiRequest<{
						instant: boolean;
						bucket: string;
						objectKey: string;
						uploadUrl: string | null;
						expiresIn: number;
						file: FileRow | null;
					}>("POST", "/files/presign", { body: input }),
			),
		},
		confirm: {
			mutationOptions: mutation((input: { bucket: string; objectKey: string; hash?: string }) =>
				apiRequest<FileRow>("POST", "/files/confirm", { body: input }),
			),
		},
		url: {
			queryOptions: (input: { id: string; download?: boolean }) =>
				query<{ url: string; originName: string; contentType: string; isPublic: boolean }>(["file", "url", input], () =>
					apiRequest("GET", `/files/${input.id}/url`, { query: { download: input.download } }),
				),
		},
		rename: {
			mutationOptions: mutation((input: { id: string; name: string }) =>
				apiRequest<FileRow>("PATCH", `/files/${input.id}`, { body: { name: input.name } }),
			),
		},
		remove: {
			mutationOptions: mutation((input: { ids: string[] }) =>
				apiRequest<{ removed: number }>("DELETE", "/files", { query: { ids: input.ids.join(",") } }),
			),
		},
	},
	notice: {
		pathFilter: () => filter("notice"),
		list: {
			queryOptions: (input: { limit?: number } = {}) =>
				query<{ items: NoticeRow[]; unread: number }>(["notice", "list", input], () =>
					apiRequest("GET", "/notices", { query: { limit: input.limit } }),
				),
		},
		read: {
			mutationOptions: mutation((input: { id: string }) =>
				apiRequest<{ success: boolean }>("POST", "/notices/read", { body: input }),
			),
		},
		readAll: {
			mutationOptions: mutation(() => apiRequest<{ updated: number }>("POST", "/notices/read-all")),
		},
		create: {
			mutationOptions: mutation(
				(input: { userIds: string[]; title: string; body?: string; path?: string; level: string }) =>
					apiRequest<{ created: number }>("POST", "/notices", { body: input }),
			),
		},
		history: {
			queryOptions: (input: { limit?: number } = {}, options?: Record<string, unknown>) => ({
				...query<
					Array<{
						id: string;
						title: string;
						recipientName: string | null;
						channel: string;
						status: string;
						attempts: number;
						error: string | null;
						createdAt: string;
					}>
				>(["notice", "history", input], async () => {
					return (
						await apiRequest<{
							rows: Array<{
								id: string;
								title: string;
								recipientName: string | null;
								channel: string;
								status: string;
								attempts: number;
								error: string | null;
								createdAt: string;
							}>;
						}>("GET", "/notices/history", { query: input })
					).rows;
				}),
				...options,
			}),
		},
		attempts: {
			queryOptions: (input: { id: string }, options?: Record<string, unknown>) => ({
				...query<
					Array<{
						id: string;
						number: number;
						status: string;
						provider: string | null;
						error: string | null;
						startedAt: string;
						finishedAt: string | null;
					}>
				>(["notice", "attempts", input], async () => {
					return (
						await apiRequest<{
							rows: Array<{
								id: string;
								number: number;
								status: string;
								provider: string | null;
								error: string | null;
								startedAt: string;
								finishedAt: string | null;
							}>;
						}>("GET", `/notices/history/${input.id}/attempts`)
					).rows;
				}),
				...options,
			}),
		},
	},
	globalEye: {
		pathFilter: () => filter("globalEye"),
		accounts: {
			queryOptions: (input: Record<string, never> = {}, options?: Record<string, unknown>) => ({
				...query<GlobalEyeAccount[]>(["globalEye", "accounts", input], async () => {
					return (await apiRequest<{ rows: GlobalEyeAccount[] }>("GET", "/global-eye/accounts")).rows;
				}),
				...options,
			}),
		},
		channelTree: {
			queryOptions: (input: { account?: string; refresh?: boolean } = {}, options?: Record<string, unknown>) => ({
				...query<GlobalEyeTreeNode[]>(["globalEye", "channelTree", input], async () => {
					return (
						await apiRequest<{ rows: GlobalEyeTreeNode[] }>("GET", "/global-eye/tree", {
							query: { account: input.account, refresh: input.refresh },
						})
					).rows;
				}),
				...options,
			}),
		},
		streamUrl: {
			queryOptions: (
				input: { account?: string; channelId: string; scheme?: "HLS" | "HLS_HTTPS" },
				options?: Record<string, unknown>,
			) => ({
				...query<{ url: string; httpPlayerUrl: string | null }>(["globalEye", "streamUrl", input], () =>
					apiRequest("GET", "/global-eye/stream-url", {
						query: { account: input.account, channelId: input.channelId, scheme: input.scheme },
					}),
				),
				...options,
			}),
		},
	},
	dataBureau: {
		pathFilter: () => filter("dataBureau"),
		resources: {
			queryOptions: (input: Record<string, never> = {}, options?: Record<string, unknown>) => ({
				...query<DataBureauResource[]>(["dataBureau", "resources", input], async () => {
					return (await apiRequest<{ rows: DataBureauResource[] }>("GET", "/data-bureau/resources")).rows;
				}),
				...options,
			}),
		},
		streamUrl: {
			queryOptions: (input: { resourceId: string }, options?: Record<string, unknown>) => ({
				...query<{ url: string }>(["dataBureau", "streamUrl", input], () =>
					apiRequest("GET", "/data-bureau/stream-url", { query: { resourceId: input.resourceId } }),
				),
				...options,
			}),
		},
	},
	scheduler: {
		pathFilter: () => filter("scheduler"),
		list: {
			queryOptions: () =>
				query<ScheduledJob[]>(
					["scheduler", "list"],
					async () => (await apiRequest<{ rows: ScheduledJob[] }>("GET", "/scheduler/jobs")).rows,
				),
		},
		executions: {
			queryOptions: (input: { id: string; limit?: number }, options?: Record<string, unknown>) => ({
				...query<JobExecution[]>(["scheduler", "executions", input], async () => {
					const rows = (
						await apiRequest<{ rows: JobExecution[] }>("GET", `/scheduler/jobs/${input.id}/executions`, {
							query: { limit: input.limit ?? 50 },
						})
					).rows;
					return rows.map((row) => ({ ...row, durationMs: row.durationMs ?? null }));
				}),
				...options,
			}),
		},
		setEnabled: {
			mutationOptions: mutation((input: { id: string; enabled: boolean }) =>
				apiRequest<{ success: boolean }>("PUT", `/scheduler/jobs/${input.id}/enabled`, {
					body: { enabled: input.enabled },
				}),
			),
		},
		trigger: {
			mutationOptions: mutation((input: { id: string }) =>
				apiRequest<{ success: boolean; scheduledAt: string }>("POST", `/scheduler/jobs/${input.id}/executions`),
			),
		},
		configure: {
			mutationOptions: mutation(
				(input: {
					id: string;
					mode: "interval" | "cron";
					intervalSeconds?: number;
					cronExpression?: string;
					timezone: string;
				}) =>
					apiRequest<{ success: boolean; nextRunAt: string }>("PUT", `/scheduler/jobs/${input.id}/schedule`, {
						body: {
							mode: input.mode,
							intervalSeconds: input.intervalSeconds ?? 0,
							cronExpression: input.cronExpression ?? "",
							timezone: input.timezone,
						},
					}),
			),
		},
	},
	log: {
		pathFilter: () => filter("log"),
		list: {
			queryOptions: (
				input: {
					keyword?: string;
					status?: number;
					path?: string;
					startTime?: string;
					endTime?: string;
					page?: number;
					pageSize?: number;
				} = {},
			) =>
				query<{ rows: LogRowShape[]; total: number }>(["log", "list", input], async () => {
					const result = await apiRequest<{ rows: LogRowShape[]; total: number }>("GET", "/logs", { query: input });
					return {
						total: result.total,
						rows: result.rows.map((row) => ({ ...row, createTime: row.createdAt ?? null })),
					};
				}),
		},
	},
};

/** 临时兼容:页面继续调用 `useTRPC()` 的返回形状。 */
export function useTRPC() {
	return apiTables;
}
