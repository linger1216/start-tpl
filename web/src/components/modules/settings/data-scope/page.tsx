import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Cable, FlaskConical, Plus, ShieldAlert, Users } from "lucide-react";
import { useMemo, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { SettingsDataScopeDetail } from "#/components/modules/settings/data-scope/detail";
import { type DataScopeFormPayload, SettingsDataScopeForm } from "#/components/modules/settings/data-scope/form";
import { SettingsDataScopePreviewDialog } from "#/components/modules/settings/data-scope/preview-dialog";
import { type DataScopeRow, dataScopeColumns } from "#/components/modules/settings/data-scope/table";
import { ColumnToggle } from "#/components/modules/shared/column-toggle";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { Button } from "#/components/ui/button";
import { RefreshButton } from "#/components/ui/refresh-button";
import { SkeletonCards } from "#/components/ui/skeleton";
import { useLedgerDialogs } from "#/hooks/use-ledger-dialogs";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { writeSuccess } from "#/hooks/use-ledger-write";
import { useHasPerm } from "#/hooks/use-perms";
import { toastApiError } from "#/lib/api/error";
import { useTRPC } from "#/lib/api/trpc-compat";
import { POLICY_STATUS, type PolicyStatus, policyStatusMeta } from "#/lib/data-scope-spec";
import { matchKeyword } from "#/lib/table";

/**
 * 系统设置 ▸ 数据范围 —— 行级可见范围(谁能看到哪张表的哪些行)。
 *
 * 与「权限」是两层东西:权限管**能不能调这个接口**(Casbin 的 `p, role:<id>, menu:<id>, access`),
 * 这张表管**调完之后能看见哪些行**。两层都要过,少一层没用。
 *
 * 规则的三档形态(整类可见 / `列 ∈ 插件(我)` / `主键 ∈ 插件(我, 资源)`)由值域插件决定;
 * 规则里**不存人**,存的是 `role:<id>` / `dept:<id>` / `user:<id>`,所以调岗换角色不用回刷规则。
 *
 * **写规则和开规则是两步**:新增 / 改过形态的规则落「启用」(2),引擎不加载它;
 * 行内点「预览」拿真实数据算一遍(`dataScope.trial`),行数对了再点「上线」—— 那时才影响系统。
 */
export function SettingsDataScopePage() {
	const trpc = useTRPC();
	const queryClient = useQueryClient();

	const [keyword, setKeyword] = useState("");
	// 四态弹窗(dialogs.viewing / dialogs.createOpen / dialogs.editing / dialogs.pendingDelete)收进统一钩子
	const dialogs = useLedgerDialogs<DataScopeRow>();
	const [creating, setCreating] = useState(false);
	const [previewing, setPreviewing] = useState<DataScopeRow | null>(null);

	const formOpen = dialogs.formOpen || creating;

	const canAdd = useHasPerm("sys:scope:add");
	const canEdit = useHasPerm("sys:scope:edit");
	const canRemove = useHasPerm("sys:scope:remove");
	const listQuery = useQuery({ ...trpc.dataScope.list.queryOptions(), placeholderData: keepPreviousData });
	const rows = (listQuery.data ?? []) as DataScopeRow[];

	const createMutation = useMutation(
		trpc.dataScope.create.mutationOptions({
			onSuccess: writeSuccess(() => queryClient.invalidateQueries(trpc.dataScope.pathFilter()), {
				close: () => setCreating(false),
				message: () => "已新增数据范围规则",
				description: () => "现在是「启用」,引擎还不加载它 —— 点这一行的「预览」算一遍,对了再「上线」。",
			}),
			onError: toastApiError,
		}),
	);

	const updateMutation = useMutation(
		trpc.dataScope.update.mutationOptions({
			onSuccess: async (data) => {
				await queryClient.invalidateQueries(trpc.dataScope.pathFilter());
				dialogs.setEditing(null);
				if (data.demoted) {
					toast.warning("形态改过了,规则退回「启用」", {
						description: "改完的和预览过的已经不是一回事 —— 再点「预览」算一次,对了再上线。",
					});
					return;
				}
				toast.success("已保存数据范围规则", { description: "缓存 30 秒内过期,之后按新规则筛行。" });
			},
			onError: toastApiError,
		}),
	);

	// 行内「启用 / 上线 / 停用」—— 走的还是 `update`,只挪 `status`(所以权限点仍是「编辑」)
	const statusMutation = useMutation(
		trpc.dataScope.update.mutationOptions({
			onSuccess: async (data) => {
				await queryClient.invalidateQueries(trpc.dataScope.pathFilter());
				const meta = policyStatusMeta(Number(data.status));
				toast.success(`已${meta.label}这条规则`, { description: meta.hint });
			},
			onError: toastApiError,
		}),
	);

	const removeMutation = useMutation(
		trpc.dataScope.remove.mutationOptions({
			onSuccess: writeSuccess(() => queryClient.invalidateQueries(trpc.dataScope.pathFilter()), {
				close: () => dialogs.setPendingDelete(null),
				message: () => "已删除数据范围规则",
			}),
			onError: toastApiError,
		}),
	);

	function handleSubmit(payload: DataScopeFormPayload) {
		if (creating) {
			createMutation.mutate(payload);
		} else if (dialogs.editing) {
			updateMutation.mutate({ id: dialogs.editing.id, ...payload });
		}
	}

	const filtered = useMemo(
		() =>
			rows.filter((row) =>
				matchKeyword(
					[row.subjectLabel, row.subject, row.resource, row.resourceLabel, row.remark, row.pluginKey ?? ""],
					keyword,
				),
			),
		[rows, keyword],
	);

	const callbacks = useMemo(
		() => ({
			onPreview: setPreviewing,
			onView: dialogs.setViewing,
			onEdit: (row: DataScopeRow) => {
				setCreating(false);
				dialogs.setEditing(row);
			},
			onDelete: dialogs.setPendingDelete,
			onStatus: (row: DataScopeRow, status: PolicyStatus) => statusMutation.mutate({ id: row.id, status }),
		}),
		[statusMutation, dialogs],
	);

	const columns = useMemo(
		() =>
			dataScopeColumns({
				onPreview: callbacks.onPreview,
				onView: callbacks.onView,
				onEdit: callbacks.onEdit,
				onDelete: callbacks.onDelete,
				onStatus: callbacks.onStatus,
				canEdit,
				canRemove,
				canStatus: canEdit,
			}),
		[callbacks, canEdit, canRemove],
	);

	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: filtered,
		getRowId: (row) => row.id,
		prefKey: "settings.data-scope",
	});

	const stats: StatItem[] = useMemo(
		() => [
			{
				key: "total",
				label: "规则总数",
				value: rows.length,
				description: "上线的才参与计算",
				Icon: ShieldAlert,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "条",
			},
			{
				key: "live",
				label: "已上线",
				value: rows.filter((row) => Number(row.status) === POLICY_STATUS.live).length,
				description: "一条上线的规则都没有 ⇒ 不筛行(所有人都看全部)",
				Icon: Users,
				tone: "bg-hue-teal-soft text-hue-teal-fg",
				unit: "条",
			},
			{
				key: "enabled",
				label: "启用未上线",
				value: rows.filter((row) => Number(row.status) === POLICY_STATUS.enabled).length,
				description: "新建 / 改过形态的都先落这儿,行内「预览」算对了再「上线」",
				Icon: FlaskConical,
				tone: "bg-hue-amber-soft text-hue-amber-fg",
				unit: "条",
			},
			{
				key: "resources",
				label: "覆盖资源表",
				value: new Set(rows.map((row) => row.resource)).size,
				description: "规则涉及的业务资源表数量",
				Icon: Cable,
				tone: "bg-hue-violet-soft text-hue-violet-fg",
				unit: "张",
			},
		],
		[rows],
	);

	return (
		<PageFrame>
			<PageHeader
				title="数据范围"
				description="系统设置 ▸ 数据范围:行级可见范围。规则说的是「谁 · 看哪张表的哪些行」,「哪些行」由值域插件算出来(<列 ∈ 插件(我)> 或 <主键 ∈ 插件(我)>);一条上线的规则都没有时不筛行。新增 / 改过形态的规则先落「启用」(引擎不加载),行内点「预览」算一遍,对了再「上线」。"
				actions={
					<div className="flex flex-wrap items-center gap-2">
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<Button
								size="sm"
								onClick={() => {
									dialogs.setEditing(null);
									setCreating(true);
								}}
							>
								<Plus className="size-3.5" />
								新增规则
							</Button>
						) : null}
					</div>
				}
			/>

			{listQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(value) => {
					setKeyword(value);
					table.setPageIndex(0);
				}}
				searchPlaceholder="搜索主体 / 资源表 / 说明…"
				actions={<ColumnToggle table={table} onPersist={persistColumns} />}
			/>

			<LedgerCard
				title="规则清单"
				Icon={ShieldAlert}
				count={filtered.length}
				busy={listQuery.isFetching}
				showSkeleton={listQuery.isPending}
				emptyText={
					listQuery.isError
						? "读取失败,请重试"
						: "还没有数据范围规则 —— 现在所有人看全部;要收范围就点右上角「新增规则」"
				}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			<SettingsDataScopeForm
				row={dialogs.editing}
				creating={creating}
				open={formOpen}
				pending={createMutation.isPending || updateMutation.isPending}
				onOpenChange={(next: boolean) => {
					if (!next) {
						dialogs.setEditing(null);
						setCreating(false);
					}
				}}
				onSubmit={handleSubmit}
			/>

			<SettingsDataScopeDetail
				row={dialogs.viewing}
				open={dialogs.viewing !== null}
				onOpenChange={(next) => {
					if (!next) dialogs.setViewing(null);
				}}
				onEdit={(row) => {
					dialogs.setViewing(null);
					setCreating(false);
					dialogs.setEditing(row);
				}}
			/>

			<SettingsDataScopePreviewDialog
				row={previewing}
				open={previewing !== null}
				onOpenChange={(next) => {
					if (!next) setPreviewing(null);
				}}
			/>

			<ConfirmDialog
				open={dialogs.pendingDelete !== null}
				onOpenChange={(next) => {
					if (!next) dialogs.setPendingDelete(null);
				}}
				title="删除数据范围规则"
				description={`确认删除「${dialogs.pendingDelete?.subjectLabel ?? ""} · ${dialogs.pendingDelete?.resourceLabel ?? ""}」这条规则?删掉之后这条范围就不再生效。`}
				isPending={removeMutation.isPending}
				onConfirm={() => dialogs.pendingDelete && removeMutation.mutate({ ids: [dialogs.pendingDelete.id] })}
			/>
		</PageFrame>
	);
}
