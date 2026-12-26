import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Building2, CircleCheck, CircleOff, ListFilter, Plus, UserCheck, Users } from "lucide-react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { toast } from "sonner";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { SettingsUsersDetail } from "#/components/modules/settings/users/detail";
import { USER_EXCEL_COLUMNS, USER_IMPORT_FIELDS, userExcelRows } from "#/components/modules/settings/users/excel";
import { SettingsUsersForm, type UserFormPayload } from "#/components/modules/settings/users/form";
import { UserSessionsDialog } from "#/components/modules/settings/users/sessions-dialog";
import { type UserRow, userColumns } from "#/components/modules/settings/users/table";
import { ColumnToggle } from "#/components/modules/shared/column-toggle";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { ExcelExportButton, ExcelImportButton } from "#/components/modules/shared/excel-actions";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { Button } from "#/components/ui/button";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import type { MultiSelectOption } from "#/components/ui/multi-select";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonCards } from "#/components/ui/skeleton";
import { Switch } from "#/components/ui/switch";
import { useLedgerDialogs } from "#/hooks/use-ledger-dialogs";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { writeSuccess } from "#/hooks/use-ledger-write";
import { usePageSize } from "#/hooks/use-para-prefs";
import { userSecurityApi } from "#/lib/api/admin";
import { toastApiError } from "#/lib/api/error";
import { useTRPC } from "#/lib/api/trpc-compat";
import { matchKeyword } from "#/lib/table";
import { formatLocalMinute } from "#/lib/time";

const TOKEN_DAYS = [
	{ value: "7", label: "7 天" },
	{ value: "30", label: "30 天" },
	{ value: "365", label: "1 年" },
	{ value: "3650", label: "10 年" },
] as const;

function buildIssueUrl(token: string, userID: string, collapsed: boolean): string {
	const params = new URLSearchParams({ token, user: userID });
	if (collapsed) params.set("sidebar", "collapsed");
	return `${window.location.origin}/?${params.toString()}`;
}

const STATUS_FILTERS = [
	{ value: "all", label: "全部状态", icon: <ListFilter /> },
	{ value: "1", label: "已启用", icon: <CircleCheck /> },
	{ value: "0", label: "已停用", icon: <CircleOff /> },
] as const;

/**
 * 系统设置 ▸ 用户管理。
 *
 * guest 账号也在这里维护:给它分配角色后,「外链」动作会签发一条长期会话 token,
 * 链接 `/?token=…&user=…` 可直接免登录进入,权限完全由该账号的角色决定。
 */
