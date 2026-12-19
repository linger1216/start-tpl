import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Save } from "lucide-react";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { ReportField } from "#/components/modules/task-close/report-fields";
import { ReportSection } from "#/components/modules/task-close/report-section";
import { fieldColMinWidth, type ReportData, type Row, type Value } from "#/components/modules/task-close/report-types";
import { SubmitToParentButton, useSubmitToParent } from "#/components/modules/task-close/submit-to-parent";
import { ComposedTable } from "#/components/modules/task-close/task-report-composed-table";
import { TaskReportExcel } from "#/components/modules/task-close/task-report-excel";
import { TaskReportExcelFile, TaskReportExcelSummary } from "#/components/modules/task-close/task-report-excel-file";
import { useConfirm } from "#/components/modules/task-close/use-confirm";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { SkeletonForm } from "#/components/ui/skeleton";
import { Switch } from "#/components/ui/switch";
import { TableResizeHandle } from "#/components/ui/table-resize-handle";
import { toastApiError, trpcErrorCode } from "#/lib/api/error";
import { taskClose } from "#/lib/api/task-close";
import { stableJson } from "#/lib/task/json";
import {
	pasteReportGrid,
	reportRowsOf,
	type TaskReportSchema,
	updateKeyedItem,
	validateTaskReport,
} from "#/lib/task/report-spec";

import { cn } from "#/lib/utils";

/** 填报与说明、自由回复独立，数据和授权都由服务端提供。 */
export function TaskReport({ taskId }: { taskId: string }) {
	const report = useQuery(taskClose.reportGet.queryOptions({ taskId }));
	/** 编辑器重挂 key:自增一次 = 丢弃本地状态并按最新服务端数据重建 */
	const [reloadKey, setReloadKey] = useState(0);
	/**
	 * 冲突后的「重新载入」。
	 *
	 * 只 refetch 不够:编辑器的 draft / revision 是 `useState` 初值,props 变化不会重置。
	 * 所以先等新数据回来,再 bump `reloadKey` 让编辑器按新 key 重建 —— 等价于
	 * 丢弃本地未保存内容、回到服务端最新版本。
	 */
	const reloadReport = async () => {
		const result = await report.refetch();
		if (result.isError) {
			toastApiError(result.error);
			return;
		}
		setReloadKey((key) => key + 1);
	};
	if (report.isPending)
		return (
			<ReportSection>
				<SkeletonForm rows={3} />
			</ReportSection>
		);
	if (report.isError && !report.data)
		return (
			<ReportSection>
				<div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
					无法加载填报。
					<Button variant="outline" size="sm" disabled={report.isFetching} onClick={() => void report.refetch()}>
						{report.isFetching ? "重试中…" : "重试"}
					</Button>
				</div>
			</ReportSection>
		);
	if (!report.data)
		return (
			<ReportSection>
				<p className="text-sm text-muted-foreground">此任务没有配置填报。</p>
			</ReportSection>
		);
	if (report.data.template.schema.kind === "EXCEL") {
		const data = report.data;
		const schema = data.template.schema as Omit<TaskReportSchema, "kind"> & { kind: "EXCEL" };
		const parentControls = data.canEdit
			? (disabled = false) => (
					<ParentReportControls taskId={taskId} data={data} onReload={reloadReport} disabled={disabled} />
				)
			: undefined;
		return data.hasChildren ? (
			<div className="grid gap-2">
				{data.canEdit ? (
					<TaskReportExcelFile
						key={`${taskId}:${reloadKey}`}
						taskId={taskId}
						schema={schema}
						data={data}
						parentControls={parentControls}
					/>
				) : null}
				<TaskReportExcelSummary taskId={taskId} schema={schema} data={data} />
			</div>
		) : (
			<TaskReportExcelFile key={`${taskId}:${reloadKey}`} taskId={taskId} schema={schema} data={data} />
		);
	}
	if (report.data.hasChildren)
		return <TaskReportComposed taskId={taskId} data={report.data} onReload={reloadReport} reloadKey={reloadKey} />;
	return (
		<TaskReportEditor
			key={`${report.data.report.id}:${report.data.template.id}:${reloadKey}`}
			taskId={taskId}
			schema={report.data.template.schema}
			data={report.data}
			onReload={reloadReport}
		/>
	);
}

