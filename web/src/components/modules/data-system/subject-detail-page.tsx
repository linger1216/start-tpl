import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ArrowLeft, History, Network, Pencil, Trash2 } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { DeleteImpactDialog } from "#/components/modules/shared/delete-impact-dialog";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Skeleton, SkeletonList, SkeletonText } from "#/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { Tooltip, TooltipContent, TooltipTrigger } from "#/components/ui/tooltip";
import { PageTitle } from "#/components/ui/typography";
import { useHasPerm } from "#/hooks/use-perms";
import { dataApi, type FieldValue, type SubjectProfileField } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { formatCoordinate } from "#/lib/geo";
import { maskValue } from "#/lib/mask";
import { formatLocalDateTime } from "#/lib/time";
import { cn } from "#/lib/utils";
import { arrayItemText, parseArrayCell } from "./array-cell";
import { fieldValueText } from "./editor-kit";
import { LinkedRecords } from "./linked-records";
import { FieldProvenance } from "./provenance";
import { DataReferenceCard } from "./reference-card";
import { SubjectMap, subjectLayerDotClass } from "./subject-map";
import { SubjectRelationsView } from "./subject-relations";
import { SubjectEditor } from "./subjects-page";

const SUBJECT_NAME_HISTORY = "subjectName";

/**
 * 档案详情独立页 —— 档案清单只列档案,数据都在这里看。
 *
 * 公共字段(人工维护的)直接铺在上面;各数据源写进来的扩展字段按来源分 Tab,
 * 每个值悬停就能看到最近几次变更,不用先点开历史弹窗。
 */
