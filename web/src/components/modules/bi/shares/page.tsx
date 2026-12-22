import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Forward, Inbox, Lock, Plus, Send } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { ColumnToggle } from "#/components/modules/shared/column-toggle";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { timeColumn } from "#/components/modules/shared/table-kit";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { RefreshButton } from "#/components/ui/refresh-button";
import { SkeletonCards } from "#/components/ui/skeleton";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useHasPerm } from "#/hooks/use-perms";
import { biApi, type CreateShareInput, type ShareRow } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { BiCommentDialog } from "./comment-dialog";
import { BiShareGranteeDialog } from "./grantee-dialog";
import {
	isShareTargetType,
	type ShareTargetRef,
	sharePermissionAllowsForward,
	shareRecipientLabel,
	shareRowMatchesKeyword,
	shareTargetRefFromRow,
	shareTargetTypeLabel,
} from "./model";
import { BiShareForm } from "./share-form";
import { SharePermissionTag, ShareTargetLink, ShareTargetTypeTag, ShareUserCell } from "./shared";

const columnHelper = createAppColumnHelper<ShareRow>();

type ShareDirection = "from" | "to";

function emptyShareRowsText(
	direction: ShareDirection,
	hasKeyword: boolean,
	hasError: boolean,
	canAdd: boolean,
): string {
	if (hasError) return "读取失败，请重试";
	if (hasKeyword) return "没有匹配的分享";
	if (direction === "from") {
		return canAdd ? "还没有发出分享，点「发起分享」把指标、报表或报告分享给同事" : "还没有发出分享";
	}
	return "还没有收到分享，同事分享给你后会出现在这里";
}

function buildFromShareColumns({
	canRemove,
	busyId,
	onGrantees,
	onComment,
	onRevoke,
}: {
	canRemove: boolean;
	busyId: string | null;
	onGrantees: (row: ShareRow) => void;
	onComment: (row: ShareRow) => void;
	onRevoke: (row: ShareRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("targetType", {
			header: "目标类型",
			sortFn: "text",
			size: 96,
			cell: (ctx) => <ShareTargetTypeTag value={ctx.getValue()} />,
		}),
		columnHelper.display({
			id: "targetName",
			header: "目标名称",
			size: 220,
			cell: (ctx) => {
				const row = ctx.row.original;
				return <ShareTargetLink targetType={row.targetType} targetId={row.targetId} targetName={row.targetName} />;
			},
		}),
		columnHelper.display({
			id: "toUser",
			header: "接收人",
			size: 200,
			cell: (ctx) => <ShareUserCell user={ctx.row.original.toUser} emptyLabel="链接分享" />,
		}),
		columnHelper.accessor("permission", {
			header: "权限",
			sortFn: "text",
			size: 112,
			cell: (ctx) => <SharePermissionTag value={ctx.getValue()} />,
		}),
		columnHelper.display({
			id: "childCount",
			header: "子分享数",
			size: 92,
			cell: (ctx) => {
				const count = ctx.row.original.childCount ?? 0;
				return (
					<span className="block text-right text-xs tabular-nums text-muted-foreground" title={`${count} 条子分享`}>
						{count}
					</span>
				);
			},
		}),
		timeColumn<ShareRow>("createdAt", { header: "分享时间", size: 140 }),
		columnHelper.display({
			id: "__actions",
			header: "操作",
			enableHiding: false,
			size: 204,
			cell: (ctx) => {
				const row = ctx.row.original;
				const busy = busyId === row.id;
				return (
					<div className="flex flex-wrap items-center gap-3">
						<ActionButton disabled={busy} onClick={() => onGrantees(row)}>
							接收人管理
						</ActionButton>
						<ActionButton disabled={busy} onClick={() => onComment(row)}>
							评论
						</ActionButton>
						{canRemove ? (
							<ActionButton tone="danger" disabled={busy} onClick={() => onRevoke(row)}>
								撤销
							</ActionButton>
						) : null}
					</div>
				);
			},
		}),
	]);
}

