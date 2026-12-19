import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Filter, ListChecks } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { DepartmentUserSelect } from "#/components/modules/shared/department-user-select";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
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
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonList, SkeletonText } from "#/components/ui/skeleton";
import { toApiError, toastApiError, trpcErrorCode } from "#/lib/api/error";
import { taskClose } from "#/lib/api/task-close";

/** 下发子任务及其筛选、手动分配数据。 */
export function TaskDispatchDialog({
	open,
	onOpenChange,
	taskId,
	meId,
	userOptions,
}: {
	open: boolean;
	onOpenChange: (next: boolean) => void;
	taskId: string;
	meId: string;
	userOptions: MultiSelectOption[];
}) {
	const client = useQueryClient();
	// 按需查询:只有弹窗打开才取填报,拿模板 schema 与可分配的数据行
	const dispatchReportQuery = useQuery(taskClose.reportGet.queryOptions({ taskId }, { enabled: open }));
	const [dispatchIds, setDispatchIds] = useState<string[]>([]);
	const [dispatchRules, setDispatchRules] = useState<Record<string, { field: string; value: string }>>({});
	const [dispatchModes, setDispatchModes] = useState<Record<string, "filter" | "manual">>({});
	const [dispatchManualRows, setDispatchManualRows] = useState<Record<string, number[]>>({});
	const [expectedRevision, setExpectedRevision] = useState<number | null>(null);
	const revisionRef = useRef<number | null>(null);
	const dispatchMutation = useMutation(
		taskClose.taskDispatch.mutationOptions({
			onSuccess: async (result) => {
				await client.invalidateQueries(taskClose.pathFilter());
				onOpenChange(false);
				setDispatchIds([]);
				setDispatchRules({});
				setDispatchModes({});
				setDispatchManualRows({});
				toast.success(`已下发 ${result.taskIds.length} 个子任务`);
			},
			onError: async (error) => {
				toastApiError(error);
				if (trpcErrorCode(error) === "CONFLICT") {
					revisionRef.current = null;
					setExpectedRevision(null);
					setDispatchManualRows({});
					await client.invalidateQueries({ queryKey: taskClose.reportGet.queryOptions({ taskId }).queryKey });
				}
			},
		}),
	);

	useEffect(() => {
		if (!open) {
			revisionRef.current = null;
			setExpectedRevision(null);
			return;
		}
		const revision = dispatchReportQuery.data?.report.revision;
		if (revision === undefined) return;
		if (revisionRef.current === null) {
			revisionRef.current = revision;
			setExpectedRevision(revision);
			return;
		}
		if (revisionRef.current !== revision) {
			// 填报数据在弹窗打开期间变化：固定新快照并清掉按旧行号做的选择。
			revisionRef.current = revision;
			setExpectedRevision(revision);
			setDispatchManualRows({});
			setDispatchRules({});
			setDispatchModes({});
		}
	}, [open, dispatchReportQuery.data]);

	// reportGet 的 schema 已由服务端解析好(任务快照优先,缺失时回落模板当前 payload);
	// 还没取到就当作「没有可筛选字段」,不阻塞弹窗渲染
	const reportSchema = dispatchReportQuery.data?.template.schema ?? null;
	// 等值筛选只支持标量字段:数组 / 多选 / 附件无法用一个值比较
	const scopeFields =
		reportSchema?.kind === "TABLE"
			? reportSchema.fields.filter(
					(field) => field.type !== "array" && field.type !== "multiselect" && field.type !== "attachment",
				)
			: [];
	const allocationPreviewFields = reportSchema?.kind === "TABLE" ? reportSchema.fields.slice(0, 4) : [];
	const allocationRows = dispatchReportQuery.data?.allocationRows ?? [];
	/** 已被任一执行人选中的行:同一次下发里一条数据行不能重复分派 */
	const manualRowSelections = new Set(Object.values(dispatchManualRows).flat());
	const missingManualSelection = dispatchIds.some(
		(userId) => (dispatchModes[userId] ?? "filter") === "manual" && !(dispatchManualRows[userId]?.length ?? 0),
	);
	const missingFilter =
		reportSchema?.kind === "TABLE" &&
		dispatchIds.length > 1 &&
		dispatchIds.some((userId) => {
			if ((dispatchModes[userId] ?? "filter") !== "filter") return false;
			const rule = dispatchRules[userId];
			const field = scopeFields.find((item) => item.id === rule?.field);
			return !field || !rule?.value?.trim();
		});
	const invalidFilter =
		reportSchema?.kind === "TABLE" &&
		dispatchIds.some((userId) => {
			if ((dispatchModes[userId] ?? "filter") !== "filter") return false;
			const rule = dispatchRules[userId];
			const field = scopeFields.find((item) => item.id === rule?.field);
			const value = rule?.value?.trim();
			if (!field || !value || (field.type !== "integer" && field.type !== "decimal")) return false;
			return !Number.isFinite(Number(value));
		});
	const dispatchBlocked =
		!dispatchIds.length ||
		missingManualSelection ||
		Boolean(missingFilter) ||
		invalidFilter ||
		dispatchReportQuery.isPending ||
		dispatchReportQuery.isError ||
		Boolean(dispatchReportQuery.data && expectedRevision === null) ||
		dispatchMutation.isPending;

	const dispatchTasks = () => {
		if (dispatchBlocked) return;
		const targets = dispatchIds.map((userId) => {
			const mode = dispatchModes[userId] ?? "filter";
			if (mode === "manual") return { userId, mode, rowIndexes: dispatchManualRows[userId] ?? [] };
			const rule = dispatchRules[userId];
			const field = scopeFields.find((item) => item.id === rule?.field);
			const value = rule?.value?.trim();
			return {
				userId,
				mode,
				...(field && value
					? {
							filter: [
								{
									field: field.id,
									value: field.type === "integer" || field.type === "decimal" ? Number(value) : value,
								},
							],
						}
					: {}),
			};
		});
		dispatchMutation.mutate({
			taskId: taskId,
			targets,
			// 母版填报的乐观锁:使用打开弹窗时固定的版本快照,避免后台刷新绕过冲突检测
			expectedRevision: expectedRevision ?? dispatchReportQuery.data?.report.revision,
		});
	};

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				onOpenChange(next);
				if (!next) {
					setDispatchIds([]);
					setDispatchRules({});
					setDispatchModes({});
					setDispatchManualRows({});
				}
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader>
					<DialogTitle>下发子任务</DialogTitle>
					<DialogDescription>
						选择执行人；表格填报可按条件筛选或手动分配数据行。子任务会复制当前任务配置。
					</DialogDescription>
				</DialogHeader>
				<DialogBody className="grid gap-3 py-1">
					<DepartmentUserSelect
						options={userOptions.filter((option) => option.value !== meId)}
						value={dispatchIds}
						onChange={(ids) => {
							setDispatchIds(ids);
							setDispatchRules((current) =>
								Object.fromEntries(Object.entries(current).filter(([id]) => ids.includes(id))),
							);
							setDispatchModes((current) =>
								Object.fromEntries(Object.entries(current).filter(([id]) => ids.includes(id))),
							);
							setDispatchManualRows((current) =>
								Object.fromEntries(Object.entries(current).filter(([id]) => ids.includes(id))),
							);
						}}
					/>
					{dispatchReportQuery.isPending ? (
						<SkeletonList rows={2} avatar={false} />
					) : dispatchReportQuery.isError ? (
						<Alert variant="danger">
							读取填报数据失败：{toApiError(dispatchReportQuery.error).message}
							<Button variant="outline" size="sm" className="ml-2" onClick={() => void dispatchReportQuery.refetch()}>
								重试
							</Button>
						</Alert>
					) : null}
					{reportSchema?.kind === "TABLE" && dispatchIds.length > 0 && (
						<section className="grid gap-2 border-t border-border pt-3">
							<p className="text-xs text-muted-foreground">
								每位执行人可选择筛选或手动分配；同一次下发里,一条数据行不会重复分派。
							</p>
							<div className="max-h-[50vh] divide-y divide-border overflow-y-auto">
								{dispatchIds.map((userId) => {
									const person = userOptions.find((option) => option.value === userId);
									const mode = dispatchModes[userId] ?? "filter";
									const rule = dispatchRules[userId] ?? { field: "", value: "" };
									return (
										<div key={userId} className="grid gap-2 py-2">
											<div className="flex min-w-0 items-center justify-between gap-2">
												<span className="truncate text-sm">{person?.label ?? userId}</span>
												<fieldset className="m-0 inline-flex min-w-0 shrink-0 items-center gap-0.5 rounded-md border-0 bg-muted/50 p-0.5">
													<legend className="sr-only">{person?.label ?? "执行人"}的数据分配方式</legend>
													<Button
														type="button"
														variant={mode === "filter" ? "secondary" : "ghost"}
														size="icon-sm"
														className="size-7"
														aria-label="按条件筛选"
														title="按条件筛选"
														aria-pressed={mode === "filter"}
														onClick={() => {
															setDispatchModes((current) => ({ ...current, [userId]: "filter" }));
															setDispatchManualRows((current) => ({ ...current, [userId]: [] }));
														}}
													>
														<Filter className="size-3.5" />
													</Button>
													<Button
														type="button"
														variant={mode === "manual" ? "secondary" : "ghost"}
														size="icon-sm"
														className="size-7"
														aria-label="手动选行"
														title="手动选行"
														aria-pressed={mode === "manual"}
														onClick={() => {
															setDispatchModes((current) => ({ ...current, [userId]: "manual" }));
															setDispatchRules((current) => ({ ...current, [userId]: { field: "", value: "" } }));
														}}
													>
														<ListChecks className="size-3.5" />
													</Button>
												</fieldset>
											</div>
											{mode === "filter" ? (
												<div className="flex min-w-0 items-center gap-1.5">
													<Select
														items={scopeFields.map((field) => ({ value: field.id, label: field.label }))}
														value={rule.field || undefined}
														onValueChange={(field) =>
															setDispatchRules((current) => ({
																...current,
																[userId]: { ...rule, field: field ?? "" },
															}))
														}
													>
														<SelectTrigger
															className="h-7 min-w-0 flex-1 px-2 text-xs"
															aria-label={`${person?.label ?? "执行人"}的筛选字段`}
														>
															<SelectValue placeholder={scopeFields.length ? "字段" : "无可筛选字段"} />
														</SelectTrigger>
														<SelectContent>
															{scopeFields.map((field) => (
																<SelectItem key={field.id} value={field.id}>
																	{field.label}
																</SelectItem>
															))}
														</SelectContent>
													</Select>
													<Input
														aria-label={`${person?.label ?? "执行人"}的筛选值`}
														value={rule.value}
														onChange={(event) =>
															setDispatchRules((current) => ({
																...current,
																[userId]: { ...rule, value: event.target.value },
															}))
														}
														placeholder="值"
														className="h-7 w-28 shrink-0 px-2 text-xs"
													/>
												</div>
											) : (
												<div className="grid gap-1 rounded-md border border-border p-2">
													<p className="text-xs text-muted-foreground">
														已选 {dispatchManualRows[userId]?.length ?? 0} 行 · 共 {allocationRows.length} 行
													</p>
													{dispatchReportQuery.isPending ? (
														<SkeletonText lines={3} />
													) : allocationRows.length === 0 ? (
														<p className="py-2 text-xs text-muted-foreground">父任务还没有可分配的数据行。</p>
													) : (
														<div className="max-h-44 overflow-y-auto">
															{allocationRows.map((entry, index) => {
																const selected = dispatchManualRows[userId]?.includes(index) ?? false;
																const usedByOther = manualRowSelections.has(index) && !selected;
																const summary = allocationPreviewFields
																	.slice(0, 4)
																	.map((field) => {
																		const raw = entry[field.id];
																		const value = Array.isArray(raw)
																			? raw.join("、")
																			: raw && typeof raw === "object"
																				? JSON.stringify(raw)
																				: String(raw ?? "—");
																		return `${field.label}：${value}`;
																	})
																	.join(" · ");
																return (
																	// biome-ignore lint/suspicious/noArrayIndexKey: 母版行没有稳定 id;顺序即身份,只读展示
																	<div key={`${userId}:${index}`}>
																		<div className="flex min-h-8 items-center gap-2 rounded px-1.5 text-xs hover:bg-muted/40">
																			<Checkbox
																				aria-label={`第 ${index + 1} 行：${summary || "无可显示字段"}`}
																				checked={selected}
																				disabled={usedByOther}
																				onCheckedChange={(checked) =>
																					setDispatchManualRows((current) => {
																						const rows = new Set(current[userId] ?? []);
																						if (checked) rows.add(index);
																						else rows.delete(index);
																						return { ...current, [userId]: [...rows] };
																					})
																				}
																			/>
																			<span className="w-8 shrink-0 tabular-nums text-muted-foreground">
																				第 {index + 1} 行
																			</span>
																			<span className="min-w-0 truncate">{summary || "（无可显示字段）"}</span>
																		</div>
																	</div>
																);
															})}
														</div>
													)}
												</div>
											)}
										</div>
									);
								})}
							</div>
						</section>
					)}
					{invalidFilter ? (
						<p role="alert" className="text-xs text-destructive">
							数字筛选值必须是有效数字。
						</p>
					) : missingFilter ? (
						<p role="alert" className="text-xs text-destructive">
							同时下发多位执行人时，请为每位执行人选择筛选字段并填写值。
						</p>
					) : null}
				</DialogBody>
				<DialogFooter>
					<Button variant="outline" onClick={() => onOpenChange(false)}>
						取消
					</Button>
					<Button disabled={dispatchBlocked} onClick={dispatchTasks}>
						{dispatchMutation.isPending ? "下发中…" : `下发${dispatchIds.length ? ` ${dispatchIds.length} 个` : ""}`}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