/**
 * 父级与子任务按来源合并显示;本级参与时同时保留本级记录。
 *
 * 组合行是**读时拼出来的**,不落表。数组字段**不占列**:换行 + 缩进挂在行下面单独渲染 ——
 * 放进列里会把整列撑得很宽,内容反而看不见。
 */
function TaskReportComposed({
	taskId,
	data,
	onReload,
	reloadKey,
}: {
	taskId: string;
	data: ReportData;
	/** 母版编辑器冲突后的「重新载入」 */
	onReload: () => Promise<void>;
	reloadKey: number;
}) {
	const schema = data.template.schema;
	const submitSummary = useSubmitToParent();
	const scalarFields = schema.fields.filter((field) => field.type !== "array");
	const arrayFields = schema.fields.filter((field) => field.type === "array");
	const controls = data.canEdit
		? (disabled = false) => <ParentReportControls taskId={taskId} data={data} onReload={onReload} disabled={disabled} />
		: undefined;
	const composedRows = data.composed;
	return (
		<div className="grid gap-2">
			{data.canEdit && data.canSubmitToParent ? (
				<p className="text-xs text-muted-foreground">本级变化需重新提交，父任务才能看到。</p>
			) : null}
			{data.canEdit && (data.template.schema.kind === "OBJECT" || data.parentParticipates) ? (
				<TaskReportEditor
					key={`master:${data.report.id}:${data.template.id}:${reloadKey}`}
					taskId={taskId}
					schema={schema}
					data={data}
					onReload={onReload}
					parentControls={controls}
				/>
			) : null}
			{
				<ReportSection
					compact
					title="结构化填报汇总"
					actions={
						<div className="flex items-center gap-2">
							{data.canEdit && data.template.schema.kind === "TABLE" && !data.parentParticipates ? controls?.() : null}
							{data.canEdit && data.canSubmitToParent && schema.kind === "TABLE" && !data.parentParticipates ? (
								<SubmitToParentButton
									pending={submitSummary.isPending}
									onClick={() => submitSummary.mutate({ taskId })}
								/>
							) : null}
							<TaskReportExcel taskId={taskId} schema={schema} canEdit={false} />
						</div>
					}
				>
					{composedRows.length === 0 ? (
						<p className="text-sm text-muted-foreground">暂无填报内容。</p>
					) : (
						<>
							<p className="text-xs text-muted-foreground">共 {composedRows.length} 条记录</p>
							<ComposedTable
								taskId={taskId}
								scalarFields={scalarFields}
								arrayFields={arrayFields}
								rows={composedRows}
								files={data.files}
							/>
						</>
					)}
				</ReportSection>
			}
		</div>
	);
}

function ParentReportControls({
	taskId,
	data,
	onReload,
	disabled = false,
}: {
	taskId: string;
	data: ReportData;
	onReload: () => Promise<void>;
	disabled?: boolean;
}) {
	const clear = useConfirm<Record<string, never>>();
	const participation = useMutation(
		taskClose.reportSetParentParticipation.mutationOptions({
			onSuccess: async () => {
				toast.success("汇总设置已更新");
				await onReload();
			},
			onError: toastApiError,
		}),
	);
	const clearDraft = useMutation(
		taskClose.reportClearParentDraft.mutationOptions({
			onSuccess: async () => {
				clear.dismiss();
				toast.success("本级填报已清空");
				await onReload();
			},
			onError: async (error) => {
				toastApiError(error);
				if (trpcErrorCode(error) === "CONFLICT") {
					clear.dismiss();
					await onReload();
				}
			},
		}),
	);
	return (
		<>
			<Switch
				checked={data.parentParticipates}
				disabled={disabled || participation.isPending || clearDraft.isPending}
				onCheckedChange={(enabled) => participation.mutate({ taskId, enabled })}
				label="本级参与汇总"
			/>
			<ActionButton disabled={disabled || clearDraft.isPending} onClick={() => clear.ask({})}>
				清空本级填报
			</ActionButton>
			<clear.Dialog
				title="清空本级填报"
				description={() => "本级填报内容将被删除，并关闭本级参与汇总。子任务填报不受影响。"}
				confirmText="清空"
				pendingText="清空中…"
				onConfirm={() => clearDraft.mutate({ taskId, revision: data.report.revision })}
			/>
		</>
	);
}