function buildToShareColumns({
	canAdd,
	busyId,
	onView,
	onComment,
	onForward,
}: {
	canAdd: boolean;
	busyId: string | null;
	onView: (row: ShareRow) => void;
	onComment: (row: ShareRow) => void;
	onForward: (row: ShareRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("targetType", {
			header: "目标类型",
			sortFn: "text",
			size: 96,
			cell: (ctx) => <ShareTargetTypeTag value={ctx.getValue()} />,
		}),
		columnHelper.display({
			id: "targetName",
			header: "目标名称",
			size: 220,
			cell: (ctx) => {
				const row = ctx.row.original;
				return <ShareTargetLink targetType={row.targetType} targetId={row.targetId} targetName={row.targetName} />;
			},
		}),
		columnHelper.display({
			id: "fromUser",
			header: "分享人",
			size: 200,
			cell: (ctx) => <ShareUserCell user={ctx.row.original.fromUser} emptyLabel="未知分享人" />,
		}),
		columnHelper.accessor("permission", {
			header: "权限",
			sortFn: "text",
			size: 112,
			cell: (ctx) => <SharePermissionTag value={ctx.getValue()} />,
		}),
		timeColumn<ShareRow>("createdAt", { header: "分享时间", size: 140 }),
		columnHelper.display({
			id: "__actions",
			header: "操作",
			enableHiding: false,
			size: 196,
			cell: (ctx) => {
				const row = ctx.row.original;
				const busy = busyId === row.id;
				const allowsForward = sharePermissionAllowsForward(row.permission);
				return (
					<div className="flex flex-wrap items-center gap-3">
						<ActionButton disabled={busy} onClick={() => onView(row)}>
							查看
						</ActionButton>
						<ActionButton disabled={busy} onClick={() => onComment(row)}>
							评论
						</ActionButton>
						{canAdd ? (
							allowsForward ? (
								<ActionButton disabled={busy} onClick={() => onForward(row)}>
									继续转发
								</ActionButton>
							) : (
								<ActionButton disabled title="分享人未允许二次转发">
									继续转发
								</ActionButton>
							)
						) : null}
					</div>
				);
			},
		}),
	]);
}

