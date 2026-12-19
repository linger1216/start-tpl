import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { CheckCircle2, CirclePause, type LucideIcon, Pencil, Plus, Trash2 } from "lucide-react";
import { type ComponentType, type ReactNode, useDeferredValue, useEffect, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { ColumnToggle } from "#/components/modules/shared/column-toggle";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { DeleteImpactDialog } from "#/components/modules/shared/delete-impact-dialog";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { StatCards } from "#/components/modules/shared/stat-cards";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonDetail } from "#/components/ui/skeleton";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useHasPerm } from "#/hooks/use-perms";
import { type DataDeleteImpactTarget, type DataResource, dataApi } from "#/lib/api/data-system";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { CatalogCard, CatalogCardSkeletons, type CatalogMetric } from "./catalog-card";
import { DataReferenceCard } from "./reference-card";

type Row = { id: string; status: 0 | 1; canManage?: boolean; updatedAt?: string };

export type DataEditorProps<T, TInput> = {
	initial: T | null;
	/** 新建时带过来的预填值(如数据源/治理的 id),由数据流程页的「未配置」节点传入。 */
	prefill?: string;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSave: (input: TInput) => void;
};

export type DataCardConfig<T> = {
	icon: (row: T) => LucideIcon;
	badges?: (row: T) => ReactNode;
	summary: (row: T) => ReactNode;
	metrics: (row: T) => CatalogMetric[];
	footer?: (row: T) => ReactNode;
};

type DataPageProps<T extends Row, TInput> = {
	title: string;
	description: string;
	Icon: LucideIcon;
	permission: string;
	resource: DataResource<T, TInput>;
	getName: (row: T) => string;
	columns: Array<{ key: string; label: string; render: (row: T) => ReactNode }>;
	/** 是否在字段列前再加一列「名称」;主体档案按类型字段展示时不需要。 */
	showNameColumn?: boolean;
	/** 清单上方的提示条(如主体档案正在建档的进度)。 */
	notice?: ReactNode;
	Editor: ComponentType<DataEditorProps<T, TInput>>;
	/** 保存成功后额外刷新(如主体档案改了类型字段定义)。 */
	onSaved?: () => void;
	/** 详情弹窗;用 onDetails 跳到独立页面时可以不给。 */
	Details?: ComponentType<{ record: T }>;
	/** 详情不复用弹窗,交给调用方跳转自己的详情页。 */
	onDetails?: (row: T) => void;
	/** 点整行也走详情(接 onDetails 或打开详情弹窗)。 */
	onRowClick?: (row: T) => void;
	subjectTypeFilter?: boolean;
	/** 有这些选项时,类型筛选渲染成中文下拉,而不是输入编码。 */
	subjectTypeOptions?: Array<{ value: string; label: string }>;
	/** 类型筛选改成一排页签(主体档案按类型分页浏览)。 */
	typeTabs?: boolean;
	extraAction?: (row: T) => ReactNode;
	/** 页头按钮区,渲染在「新建」之前;用于页面级动作(如导入/导出配置)。 */
	headerActions?: ReactNode;
	/** 从 URL 的 `?open=` 传进来的记录 id;打开它的详情,关闭时清掉该参数。 */
	openId?: string;
	/** 清单的初始筛选(如 `?subjectType=person`),与工具条里的输入框同步。 */
	initialSubjectType?: string;
	/** 从 `?create=` 进来时直接打开新建弹窗,并把 id 作为预填值交给编辑器。 */
	createId?: string;
	/** 详情弹窗的更宽一档(含关系图等宽内容时用)。 */
	detailSizeClass?: string;
	/** 删除前展示引用关系与后果预检的数据系统对象类型。 */
	impactTarget?: DataDeleteImpactTarget;
	/** 提供时以卡片栅格展示清单，与主体档案的类型卡片保持同一套骨架。 */
	card?: DataCardConfig<T>;
	/** 清单上方的业务筛选区(如档案字段筛选)。 */
	filterBar?: ReactNode;
	/** 业务筛选传给列表接口的查询串。 */
	filters?: string;
};