export function SubjectDetailPage({ id }: { id: string }) {
	const navigate = useNavigate();
	const profile = useQuery(dataApi.subjectProfile.queryOptions(id));
	const types = useQuery(dataApi.subjectTypes.all.queryOptions());
	const geometry = useQuery(dataApi.subjectGeometry.queryOptions(id));
	const queryClient = useQueryClient();
	const [historyField, setHistoryField] = useState<{
		key: string;
		label: string;
		type: SubjectProfileField["type"];
	} | null>(null);
	const [relationsOpen, setRelationsOpen] = useState(false);
	const [editing, setEditing] = useState(false);
	const [deleting, setDeleting] = useState(false);
	const impactQuery = useQuery({
		...dataApi.deleteImpact.queryOptions("data_subject", deleting ? [id] : []),
		enabled: deleting,
	});
	const canEdit = useHasPerm("sys:data_subject:edit");
	const canRemove = useHasPerm("sys:data_subject:remove");
	const save = useMutation({
		...dataApi.subjects.save.mutationOptions(),
		onSuccess: () => {
			toast.success("已保存");
			setEditing(false);
			void queryClient.invalidateQueries({ queryKey: dataApi.subjectProfile.queryOptions(id).queryKey });
			void queryClient.invalidateQueries({ queryKey: dataApi.subjectGeometry.queryOptions(id).queryKey });
			void queryClient.invalidateQueries({ queryKey: dataApi.subjects.queryKey });
			void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	const remove = useMutation({
		...dataApi.subjects.remove.mutationOptions(),
		onSuccess: () => {
			toast.success("已删除");
			setDeleting(false);
			void queryClient.invalidateQueries({ queryKey: dataApi.subjects.queryKey });
			void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
			void navigate({
				to: "/data-system/subjects",
				search: data?.subject.subjectType ? { subjectType: data.subject.subjectType } : {},
			});
		},
		onError: (error) => toast.error(toApiError(error).message),
	});

	const data = profile.data;
	const typeLabel = types.data?.find((item) => item.type === data?.subject.subjectType)?.label;
	const typeLabelOf = (type: string) => types.data?.find((item) => item.type === type)?.label || type;
	const geometryData = geometry.data;
	const geometryLayers = geometryData?.layers ?? [];
	const hasGeometry = Boolean(geometryData && (geometryData.point || geometryData.face));
	// 类型定义里标记了脱敏的字段:页面显示打码,导出仍是原值。
	const maskedKeys = new Set(
		(types.data?.find((item) => item.type === data?.subject.subjectType)?.fields ?? [])
			.filter((field) => field.masked)
			.map((field) => field.key),
	);
	const sourceKey = (source: { sourceId?: string; sourceName: string }) => source.sourceId || source.sourceName;
	// 公共字段和每个数据源各占一个页签;没有值的档案只显示字段定义,不伪造数据。
	const groups = data
		? [
				{ key: "common", name: "公共字段", fields: data.common ?? [] },
				...(data.sources ?? []).map((source) => ({
					key: sourceKey(source),
					name: source.sourceName,
					fields: source.fields ?? [],
				})),
			].filter((group) => group.fields.length > 0)
		: [];

	const fieldCount = groups.reduce((sum, group) => sum + group.fields.length, 0);
	const typeText = data ? (typeLabel ?? data.subject.subjectType) : "";
	const backToList = () =>
		void navigate({
			to: "/data-system/subjects",
			search: data?.subject.subjectType ? { subjectType: data.subject.subjectType } : {},
		});

	return (
		<PageFrame>
			<div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto pb-2">
				<Button variant="ghost" size="sm" className="-ml-2 w-fit" onClick={backToList}>
					<ArrowLeft className="size-3.5" /> 返回清单
				</Button>

				<section className="rounded-card border border-border bg-card p-5">
					<div className="flex flex-wrap items-start justify-between gap-4">
						<div className="min-w-0 space-y-2">
							<div className="flex flex-wrap items-center gap-2">
								<Tag variant="secondary">{typeText || "未分类"}</Tag>
								{formatLocalDateTime(data?.updatedAt) ? (
									<span className="text-xs text-muted-foreground">更新于 {formatLocalDateTime(data?.updatedAt)}</span>
								) : null}
							</div>
							<PageTitle className="whitespace-normal leading-snug">
								{data?.subject.subjectName ?? "档案详情"}
							</PageTitle>
						</div>
						<div className="flex flex-wrap items-center gap-2">
							{canEdit && data && data.subject.canManage !== false ? (
								<Button size="sm" onClick={() => setEditing(true)}>
									<Pencil className="size-3.5" /> 编辑
								</Button>
							) : null}
							<Button variant="outline" size="sm" onClick={() => setRelationsOpen(true)}>
								<Network className="size-3.5" /> 关系构成
							</Button>
							{canRemove && data && data.subject.canManage !== false ? (
								<Button variant="outline" size="sm" onClick={() => setDeleting(true)}>
									<Trash2 className="size-3.5" /> 删除
								</Button>
							) : null}
						</div>
					</div>
					{data ? (
						<div className="mt-4 flex flex-wrap gap-x-10 gap-y-2 border-t border-border pt-3">
							<Meta label="字段" value={fieldCount} />
							<Meta label="数据来源" value={groups.filter((group) => group.key !== "common").length} />
							<Meta label="档案类型" value={typeText} />
						</div>
					) : null}
				</section>

				{geometryData && hasGeometry ? (
					<section className="rounded-card border border-border bg-card p-5">
						<div className="mb-3 flex flex-wrap items-center justify-between gap-2">
							<h2 className="text-sm font-medium">位置</h2>
							{geometryData.point ? (
								<span className="text-xs text-muted-foreground tabular-nums">
									经度 {formatCoordinate(geometryData.point.lng)} · 纬度 {formatCoordinate(geometryData.point.lat)}
								</span>
							) : (
								<span className="text-xs text-muted-foreground">边界范围</span>
							)}
						</div>
						<SubjectMap
							point={geometryData.point}
							face={geometryData.face}
							layers={geometryLayers}
							fitKey={id}
							layerLabel={typeLabelOf}
							onOpenLayer={(layer) =>
								void navigate({ to: "/data-system/subjects/$id", params: { id: layer.subjectId } })
							}
							className="h-80"
						/>
						{geometryLayers.length ? (
							<div className="mt-3 flex flex-wrap items-center gap-1.5">
								<span className="text-xs text-muted-foreground">上层面</span>
								{geometryLayers.map((layer) => (
									<button
										key={layer.subjectId}
										type="button"
										className="inline-flex min-w-0 max-w-full items-center gap-1.5 rounded-full border border-border bg-background px-2.5 py-1 text-xs text-foreground transition-colors duration-150 ease-brand hover:border-border-strong hover:bg-muted"
										onClick={() => void navigate({ to: "/data-system/subjects/$id", params: { id: layer.subjectId } })}
									>
										<span className={cn("size-2 shrink-0 rounded-full", subjectLayerDotClass(layer.subjectType))} />
										<span className="shrink-0 text-muted-foreground">{typeLabelOf(layer.subjectType)}</span>
										<span className="min-w-0 truncate">{layer.name}</span>
									</button>
								))}
							</div>
						) : null}
					</section>
				) : null}
				{data ? <DataReferenceCard target="data_subject" id={id} /> : null}
				{profile.isError ? <Alert variant="danger">{toApiError(profile.error).message}</Alert> : null}
				{profile.isPending ? (
					<div className="grid gap-4">
						<Skeleton className="h-28 w-full rounded-card" />
						<div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_26rem]">
							<Skeleton className="h-72 w-full rounded-card" />
							<Skeleton className="h-72 w-full rounded-card" />
						</div>
					</div>
				) : null}
				{data ? (
					<>
						<div className="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_26rem]">
							<section className="min-w-0 rounded-card border border-border bg-card p-5">
								{groups.length ? (
									<Tabs variant="card" defaultValue={groups[0].key}>
										<TabsList className="flex-wrap">
											{groups.map((group) => (
												<TabsTrigger key={group.key} value={group.key}>
													{group.name}
													<span className="ml-1.5 text-xs text-muted-foreground tabular-nums">
														{group.fields.length}
													</span>
												</TabsTrigger>
											))}
										</TabsList>
										{groups.map((group) => (
											<TabsContent key={group.key} value={group.key} className="pt-3">
												<FieldGrid
													fields={group.fields}
													subjectId={id}
													maskedKeys={maskedKeys}
													onHistory={(field) => setHistoryField(field)}
												/>
											</TabsContent>
										))}
									</Tabs>
								) : (
									<p className="rounded-md border border-dashed border-border-strong px-3 py-6 text-center text-sm text-muted-foreground">
										这份档案还没有字段,导入数据后这里会出现。
									</p>
								)}
							</section>
							<aside className="space-y-4">
								<section className="rounded-card border border-border bg-card p-5">
									<div className="mb-2 text-xs font-medium text-muted-foreground">档案信息</div>
									<dl className="space-y-2 text-sm">
										<InfoRow label="主体类型" value={typeText || "—"} />
										<InfoRow label="字段数" value={`${fieldCount} 个`} />
										<InfoRow label="更新时间" value={formatLocalDateTime(data.updatedAt) || "—"} />
									</dl>
								</section>
							</aside>
						</div>
						<LinkedRecords subjectId={id} />
					</>
				) : null}
			</div>
			{historyField ? (
				<FieldHistoryDialog
					key={historyField.key}
					masked={maskedKeys.has(historyField.key)}
					subjectId={id}
					subjectName={data?.subject.subjectName ?? ""}
					fieldKey={historyField.key}
					fieldLabel={historyField.label}
					fieldType={historyField.type}
					onClose={() => setHistoryField(null)}
				/>
			) : null}
			{relationsOpen && data ? (
				<DetailDialog
					open
					title={`关系构成 · ${data.subject.subjectName}`}
					sizeClass="sm:max-w-3xl"
					onOpenChange={(open) => {
						if (!open) setRelationsOpen(false);
					}}
				>
					<SubjectRelationsView id={id} name={data.subject.subjectName} type={data.subject.subjectType} />
				</DetailDialog>
			) : null}
			{editing && data ? (
				<SubjectEditor
					initial={data.subject}
					pending={save.isPending}
					error={save.isError ? toApiError(save.error).message : null}
					onCancel={() => setEditing(false)}
					onSave={(input) => save.mutate({ id, input })}
				/>
			) : null}
			<DeleteImpactDialog
				open={deleting}
				onOpenChange={(open) => {
					if (!open && !remove.isPending) setDeleting(false);
				}}
				title={data ? `删除「${data.subject.subjectName}」？` : "删除档案"}
				impact={impactQuery.data}
				loading={impactQuery.isPending}
				error={impactQuery.isError ? toApiError(impactQuery.error).message : null}
				onRetry={() => void impactQuery.refetch()}
				pending={remove.isPending}
				onConfirm={({ force, choice }) => remove.mutate({ id, force, choice })}
			/>
		</PageFrame>
	);
}

function Meta({ label, value }: { label: string; value: React.ReactNode }) {
	return (
		<div className="flex items-baseline gap-2">
			<span className="text-xs text-muted-foreground">{label}</span>
			<span className="text-sm font-medium tabular-nums text-foreground">{value}</span>
		</div>
	);
}

function InfoRow({ label, value }: { label: string; value: string }) {
	return (
		<div className="flex items-start justify-between gap-3">
			<dt className="shrink-0 text-xs text-muted-foreground">{label}</dt>
			<dd className="min-w-0 truncate text-right text-xs text-foreground">{value}</dd>
		</div>
	);
}

/** 日期字段只展示到天:库里的 00:00:00 对看数据的人没有信息量。 */
function dateText(value: string, type?: string) {
	return type === "date" ? value.slice(0, 10) : value;
}

function FieldGrid({
	fields,
	subjectId,
	maskedKeys,
	onHistory,
}: {
	fields: SubjectProfileField[];
	subjectId: string;
	maskedKeys: Set<string>;
	onHistory: (field: { key: string; label: string; type: SubjectProfileField["type"] }) => void;
}) {
	return (
		<div className="grid gap-1 sm:grid-cols-2">
			{fields.map((field) => {
				const arrayItems = field.type === "array" && field.value ? parseArrayCell(field.value) : null;
				const isArray = field.type === "array";
				return (
					<div
						key={field.key}
						className={`group flex min-w-0 items-start justify-between gap-3 rounded-md px-2.5 py-2 transition-colors duration-150 hover:bg-muted/50 ${isArray ? "sm:col-span-2" : ""}`}
					>
						<div className="min-w-0 flex-1 space-y-0.5">
							<div className="flex items-center gap-2 text-xs text-muted-foreground">
								<span>{field.label}</span>
								{arrayItems ? <span className="tabular-nums">{arrayItems.length} 项</span> : null}
							</div>
							<div className={`min-w-0 text-sm font-medium text-foreground ${isArray ? "" : "truncate"}`}>
								{field.value ? (
									<HistoryValue subjectId={subjectId} field={field} masked={maskedKeys.has(field.key)} />
								) : (
									<span className="font-normal text-muted-foreground">—</span>
								)}
							</div>
						</div>
						<ActionIconButton
							label={`${field.label}历史`}
							className="opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100"
							onClick={() => onHistory({ key: field.key, label: field.label, type: field.type })}
						>
							<History className="size-3.5" />
						</ActionIconButton>
					</div>
				);
			})}
		</div>
	);
}

function historyText(value: FieldValue | undefined, masked: boolean, type?: string) {
	if (Array.isArray(value)) {
		if (!value.length) return "空数组";
		return value
			.map((item) => {
				const text = arrayItemText(item);
				return masked ? maskValue(text) : text;
			})
			.join("\n");
	}
	const text = type === "date" ? dateText(fieldValueText(value), type) : fieldValueText(value);
	return masked ? maskValue(text) : text;
}

function HistoryValuePair({ before, after }: { before: string; after: string }) {
	if (!before.includes("\n") && !after.includes("\n")) {
		return (
			<span className="min-w-0 break-words">
				{before} → {after}
			</span>
		);
	}
	return (
		<span className="flex min-w-0 flex-col gap-0.5">
			<span className="whitespace-pre-line break-words">{before}</span>
			<span className="whitespace-pre-line break-words">→ {after}</span>
		</span>
	);
}

function HistoryValue({
	subjectId,
	field,
	masked,
}: {
	subjectId: string;
	field: SubjectProfileField;
	masked: boolean;
}) {
	const show = (text: string) => (masked ? maskValue(text) : text);
	const [open, setOpen] = useState(false);
	// 悬停才查:详情页可能几十个字段,不为每个字段预取历史。
	const history = useQuery({ ...dataApi.fieldHistory.queryOptions(subjectId, field.key, 1, 3), enabled: open });
	const rows = history.data?.rows ?? [];
	const arrayItems = field.type === "array" ? parseArrayCell(field.value) : null;
	const counts = new Map<string, number>();
	const shownItems = arrayItems?.map((item) => {
		const text = arrayItemText(item);
		const occurrence = counts.get(text) ?? 0;
		counts.set(text, occurrence + 1);
		return { key: `${text}#${occurrence}`, text };
	});
	return (
		<Tooltip open={open} onOpenChange={setOpen}>
			<TooltipTrigger
				render={
					<div
						className={
							shownItems
								? "block min-w-0 cursor-help"
								: "block min-w-0 cursor-help truncate underline decoration-muted-foreground/40 decoration-dotted underline-offset-4"
						}
					/>
				}
			>
				{shownItems ? (
					shownItems.length === 0 ? (
						<span className="font-normal text-muted-foreground">空数组</span>
					) : (
						<ol className="space-y-1">
							{shownItems.map((item, index) => (
								<li key={item.key} className="flex items-start gap-2">
									<span className="w-4 shrink-0 text-right text-xs leading-5 text-muted-foreground tabular-nums">
										{index + 1}
									</span>
									<span className="min-w-0 break-words">{show(item.text)}</span>
								</li>
							))}
						</ol>
					)
				) : (
					show(dateText(field.value, field.type))
				)}
			</TooltipTrigger>
			<TooltipContent side="top" align="start" className="max-w-sm flex-col items-stretch gap-1.5">
				<span className="text-xs font-medium text-muted-foreground">最近变更</span>
				{history.isPending ? <SkeletonText lines={2} className="w-44" /> : null}
				{history.isSuccess && !rows.length ? <span>暂无历史值。</span> : null}
				{rows.map((entry) => (
					<span key={entry.version} className="flex flex-col">
						<HistoryValuePair
							before={historyText(entry.beforePresent ? entry.before : undefined, masked, field.type)}
							after={historyText(entry.value, masked, field.type)}
						/>
						<span className="text-xs text-muted-foreground">
							{formatLocalDateTime(entry.updatedAt) || entry.updatedAt} · {entry.actorName || entry.actorId} ·{" "}
							{entry.source.sourceName || (entry.source.kind === "import" ? "导入" : "手工维护")}
						</span>
					</span>
				))}
				<span className="text-xs text-muted-foreground">点右侧「历史」查看全部。</span>
			</TooltipContent>
		</Tooltip>
	);
}

/** 字段历史弹窗 —— 悬停看最近三次,完整历史在这里翻页。 */
function FieldHistoryDialog({
	subjectId,
	subjectName,
	fieldKey,
	fieldLabel,
	fieldType,
	masked,
	onClose,
}: {
	subjectId: string;
	subjectName: string;
	fieldKey: string;
	fieldLabel: string;
	fieldType: string;
	masked: boolean;
	onClose: () => void;
}) {
	const [page, setPage] = useState(1);
	const pageSize = 20;
	const history = useQuery(dataApi.fieldHistory.queryOptions(subjectId, fieldKey, page, pageSize));
	const rows = history.data?.rows ?? [];
	return (
		<DetailDialog
			open
			title={`字段历史 · ${fieldKey === SUBJECT_NAME_HISTORY ? "主体名称" : fieldLabel}`}
			description={subjectName}
			onOpenChange={(open) => {
				if (!open) onClose();
			}}
		>
			{history.isPending ? <SkeletonList rows={4} /> : null}
			{history.isError ? <Alert variant="danger">{toApiError(history.error).message}</Alert> : null}
			{history.isSuccess && !rows.length ? <p className="text-sm text-muted-foreground">暂无历史值。</p> : null}
			{rows.length ? (
				<ol className="space-y-2">
					{rows.map((entry) => (
						<li key={entry.version} className="rounded-md border border-border px-3 py-2">
							<div className="flex flex-wrap items-start justify-between gap-2 border-b border-border pb-2 text-xs text-muted-foreground">
								<span className="min-w-0 font-medium text-foreground">
									<HistoryValuePair
										before={historyText(entry.beforePresent ? entry.before : undefined, masked, fieldType)}
										after={historyText(entry.value, masked, fieldType)}
									/>
								</span>
								<time dateTime={entry.updatedAt}>{formatLocalDateTime(entry.updatedAt) || entry.updatedAt}</time>
							</div>
							<DetailRow label="操作人">{entry.actorName || entry.actorId}</DetailRow>
							<DetailRow label="来源">
								<FieldProvenance source={entry.source} />
							</DetailRow>
						</li>
					))}
				</ol>
			) : null}
			{(history.data?.total ?? 0) > pageSize ? (
				<PaginationControl page={page} pageSize={pageSize} total={history.data?.total ?? 0} onPageChange={setPage} />
			) : null}
		</DetailDialog>
	);
}