/** 报表报告 ▸ 分享协作:查看我发出的 / 收到的分享,发起分享、继续转发、接收人管理与评论协作。 */
export function BiSharesPage() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const defaultPageSize = usePageSize();
	const canAdd = useHasPerm("sys:bi_share:add");
	const canRemove = useHasPerm("sys:bi_share:remove");

	const [direction, setDirection] = useState<ShareDirection>("from");
	const [keyword, setKeyword] = useState("");
	const [fromPagination, setFromPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [toPagination, setToPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [shareForm, setShareForm] = useState<{ parent: ShareRow | null } | null>(null);
	const [granteeTarget, setGranteeTarget] = useState<ShareTargetRef | null>(null);
	const [commentTarget, setCommentTarget] = useState<ShareTargetRef | null>(null);
	const [pendingRevoke, setPendingRevoke] = useState<ShareRow | null>(null);

	const fromQuery = useQuery(biApi.shares.list.queryOptions({ direction: "from" }));
	const toQuery = useQuery(biApi.shares.list.queryOptions({ direction: "to" }));
	const fromRows = fromQuery.data ?? [];
	const toRows = toQuery.data ?? [];
	const activeQuery = direction === "from" ? fromQuery : toQuery;

	const filteredFromRows = useMemo(
		() => fromRows.filter((row) => shareRowMatchesKeyword(row, keyword)),
		[fromRows, keyword],
	);
	const filteredToRows = useMemo(() => toRows.filter((row) => shareRowMatchesKeyword(row, keyword)), [toRows, keyword]);
	const activeRows = direction === "from" ? filteredFromRows : filteredToRows;

	useEffect(() => {
		const lastPage = Math.max(0, Math.ceil(filteredFromRows.length / fromPagination.pageSize) - 1);
		if (fromPagination.pageIndex > lastPage) {
			setFromPagination((current) => ({ ...current, pageIndex: lastPage }));
		}
	}, [filteredFromRows.length, fromPagination.pageIndex, fromPagination.pageSize]);

	useEffect(() => {
		const lastPage = Math.max(0, Math.ceil(filteredToRows.length / toPagination.pageSize) - 1);
		if (toPagination.pageIndex > lastPage) {
			setToPagination((current) => ({ ...current, pageIndex: lastPage }));
		}
	}, [filteredToRows.length, toPagination.pageIndex, toPagination.pageSize]);

	const invalidateShareQueries = () => queryClient.invalidateQueries(biApi.shares.pathFilter());

	const createMutation = useMutation(
		biApi.shares.create.mutationOptions({
			onSuccess: async (created) => {
				await invalidateShareQueries();
				setShareForm(null);
				if (created.length === 0) {
					toast.info("没有新增分享", {
						description: "所选接收人可能已拥有该分享，或包含你自己。",
					});
					return;
				}
				toast.success(`已分享给 ${created.length} 位用户`);
			},
		}),
	);
	const removeMutation = useMutation(
		biApi.shares.remove.mutationOptions({
			onSuccess: async () => {
				await invalidateShareQueries();
				setPendingRevoke(null);
				toast.success("已撤销分享");
			},
			onError: (error) => {
				setPendingRevoke(null);
				toastApiError(error);
			},
		}),
	);

	const refreshing = fromQuery.isFetching || toQuery.isFetching;
	const statsLoading = fromQuery.isPending || toQuery.isPending;
	const statsError = fromQuery.isError || toQuery.isError;
	const stats: StatItem[] = useMemo(() => {
		const unavailable = statsError ? "—" : null;
		const currentRows = direction === "from" ? fromRows : toRows;
		const allowCount = currentRows.filter((row) => sharePermissionAllowsForward(row.permission)).length;
		const denyCount = currentRows.length - allowCount;
		const directionLabel = direction === "from" ? "我发出的分享" : "我收到的分享";
		return [
			{
				key: "from",
				label: "我发出的",
				value: unavailable ?? fromRows.length,
				description: "我分享给同事的记录",
				Icon: Send,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "条",
			},
			{
				key: "to",
				label: "我收到的",
				value: unavailable ?? toRows.length,
				description: "同事分享给我的记录",
				Icon: Inbox,
				tone: "bg-hue-violet-soft text-hue-violet-fg",
				unit: "条",
			},
			{
				key: "allow",
				label: "可转发",
				value: unavailable ?? allowCount,
				description: `${directionLabel}中允许二次转发`,
				Icon: Forward,
				tone: "bg-hue-emerald-soft text-hue-emerald-fg",
				unit: "条",
			},
			{
				key: "deny",
				label: "不可转发",
				value: unavailable ?? denyCount,
				description: `${directionLabel}中不允许二次转发`,
				Icon: Lock,
				tone: "bg-hue-amber-soft text-hue-amber-fg",
				unit: "条",
			},
		];
	}, [direction, fromRows, toRows, statsError]);

	function changeShareDirection(next: string) {
		if (next !== "from" && next !== "to") return;
		setDirection(next);
	}

	function changeShareKeyword(next: string) {
		setKeyword(next);
		setFromPagination((current) => ({ ...current, pageIndex: 0 }));
		setToPagination((current) => ({ ...current, pageIndex: 0 }));
	}

	function refreshShareLists() {
		void Promise.all([fromQuery.refetch(), toQuery.refetch()]);
	}

	function openShareTarget(row: ShareRow) {
		if (!isShareTargetType(row.targetType) || !row.targetId) {
			toast.error("目标资源不可用，无法查看");
			return;
		}
		if (row.targetType === "REPORT") {
			void navigate({
				to: "/bi/reports/$reportId",
				params: { reportId: row.targetId },
				search: { mode: "preview" },
			});
			return;
		}
		if (row.targetType === "SHEET") {
			void navigate({
				to: "/bi/sheets/$sheetId",
				params: { sheetId: row.targetId },
				search: { mode: "preview" },
			});
			return;
		}
		void navigate({ to: "/bi/metrics" });
	}

	function openGranteeDialog(row: ShareRow) {
		const target = shareTargetRefFromRow(row);
		if (!target) {
			toast.error("目标资源不可用，无法查看接收人");
			return;
		}
		setGranteeTarget(target);
	}

	function openCommentDialog(row: ShareRow) {
		const target = shareTargetRefFromRow(row);
		if (!target) {
			toast.error("目标资源不可用，无法查看评论");
			return;
		}
		setCommentTarget(target);
	}

	function openShareForm(parent: ShareRow | null) {
		createMutation.reset();
		setShareForm({ parent });
	}

	const busyId = removeMutation.isPending ? (removeMutation.variables?.id ?? null) : null;
	const fromColumns = buildFromShareColumns({
		canRemove,
		busyId,
		onGrantees: openGranteeDialog,
		onComment: openCommentDialog,
		onRevoke: setPendingRevoke,
	});
	const toColumns = buildToShareColumns({
		canAdd,
		busyId,
		onView: openShareTarget,
		onComment: openCommentDialog,
		onForward: (row) => {
			if (!sharePermissionAllowsForward(row.permission)) return;
			openShareForm(row);
		},
	});
	const fromTable = useLedgerTable({
		columns: fromColumns,
		data: filteredFromRows,
		getRowId: (row) => row.id,
		prefKey: "bi.shares.from",
		state: { pagination: fromPagination },
		onPaginationChange: setFromPagination,
	});
	const toTable = useLedgerTable({
		columns: toColumns,
		data: filteredToRows,
		getRowId: (row) => row.id,
		prefKey: "bi.shares.to",
		state: { pagination: toPagination },
		onPaginationChange: setToPagination,
	});
	const activeTable = direction === "from" ? fromTable : toTable;
	const formError = createMutation.isError ? toApiError(createMutation.error).message : null;

	return (
		<PageFrame>
			<PageHeader
				title="分享协作"
				description="管理我发出的分享与同事分享给我的资源，支持继续转发、接收人管理与评论协作。"
			/>

			{statsLoading ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={changeShareKeyword}
				searchPlaceholder="搜索目标名称 / 接收人 / 分享人…"
				actions={
					<>
						<Tabs variant="segmented" className="gap-0" value={direction} onValueChange={changeShareDirection}>
							<TabsList aria-label="分享方向">
								<TabsTrigger value="from" count={fromRows.length}>
									我发出的
								</TabsTrigger>
								<TabsTrigger value="to" count={toRows.length}>
									我收到的
								</TabsTrigger>
							</TabsList>
						</Tabs>
						<ColumnToggle table={activeTable.table} onPersist={activeTable.persistColumns} />
						<RefreshButton busy={refreshing} onClick={refreshShareLists} />
						{canAdd ? (
							<Button type="button" size="sm" onClick={() => openShareForm(null)}>
								<Plus className="size-3.5" />
								发起分享
							</Button>
						) : null}
					</>
				}
			/>

			{activeQuery.isError ? <Alert variant="danger">{toApiError(activeQuery.error).message}</Alert> : null}

			<LedgerCard
				title={direction === "from" ? "我发出的分享" : "我收到的分享"}
				Icon={direction === "from" ? Send : Inbox}
				count={activeRows.length}
				total={activeRows.length}
				busy={activeQuery.isFetching}
				showSkeleton={activeQuery.isPending}
				emptyText={emptyShareRowsText(direction, keyword.trim().length > 0, activeQuery.isError, canAdd)}
				table={activeTable.table}
				onColumnSizingChange={activeTable.persistColumnSizing}
			/>

			{shareForm ? (
				<BiShareForm
					key={shareForm.parent?.id ?? "new-share"}
					parent={shareForm.parent}
					pending={createMutation.isPending}
					error={formError}
					onResetError={() => createMutation.reset()}
					onCancel={() => {
						if (createMutation.isPending) return;
						createMutation.reset();
						setShareForm(null);
					}}
					onSubmit={(input: CreateShareInput) => createMutation.mutate(input)}
				/>
			) : null}

			{granteeTarget ? (
				<BiShareGranteeDialog
					key={`${granteeTarget.targetType}:${granteeTarget.targetId}`}
					target={granteeTarget}
					canRemove={canRemove}
					onClose={() => setGranteeTarget(null)}
				/>
			) : null}

			{commentTarget ? (
				<BiCommentDialog
					key={`${commentTarget.targetType}:${commentTarget.targetId}`}
					target={commentTarget}
					onClose={() => setCommentTarget(null)}
				/>
			) : null}

			<ConfirmDialog
				open={pendingRevoke !== null}
				onOpenChange={(next) => {
					if (!next && !removeMutation.isPending) setPendingRevoke(null);
				}}
				title={pendingRevoke ? `撤销对「${pendingRevoke.targetName.trim() || "该资源"}」的分享？` : "撤销分享"}
				description={
					pendingRevoke
						? `撤销后，${shareRecipientLabel(pendingRevoke)}将无法继续访问该${shareTargetTypeLabel(pendingRevoke.targetType)}；由其转发的子分享也会一并失效。此操作不可撤销。`
						: ""
				}
				confirmText="撤销分享"
				pendingText="撤销中…"
				isPending={removeMutation.isPending}
				onConfirm={() => {
					if (pendingRevoke) removeMutation.mutate({ id: pendingRevoke.id });
				}}
			/>
		</PageFrame>
	);
}