export function DataResourcePage<T extends Row, TInput>({
	title,
	description,
	Icon,
	permission,
	resource,
	getName,
	columns,
	showNameColumn = true,
	notice,
	Editor,
	onSaved,
	Details,
	onDetails,
	onRowClick,
	subjectTypeFilter,
	subjectTypeOptions,
	typeTabs,
	extraAction,
	headerActions,
	openId,
	initialSubjectType,
	createId,
	detailSizeClass,
	impactTarget,
	card,
	filterBar,
	filters,
}: DataPageProps<T, TInput>) {
	const client = useQueryClient();
	const navigate = useNavigate();
	const canAdd = useHasPerm(`sys:${permission}:add`);
	const canEdit = useHasPerm(`sys:${permission}:edit`);
	const canRemove = useHasPerm(`sys:${permission}:remove`);
	const defaultPageSize = usePageSize();
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [keyword, setKeyword] = useState("");
	const [subjectType, setSubjectType] = useState(initialSubjectType ?? "");
	const deferredFilters = useDeferredValue(filters);
	const [form, setForm] = useState<{ id?: string } | null>(null);
	const [viewing, setViewing] = useState<T | null>(null);
	const [deleting, setDeleting] = useState<T | null>(null);
	// 数据流程页点「未配置」节点会带 `?create=<id>` 进来,直接打开新建弹窗。
	const [createConsumed, setCreateConsumed] = useState(false);
	// biome-ignore lint/correctness/useExhaustiveDependencies: 一次性动作,createConsumed 已经防重
	useEffect(() => {
		if (!createId || createConsumed || !canAdd) return;
		setCreateConsumed(true);
		save.reset();
		setViewing(null);
		setForm({});
	}, [createId, createConsumed, canAdd]);
	const list = useQuery({
		...resource.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: useDeferredValue(keyword.trim()),
			subjectType: useDeferredValue(subjectType.trim()),
			filters: deferredFilters?.trim() || undefined,
		}),
		placeholderData: keepPreviousData,
	});
	useEffect(() => {
		if (filters === undefined) return;
		setPagination((previous) => (previous.pageIndex === 0 ? previous : { ...previous, pageIndex: 0 }));
	}, [filters]);
	// `?open=` 的记录和点「详情」打开的走同一条详情查询:谁在前面用谁。
	const details = useQuery(resource.detail.queryOptions(form?.id ?? viewing?.id ?? openId ?? ""));
	const impactQuery = useQuery({
		...dataApi.deleteImpact.queryOptions(impactTarget ?? "data_source", deleting ? [deleting.id] : []),
		enabled: Boolean(deleting && impactTarget),
	});
	const rows = list.data?.rows ?? [];
	const total = list.data?.total ?? 0;
	const invalidate = () => client.invalidateQueries({ queryKey: resource.queryKey });
	const save = useMutation({
		...resource.save.mutationOptions(),
		onSuccess: async () => {
			setForm(null);
			if (createId) void navigate({ to: ".", search: {}, replace: true });
			await invalidate();
			onSaved?.();
			toast.success("已保存");
		},
	});
	const remove = useMutation({
		...resource.remove.mutationOptions(),
		onSuccess: async () => {
			setDeleting(null);
			if (rows.length === 1 && pagination.pageIndex > 0) {
				setPagination((prev) => ({ ...prev, pageIndex: prev.pageIndex - 1 }));
			}
			await invalidate();
			toast.success("已删除");
		},
		onError: toastApiError,
	});

	function openEditor(id?: string) {
		save.reset();
		setViewing(null);
		setForm({ id });
	}

	const col = createAppColumnHelper<T>();
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns: [
			...(showNameColumn
				? [col.display({ id: "name", header: "名称", cell: ({ row }) => getName(row.original) })]
				: []),
			...columns.map((column) =>
				col.display({ id: column.key, header: column.label, cell: ({ row }) => column.render(row.original) }),
			),
			col.display({
				id: "status",
				header: "状态",
				cell: ({ row }) => <DataStatus value={row.original.status} />,
			}),
			col.display({
				id: "actions",
				header: "操作",
				enableHiding: false,
				cell: ({ row }) => (
					<div className="flex items-center gap-3">
						<ActionButton onClick={() => (onDetails ? onDetails(row.original) : setViewing(row.original))}>
							详情
						</ActionButton>
						{extraAction?.(row.original)}
						{canEdit && row.original.canManage !== false ? (
							<ActionButton onClick={() => openEditor(row.original.id)}>编辑</ActionButton>
						) : null}
						{canRemove && row.original.canManage !== false ? (
							<ActionButton tone="danger" onClick={() => setDeleting(row.original)}>
								删除
							</ActionButton>
						) : null}
					</div>
				),
			}),
		],
		data: rows,
		getRowId: (row) => row.id,
		prefKey: permission,
		manualPagination: true,
		rowCount: total,
		state: { pagination },
		onPaginationChange: setPagination,
	});
	const enabled = rows.filter((row) => row.status === 1).length;
	const editing = form?.id ? details.data : null;
	const detailError = details.isError ? toApiError(details.error).message : null;

	return (
		<PageFrame>
			<PageHeader
				title={title}
				description={description}
				actions={
					<div className="flex flex-wrap items-center gap-2">
						{headerActions}
						<RefreshButton busy={list.isFetching} onClick={() => void list.refetch()} />
						{canAdd ? (
							<Button size="sm" onClick={() => openEditor()}>
								<Plus className="size-3.5" /> 新建
							</Button>
						) : null}
					</div>
				}
			/>
			<StatCards
				items={[
					{
						key: "total",
						label: "匹配记录",
						value: list.isError ? "—" : total,
						Icon,
						tone: "bg-hue-blue-soft text-hue-blue-fg",
					},
					{
						key: "enabled",
						label: "本页启用",
						value: enabled,
						Icon: CheckCircle2,
						tone: "bg-hue-teal-soft text-hue-teal-fg",
					},
					{
						key: "disabled",
						label: "本页停用",
						value: rows.length - enabled,
						Icon: CirclePause,
						tone: "bg-hue-amber-soft text-hue-amber-fg",
					},
				]}
			/>
			{subjectTypeOptions && typeTabs ? (
				<Tabs
					variant="card"
					value={subjectType || "all"}
					onValueChange={(next) => {
						setSubjectType(next === "all" ? "" : next);
						table.setPageIndex(0);
					}}
				>
					<TabsList>
						<TabsTrigger value="all">全部</TabsTrigger>
						{subjectTypeOptions.map((option) => (
							<TabsTrigger key={option.value} value={option.value}>
								{option.label}
							</TabsTrigger>
						))}
					</TabsList>
				</Tabs>
			) : null}
			<LedgerToolbar
				search={keyword}
				searchPlaceholder="搜索名称"
				onSearchChange={(next) => {
					setKeyword(next);
					table.setPageIndex(0);
				}}
				actions={
					<>
						{subjectTypeOptions && !typeTabs ? (
							<div className="w-40">
								<Select
									value={subjectTypeValues(subjectTypeOptions, subjectType)}
									onValueChange={(next) => {
										setSubjectType(next ?? "");
										table.setPageIndex(0);
									}}
								>
									<SelectTrigger aria-label="筛选主体类型" className="h-8 w-full min-w-0">
										<SelectValue>
											{subjectTypeOptions.find((option) => option.value === subjectType)?.label ?? "全部类型"}
										</SelectValue>
									</SelectTrigger>
									<SelectContent>
										<SelectItem value="">全部类型</SelectItem>
										{subjectTypeOptions.map((option) => (
											<SelectItem key={option.value} value={option.value}>
												{option.label}
											</SelectItem>
										))}
									</SelectContent>
								</Select>
							</div>
						) : null}
						{subjectTypeFilter && !subjectTypeOptions ? (
							<Input
								aria-label="筛选主体类型"
								placeholder="按主体类型筛选"
								className="h-8 w-48"
								value={subjectType}
								onChange={(event) => {
									setSubjectType(event.target.value);
									table.setPageIndex(0);
								}}
							/>
						) : null}
						{!card ? <ColumnToggle table={table} onPersist={persistColumns} /> : null}
					</>
				}
			/>
			{filterBar}
			{list.isError ? <Alert variant="danger">{toApiError(list.error).message}</Alert> : null}
			{notice}
			{card ? (
				list.isPending && rows.length === 0 ? (
					<CatalogCardSkeletons />
				) : list.isError && rows.length === 0 ? null : rows.length === 0 ? (
					<div className="rounded-card border border-dashed border-border-strong bg-card px-4 py-12 text-center text-sm text-muted-foreground">
						暂无匹配记录
					</div>
				) : (
					<>
						<div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
							{rows.map((row) => (
								<CatalogCard
									key={row.id}
									title={getName(row)}
									icon={card.icon(row)}
									badges={card.badges?.(row)}
									summary={card.summary(row)}
									metrics={card.metrics(row)}
									footer={card.footer?.(row)}
									onOpen={() => (onRowClick ? onRowClick(row) : onDetails ? onDetails(row) : setViewing(row))}
									actions={
										<>
											{extraAction?.(row)}
											{canEdit && row.canManage !== false ? (
												<ActionIconButton label={`编辑${getName(row)}`} onClick={() => openEditor(row.id)}>
													<Pencil className="size-3.5" />
												</ActionIconButton>
											) : null}
											{canRemove && row.canManage !== false ? (
												<ActionIconButton label={`删除${getName(row)}`} tone="danger" onClick={() => setDeleting(row)}>
													<Trash2 className="size-3.5" />
												</ActionIconButton>
											) : null}
										</>
									}
								/>
							))}
						</div>
						<div className="shrink-0 border-t border-border pt-1">
							<PaginationControl
								page={pagination.pageIndex + 1}
								pageSize={pagination.pageSize}
								total={total}
								onPageChange={(next) => setPagination((prev) => ({ ...prev, pageIndex: next - 1 }))}
							/>
						</div>
					</>
				)
			) : (
				<LedgerCard
					title={`${title}清单`}
					Icon={Icon}
					count={total}
					total={total}
					busy={list.isFetching}
					showSkeleton={list.isPending}
					emptyText={list.isError ? "读取失败" : "暂无匹配记录"}
					table={table}
					onColumnSizingChange={persistColumnSizing}
					onRowClick={onRowClick}
				/>
			)}

			{form && (!form.id || editing) ? (
				<Editor
					key={form.id ?? "new"}
					initial={editing ?? null}
					prefill={createId ?? initialSubjectType}
					pending={save.isPending}
					error={save.isError ? toApiError(save.error).message : null}
					onCancel={() => {
						setForm(null);
						if (createId) void navigate({ to: ".", search: {}, replace: true });
					}}
					onSave={(input) => save.mutate({ id: form.id, input })}
				/>
			) : null}
			{Details && (viewing || openId || (form?.id && !editing)) ? (
				<DetailDialog
					open
					title={viewing ? getName(viewing) : details.data ? getName(details.data) : "详情"}
					tag={details.data ? <DataStatus value={details.data.status} /> : null}
					meta={details.data ? { id: details.data.id, updatedAt: details.data.updatedAt } : undefined}
					sizeClass={detailSizeClass}
					onOpenChange={(open) => {
						if (open) return;
						setViewing(null);
						setForm(null);
						// 详情是从 `?open=` 打开的,关闭时把参数清掉,免得刷新后又弹出来。
						if (openId) void navigate({ to: ".", search: {}, replace: true });
					}}
					onEdit={
						details.data && canEdit && details.data.canManage !== false ? () => openEditor(details.data?.id) : undefined
					}
				>
					{details.data ? (
						<>
							<Details record={details.data} />
							{impactTarget ? <DataReferenceCard target={impactTarget} id={details.data.id} /> : null}
						</>
					) : detailError ? (
						<Alert variant="danger">{detailError}</Alert>
					) : (
						<SkeletonDetail rows={5} />
					)}
				</DetailDialog>
			) : null}
			{impactTarget ? (
				<DeleteImpactDialog
					longPress
					open={Boolean(deleting)}
					onOpenChange={(open) => {
						if (!open && !remove.isPending) setDeleting(null);
					}}
					title={deleting ? `删除「${getName(deleting)}」？` : "删除记录"}
					impact={impactQuery.data}
					loading={impactQuery.isPending}
					error={impactQuery.isError ? toApiError(impactQuery.error).message : null}
					onRetry={() => void impactQuery.refetch()}
					pending={remove.isPending}
					onConfirm={({ force, choice }) => {
						if (deleting) remove.mutate({ id: deleting.id, force, choice });
					}}
				/>
			) : (
				<ConfirmDialog
					longPress
					open={Boolean(deleting)}
					onOpenChange={(open) => {
						if (!open && !remove.isPending) setDeleting(null);
					}}
					title={deleting ? `删除「${getName(deleting)}」？` : "删除记录"}
					description="删除后，该记录将退出当前清单。"
					isPending={remove.isPending}
					onConfirm={() => {
						if (deleting) remove.mutate(deleting.id);
					}}
				/>
			)}
		</PageFrame>
	);
}

export function DataStatus({ value }: { value: 0 | 1 }) {
	return value === 1 ? (
		<Tag variant="outline" className="border-transparent bg-hue-teal-soft text-hue-teal-fg">
			启用
		</Tag>
	) : (
		<Tag variant="outline" className="text-muted-foreground">
			停用
		</Tag>
	);
}

/** URL 里的类型值可能已经不存在,下拉只认当前选项;不认时显示「全部类型」。 */
function subjectTypeValues(options: Array<{ value: string }>, value?: string): string {
	return value && options.some((option) => option.value === value) ? value : "";
}