function TaskReportEditor({
	taskId,
	schema,
	data,
	onReload,
	parentControls,
}: {
	taskId: string;
	schema: TaskReportSchema;
	data: ReportData;
	/** 冲突后「重新载入」:重新拉服务端版本并重建编辑器(丢弃本地未保存内容) */
	onReload: () => Promise<void>;
	parentControls?: (disabled: boolean) => ReactNode;
}) {
	const client = useQueryClient();
	const [draft, setDraft] = useState<Row | Row[]>(() =>
		schema.kind === "TABLE"
			? reportRowsOf(schema, data.report.draft)
			: (reportRowsOf(schema, data.report.draft)[0] ?? {}),
	);
	// 删除或异步上传需按行身份定位；按位置复用的 useStableKeys 无法保留删除后的身份。
	const [rowKeys, setRowKeys] = useState<string[]>(() =>
		schema.kind === "TABLE" ? reportRowsOf(schema, data.report.draft).map(() => crypto.randomUUID()) : [],
	);
	const rowKeysRef = useRef(rowKeys);
	/** 行数据代次:导入 / 重建后自增;异步上传回调据此丢弃过期写入,避免覆盖新草稿 */
	const generationRef = useRef(0);
	const replaceRowKeys = (keys: string[]) => {
		rowKeysRef.current = keys;
		setRowKeys(keys);
	};
	const draftRef = useRef(draft);
	draftRef.current = draft;
	const [revision, setRevision] = useState(data.report.revision);
	const [dirty, setDirty] = useState(false);
	const [conflicted, setConflicted] = useState(false);
	/** 待确认删除的数据行 —— 用 rowKey 而不是下标,避免确认期间数据变化误删别的行 */
	const del = useConfirm<{ key: string; index: number }>();
	const [saveFailed, setSaveFailed] = useState(false);
	const markDirty = () => {
		setDirty(true);
		setSaveFailed(false);
	};
	const [issues, setIssues] = useState<ReturnType<typeof validateTaskReport>>([]);
	/** 表格在**前端分页**:数据长时别让整页滚成一条线(行索引仍按整份数据算) */
	const [page, setPage] = useState(1);
	const [pageSize, setPageSize] = useState(10);
	/** 用户拖出来的列宽(键 = 字段标识);没拖过的列仍均分 */
	const [columnSizing, setColumnSizing] = useState<Record<string, number>>({});
	/** 自动落草稿；冲突时保留本地内容，不覆盖其他人的修改。 */
	const save = useMutation(
		taskClose.reportSaveDraft.mutationOptions({
			onSuccess: async (result, variables) => {
				setRevision(result.revision);
				if (stableJson(draftRef.current) === stableJson(variables.draft)) setDirty(false);
				await client.invalidateQueries(taskClose.pathFilter());
			},
			onError: (error) => {
				if (trpcErrorCode(error) === "CONFLICT") {
					setConflicted(true);
					toast.error("填报已被他人修改，本地内容尚未保存；可复制后「重新载入」。");
					return;
				}
				setSaveFailed(true);
				toastApiError(error);
			},
		}),
	);
	useEffect(() => {
		if (!dirty || conflicted || saveFailed || save.isPending || !data.canEdit) return;
		const timer = window.setTimeout(() => {
			// 本地先校验:不合法的草稿不发;空表是合法草稿(用户把行删光了)
			const found = reportRowsOf(schema, draft).length === 0 ? [] : validateTaskReport(schema, draft);
			setIssues(found);
			if (found.length > 0) return;
			save.mutate({ taskId, revision, draft });
		}, 600);
		return () => window.clearTimeout(timer);
	}, [dirty, conflicted, saveFailed, save.isPending, data.canEdit, taskId, revision, draft, save.mutate, schema]);
	const rows = reportRowsOf(schema, draft) as Row[];
	const totalPages = Math.max(1, Math.ceil(rows.length / pageSize));
	// 行数变少(删除 / 导入)时把当前页夹到末页,避免停在一个没有内容的空页
	const currentPage = Math.min(page, totalPages);
	const pageStart = (currentPage - 1) * pageSize;
	const pageRows = rows.slice(pageStart, pageStart + pageSize);
	/** 这个格子有没有被校验点名 —— 有就把输入框标红,不用人对着下面的清单逐条找 */
	const invalidOf = (row: number, field: string) =>
		issues.some((issue) => issue.field === field && (issue.row === null || issue.row === row));
	/**
	 * 改一格。用 `setDraft(prev => …)` 的**函数式**更新:`value` 可能是异步拿到的
	 * (附件上传要几秒),写回时必须基于**当时最新的草稿**,而不是发起时的快照 ——
	 * 否则上传期间别人(或用户自己)对同一行数组的新增 / 删除会被这次写回抹掉。
	 */
	const update = (index: number, field: string, value: Value, generation: number, rowKey?: string) => {
		if (generation !== generationRef.current || (rowKey && !rowKeysRef.current.includes(rowKey))) return;
		const keys = rowKeysRef.current;
		setDraft((prev) => {
			const current = reportRowsOf(schema, prev) as Row[];
			const next = rowKey
				? updateKeyedItem(current, keys, rowKey, (row) => ({ ...row, [field]: value }))
				: current.map((row, i) => (i === index ? { ...row, [field]: value } : row));
			return schema.kind === "TABLE" ? next : (next[0] ?? {});
		});
		markDirty();
		setIssues([]);
	};
	/** 手动「提交」= 把子任务当前填报复制成父任务可见的那一版(不改 revision)。 */
	const sync = useSubmitToParent();
	/** 手动「保存」:把防抖里那一次立刻落库(父任务只读组合视图,没有保存按钮) */
	const saveNow = async () => {
		if (conflicted || saveFailed) {
			toast.error("上次保存未成功,请先按提示处理");
			return;
		}
		const found = reportRowsOf(schema, draft).length === 0 ? [] : validateTaskReport(schema, draft);
		setIssues(found);
		if (found.length > 0) {
			toast.error("有内容需要修正,尚未保存");
			return;
		}
		try {
			await save.mutateAsync({ taskId, revision, draft });
			toast.success("已保存");
		} catch {
			/* 失败提示已由 mutation 的 onError 给出 */
		}
	};
	const busy = sync.isPending;
	return (
		<ReportSection
			compact
			actions={
				<div className="flex flex-wrap items-center gap-1">
					{parentControls?.(save.isPending || busy || dirty || conflicted || saveFailed)}
					{data.canEdit ? (
						data.canSubmitToParent ? (
							<SubmitToParentButton
								pending={sync.isPending}
								disabled={busy || save.isPending || dirty || conflicted}
								onClick={() => sync.mutate({ taskId })}
							/>
						) : (
							<Button
								variant="ghost"
								size="sm"
								disabled={save.isPending || conflicted || saveFailed}
								onClick={() => void saveNow()}
							>
								<Save className="size-3.5" />
								{save.isPending ? "保存中…" : "保存"}
							</Button>
						)
					) : null}
					<TaskReportExcel
						taskId={taskId}
						schema={schema}
						canEdit={data.canEdit && !data.hasChildren}
						disabled={save.isPending || busy}
						onImport={(value) => {
							const next = value as Row | Row[];
							// 整份新数据替换草稿;旧的行 key / 异步写入代次都作废
							generationRef.current += 1;
							setDraft(next);
							replaceRowKeys(Array.isArray(next) ? next.map(() => crypto.randomUUID()) : []);
							markDirty();
							setIssues([]);
							// 导入的是整份数据,从第一页开始看
							setPage(1);
						}}
					/>
				</div>
			}
		>
			{data.canSubmitToParent && !data.hasChildren ? (
				<p className="text-xs text-muted-foreground">本级变化需重新提交，父任务才能看到。</p>
			) : null}
			{conflicted && (
				<div role="alert" className="flex items-center gap-2 text-sm text-destructive">
					填报已被他人修改，本地内容尚未保存。
					<Button variant="outline" size="sm" disabled={save.isPending} onClick={() => void onReload()}>
						重新载入
					</Button>
				</div>
			)}
			<del.Dialog
				title={`删除第 ${(del.target?.index ?? 0) + 1} 行`}
				description={() => "这一行会从当前填报草稿中移除；自动保存后无法撤销。"}
				onConfirm={(t) => {
					const index = rowKeysRef.current.indexOf(t.key);
					if (index >= 0) {
						setDraft((prev) => (Array.isArray(prev) ? prev.filter((_, i) => i !== index) : prev));
						replaceRowKeys(rowKeysRef.current.filter((_, i) => i !== index));
						markDirty();
						setIssues([]);
					}
					del.dismiss();
				}}
			/>
			<div className="grid gap-2">
				{schema.kind === "TABLE" ? <p className="text-sm text-muted-foreground">共 {rows.length} 条数据</p> : null}
				{schema.kind === "TABLE" && rows.length === 0 && <p className="text-sm text-muted-foreground">暂无数据行。</p>}
				<div className={schema.kind === "TABLE" ? "min-w-0 max-h-[65vh] overflow-auto" : "grid gap-2"}>
					{/* 每列按字段类型给默认宽度;列数增加时表格展开并横向滚动。 */}
					{schema.kind === "TABLE" ? (
						<table className="w-max min-w-full table-fixed border-collapse text-sm">
							<colgroup>
								{schema.fields.map((field) => (
									<col key={field.id} style={{ width: columnSizing[field.id] ?? fieldColMinWidth(field) }} />
								))}
								{data.canEdit ? <col className="w-16" /> : null}
							</colgroup>
							<thead>
								<tr>
									{schema.fields.map((field, column) => (
										<th
											key={field.id}
											className={cn(
												"relative sticky top-0 z-20 border border-border bg-table-head px-2 py-1.5 text-left first:rounded-l-xl last:rounded-r-xl",
												column === 0 && "left-0 z-30",
											)}
											style={columnSizing[field.id] ? { width: columnSizing[field.id] } : undefined}
										>
											{field.label}
											{field.required ? " *" : ""}
											{/* 拖右边缘调列宽,双击恢复字段默认宽度 */}
											<TableResizeHandle
												columnId={field.id}
												onChange={setColumnSizing}
												minWidth={fieldColMinWidth(field)}
											/>
										</th>
									))}
									{data.canEdit && (
										<th className="sticky top-0 z-20 border border-border bg-table-head px-2 last:rounded-r-xl">
											操作
										</th>
									)}
								</tr>
							</thead>
							<tbody>
								{pageRows.map((row, offset) => {
									// 表格里按「本页第几行」找 DOM(上下键),写数据用整份数据的下标
									const index = pageStart + offset;
									const rowKey = rowKeys[index];
									const generation = generationRef.current;
									return (
										<tr key={rowKey}>
											{schema.fields.map((field, column) => (
												<td
													key={field.id}
													className={cn(
														"border border-border p-1.5",
														column === 0 && "sticky left-0 z-10 bg-background",
													)}
													onPaste={(event) => {
														if (!data.canEdit || busy || field.readOnly) {
															event.preventDefault();
															return;
														}
														const text = event.clipboardData.getData("text");
														// 单格粘贴交给输入框自己处理;带分隔符的才按区域铺开
														if (!text.includes("\t") && !text.includes("\n")) return;
														event.preventDefault();
														// 函数式更新:粘贴期间的其他改动(并发)不会被这次写回抹掉
														setDraft((prev) =>
															pasteReportGrid(schema, Array.isArray(prev) ? (prev as Row[]) : [], index, column, text),
														);
														markDirty();
														setIssues([]);
													}}
													onKeyDown={(event) => {
														const delta = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
														if (!delta) return;
														const target = event.currentTarget
															.closest("table")
															?.querySelector<HTMLInputElement>(
																`tr:nth-child(${offset + delta + 1}) td:nth-child(${column + 1}) input`,
															);
														if (!target || target.disabled) return;
														event.preventDefault();
														target.focus();
													}}
												>
													<ReportField
														taskId={taskId}
														field={field}
														value={row[field.id]}
														invalid={invalidOf(index, field.id)}
														disabled={!data.canEdit || busy || field.readOnly}
														files={data.files}
														onChange={(value) => update(index, field.id, value, generation, rowKey)}
													/>
												</td>
											))}
											{data.canEdit && (
												<td className="border border-border p-1.5">
													<ActionButton
														tone="danger"
														aria-label={`删除第 ${index + 1} 行`}
														disabled={busy}
														onClick={() => del.ask({ key: rowKey, index })}
													>
														删除
													</ActionButton>
												</td>
											)}
										</tr>
									);
								})}
							</tbody>
						</table>
					) : (
						/* 表单模式:父任务与子任务**都**按表单渲染;数组字段用表格(标签在上,表格占满整行) */
						schema.fields.map((field) => (
							<DetailRow
								key={field.id}
								label={field.label}
								align={field.type === "array" ? "start" : "center"}
								className={field.type === "array" ? "flex-col items-stretch gap-1 py-1" : "py-1"}
							>
								<ReportField
									key={`${field.id}:${generationRef.current}`}
									taskId={taskId}
									field={field}
									value={rows[0]?.[field.id]}
									invalid={invalidOf(0, field.id)}
									disabled={!data.canEdit || busy || field.readOnly}
									files={data.files}
									arrayLayout="table"
									onChange={(
										(generation) => (value) =>
											update(0, field.id, value, generation)
									)(generationRef.current)}
								/>
							</DetailRow>
						))
					)}
				</div>
				{schema.kind === "TABLE" ? (
					<PaginationControl
						page={currentPage}
						pageSize={pageSize}
						total={rows.length}
						onPageChange={setPage}
						onPageSizeChange={(next) => {
							setPageSize(next);
							// 每页条数变了,旧页码没有意义,回到第一页
							setPage(1);
						}}
					/>
				) : null}
				{saveFailed && (
					<p role="alert" className="text-sm text-destructive">
						自动保存失败，本地内容尚未保存。继续编辑后将重新尝试。
					</p>
				)}
				{issues.length > 0 && (
					<ul role="alert" className="grid gap-1 text-sm text-destructive">
						{issues.map((issue) => (
							<li key={`${issue.row}-${issue.field}-${issue.message}`}>
								{issue.row === null ? "" : `第 ${issue.row + 1} 行 · `}
								{schema.fields.find((field) => field.id === issue.field)?.label ?? issue.field}：{issue.message}
							</li>
						))}
					</ul>
				)}
				{data.canEdit && (
					<div className="flex flex-wrap gap-2">
						{schema.kind === "TABLE" && (
							<Button
								variant="outline"
								size="sm"
								disabled={busy}
								onClick={() => {
									replaceRowKeys([...rowKeysRef.current, crypto.randomUUID()]);
									// 新行追加在末尾;跳到最后一页,否则用户看不到刚加的那行
									setPage(Math.ceil((rows.length + 1) / pageSize));
									setDraft([
										...rows,
										{
											...Object.fromEntries(
												schema.fields
													.filter((field) => field.defaultValue !== undefined)
													.map((field) => [field.id, field.defaultValue]),
											),
										} as Row,
									]);
									markDirty();
									setIssues([]);
								}}
							>
								<Plus className="size-3.5" />
								添加行
							</Button>
						)}
					</div>
				)}
			</div>
		</ReportSection>
	);
}