export function SettingsUsersPage() {
	const trpc = useTRPC();
	const defaultPageSize = usePageSize();
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [keyword, setKeyword] = useState("");
	const [statusFilter, setStatusFilter] = useState<(typeof STATUS_FILTERS)[number]["value"]>("all");
	const usersQuery = useQuery(
		trpc.user.page.queryOptions({
			keyword,
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			status: statusFilter === "all" ? undefined : Number(statusFilter),
		}),
	);
	const users = (usersQuery.data?.rows ?? []) as UserRow[];
	useEffect(() => {
		if (!usersQuery.data) return;
		setPagination((current) => {
			const lastPage = Math.max(0, Math.ceil(usersQuery.data.total / current.pageSize) - 1);
			return current.pageIndex > lastPage ? { ...current, pageIndex: lastPage } : current;
		});
	}, [usersQuery.data]);

	const dialogs = useLedgerDialogs<UserRow>();
	const departmentsQuery = useQuery(trpc.department.tree.queryOptions());
	const rolesQuery = useQuery({
		...trpc.role.list.queryOptions(),
		enabled: dialogs.formOpen,
	});
	const departmentRows = departmentsQuery.data ?? [];
	const roles = (rolesQuery.data ?? []).map((row) => ({
		value: row.id,
		label: row.name,
	})) as MultiSelectOption[];
	// 部门重名很常见(每个大区下面都有一个"财务部"),带一个"上级"提示帮助分辨。
	const departmentOptions = (() => {
		const nameOf = new Map(departmentRows.map((row) => [row.id, row.name]));
		return departmentRows.map((row) => ({
			value: row.id,
			label: row.name,
			hint: row.parentId ? (nameOf.get(row.parentId) ?? undefined) : undefined,
		})) as MultiSelectOption[];
	})();

	const queryClient = useQueryClient();
	const invalidate = () => queryClient.invalidateQueries(trpc.user.pathFilter());

	const updateMutation = useMutation(
		trpc.user.update.mutationOptions({
			onSuccess: writeSuccess(invalidate, {
				close: () => dialogs.setEditing(null),
				message: (u) => `已保存 ${u.name}`,
			}),
			onError: toastApiError,
		}),
	);

	const resetPasswordMutation = useMutation(
		trpc.user.resetPassword.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				toast.success("密码已重置,该用户需重新登录");
			},
			onError: toastApiError,
		}),
	);

	const deleteMutation = useMutation(
		trpc.user.remove.mutationOptions({
			onSuccess: writeSuccess(invalidate, { close: () => dialogs.setPendingDelete(null), message: () => "账号已删除" }),
			onError: toastApiError,
		}),
	);

	const createMutation = useMutation(
		trpc.user.create.mutationOptions({
			onSuccess: writeSuccess(invalidate, {
				close: () => dialogs.setCreateOpen(false),
				message: (created) => `已创建账号 ${created.email}`,
				description: () => "还没有角色 —— 点「编辑」给他分配。",
			}),
			onError: toastApiError,
		}),
	);

	const importMutation = useMutation(
		trpc.user.import.mutationOptions({
			onSuccess: async () => {
				await invalidate();
			},
		}),
	);

	const issueTokenMutation = useMutation(trpc.user.issueToken.mutationOptions({ onError: toastApiError }));
	const unlockMutation = useMutation({
		...userSecurityApi.unlock.mutationOptions(),
		onSuccess: async () => {
			await invalidate();
			toast.success("账号锁定已解除");
		},
		onError: toastApiError,
	});
	const [sessionTarget, setSessionTarget] = useState<UserRow | null>(null);

	const [issueTarget, setIssueTarget] = useState<UserRow | null>(null);
	const [issueDays, setIssueDays] = useState(3650);
	const [issueCollapsed, setIssueCollapsed] = useState(false);
	const [issuedLink, setIssuedLink] = useState<{
		user: UserRow;
		token: string;
		expiresAt: string | null;
	} | null>(null);

	const generateIssueLink = useCallback(
		(target: UserRow, days: number) => {
			issueTokenMutation.mutate(
				{ id: target.id, days },
				{
					onSuccess: (data) => {
						setIssuedLink({ user: target, token: data.token, expiresAt: data.expiresAt });
					},
				},
			);
		},
		[issueTokenMutation.mutate],
	);

	function closeIssueDialog() {
		setIssueTarget(null);
		setIssuedLink(null);
	}

	const filtered = users;
	const excelRows = useMemo(() => userExcelRows(filtered), [filtered]);

	const columns = useMemo(
		() =>
			userColumns({
				onView: dialogs.setViewing,
				onEdit: dialogs.setEditing,
				onDelete: dialogs.setPendingDelete,
				onIssueToken: (row) => {
					setIssueDays(3650);
					setIssueCollapsed(false);
					setIssuedLink(null);
					setIssueTarget(row);
					generateIssueLink(row, 3650);
				},
				onSessions: setSessionTarget,
				onUnlock: (row) => unlockMutation.mutate(row.id),
			}),
		[dialogs, generateIssueLink, unlockMutation],
	);
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: filtered,
		prefKey: "settings.users",
		manualPagination: true,
		rowCount: usersQuery.data?.total ?? 0,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	const stats: StatItem[] = useMemo(
		() => [
			{
				key: "total",
				label: "用户总数",
				value: usersQuery.data?.stats.total ?? 0,
				description: "账号由登录服务管理,这里只读",
				Icon: Users,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "人",
			},
			{
				key: "assigned",
				label: "已分配角色",
				value: usersQuery.data?.stats.assigned ?? 0,
				description: "没有角色的人看不到任何菜单",
				Icon: UserCheck,
				tone: "bg-hue-emerald-soft text-hue-emerald-fg",
				unit: "人",
			},
			{
				key: "depts",
				label: "部门数",
				value: departmentOptions.length,
				description: "组织架构(在「部门管理」里维护)",
				Icon: Building2,
				tone: "bg-hue-violet-soft text-hue-violet-fg",
				unit: "个",
			},
		],
		[usersQuery.data, departmentOptions.length],
	);

	return (
		<PageFrame>
			<PageHeader
				title="用户管理"
				description="账号由登录服务管理;这一页改姓名 / 邮箱并分配「全局角色」(与部门无关)。「外链」为账号签发长期演示 token。"
				actions={
					<div className="flex flex-wrap items-center gap-2">
						<RefreshButton busy={usersQuery.isFetching} onClick={() => void usersQuery.refetch()} />
						<Button size="sm" onClick={() => dialogs.openCreate()}>
							<Plus className="size-3.5" />
							新增用户
						</Button>
					</div>
				}
			/>

			{usersQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(value) => {
					setKeyword(value);
					table.setPageIndex(0);
				}}
				searchPlaceholder="搜索姓名 / 邮箱…"
				actions={
					<>
						<Select
							items={STATUS_FILTERS}
							value={statusFilter}
							onValueChange={(value) => {
								setStatusFilter(value as typeof statusFilter);
								table.setPageIndex(0);
							}}
						>
							<SelectTrigger size="sm" className="w-28" aria-label="按状态筛选">
								<SelectValue />
							</SelectTrigger>
							<SelectContent>
								{STATUS_FILTERS.map((item) => (
									<SelectItem key={item.value} value={item.value}>
										{item.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<ExcelExportButton
							columns={USER_EXCEL_COLUMNS}
							rows={excelRows}
							total={usersQuery.data?.total ?? 0}
							fileName="用户"
							loadRows={async () =>
								userExcelRows(
									(await queryClient.fetchQuery(trpc.user.list.queryOptions())).filter((row) =>
										matchKeyword([row.name, row.email], keyword),
									),
								)
							}
						/>
						<ExcelImportButton
							title="导入用户"
							description="一行 = 一个账号(邮箱是业务键),「只建不改」:邮箱已存在的行会跳过并报出来。导出的文件回导时要手补「初始密码」列(密码是散列的,导不出来)。"
							fields={USER_IMPORT_FIELDS}
							fileNamePrefix="用户导入模板"
							onImport={(importRows) => importMutation.mutateAsync({ rows: importRows })}
						/>
					</>
				}
			/>

			<LedgerCard
				title="用户台账"
				Icon={Users}
				count={usersQuery.data?.total ?? 0}
				total={usersQuery.data?.total ?? 0}
				busy={usersQuery.isFetching}
				showSkeleton={usersQuery.isPending}
				emptyText={usersQuery.isError ? "读取失败,请重试" : "没有符合条件的用户"}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			<SettingsUsersDetail
				row={dialogs.viewing}
				open={dialogs.viewingOpen}
				onOpenChange={(next) => {
					if (!next) dialogs.setViewing(null);
				}}
				onEdit={(row) => {
					dialogs.openEdit(row);
				}}
			/>

			<SettingsUsersForm
				user={dialogs.editing}
				creating={dialogs.editing === null}
				open={dialogs.formOpen}
				pending={createMutation.isPending || updateMutation.isPending || resetPasswordMutation.isPending}
				roles={roles}
				departments={departmentOptions}
				onOpenChange={(next) => {
					if (next) return;
					dialogs.setCreateOpen(false);
					dialogs.setEditing(null);
				}}
				onSubmit={(payload: UserFormPayload) => {
					if (dialogs.editing) {
						const id = dialogs.editing.id;
						updateMutation.mutate(
							{
								id,
								name: payload.name,
								email: payload.email,
								phone: payload.phone,
								image: payload.image,
								status: payload.status,
								emailVerified: payload.emailVerified,
								roleIds: payload.roleIds,
								departmentIds: payload.departmentIds,
							},
							{
								onSuccess: () => {
									if (payload.password) resetPasswordMutation.mutate({ id, password: payload.password });
								},
							},
						);
					} else {
						createMutation.mutate({
							name: payload.name,
							email: payload.email,
							password: payload.password,
						});
					}
				}}
			/>

			<Dialog open={issueTarget !== null} onOpenChange={(next) => (next ? undefined : closeIssueDialog())}>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-lg`}>
					<DialogHeader>
						<DialogTitle>演示外链</DialogTitle>
						<DialogDescription>
							该链接等同「{issueTarget?.name ?? ""}」的登录态,权限由角色决定;重新生成、停用或删除账号后立即失效。
						</DialogDescription>
					</DialogHeader>
					<DialogBody className="flex flex-col gap-3">
						<div className="flex items-center justify-between gap-3 text-sm">
							<span className="font-medium">有效期</span>
							<Select
								items={TOKEN_DAYS}
								value={String(issueDays)}
								disabled={issueTokenMutation.isPending}
								onValueChange={(value) => {
									const days = Number(value);
									setIssueDays(days);
									if (issueTarget) generateIssueLink(issueTarget, days);
								}}
							>
								<SelectTrigger size="sm" className="w-28" aria-label="外链有效期">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{TOKEN_DAYS.map((item) => (
										<SelectItem key={item.value} value={item.value}>
											{item.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</div>
						<div className="flex items-center justify-between gap-3 text-sm">
							<span className="font-medium">左侧菜单默认收起</span>
							<Switch
								aria-label="左侧菜单默认收起"
								checked={issueCollapsed}
								onCheckedChange={(next) => {
									setIssueCollapsed(next);
								}}
							/>
						</div>
						<div className="flex flex-col gap-1.5 border-t border-border pt-3">
							{issuedLink ? (
								<>
									<Input
										readOnly
										aria-label="外链地址"
										value={buildIssueUrl(issuedLink.token, issuedLink.user.id, issueCollapsed)}
										className="font-mono text-xs"
										onFocus={(event) => event.currentTarget.select()}
									/>
									<p className="text-xs text-muted-foreground">
										有效期至:{formatLocalMinute(issuedLink.expiresAt) || "长期有效"}
									</p>
								</>
							) : (
								<p className="py-2 text-sm text-muted-foreground">
									{issueTokenMutation.isPending ? "生成中…" : "生成失败,重新选择有效期或关闭后重试"}
								</p>
							)}
						</div>
					</DialogBody>
					<DialogFooter>
						<Button
							disabled={!issuedLink}
							onClick={() => {
								if (!issuedLink) return;
								void navigator.clipboard
									.writeText(buildIssueUrl(issuedLink.token, issuedLink.user.id, issueCollapsed))
									.then(
										() => {
											toast.success("外链已复制");
											closeIssueDialog();
										},
										() => toast.error("复制失败,请手动选中复制"),
									);
							}}
						>
							复制并关闭
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>

			<UserSessionsDialog user={sessionTarget} onClose={() => setSessionTarget(null)} />

			<ConfirmDialog
				open={dialogs.confirmOpen}
				onOpenChange={dialogs.closeConfirm}
				title="删除账号"
				description={`确认删除「${dialogs.pendingDelete?.email ?? ""}」?会同时清掉它的登录会话、密码记录、部门成员关系与角色分配(账号行保留为「已删除」,审计留痕)。`}
				isPending={deleteMutation.isPending}
				longPress
				onConfirm={() => {
					if (dialogs.pendingDelete) deleteMutation.mutate({ ids: [dialogs.pendingDelete.id] });
				}}
			/>
		</PageFrame>
	);
}
