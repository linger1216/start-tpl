import { useQuery } from "@tanstack/react-query";
import { type FormEvent, useId, useState } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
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
import { Label } from "#/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import { useStableKeys } from "#/hooks/use-stable-keys";
import {
	biApi,
	type ConditionGroup,
	type FilterConfig,
	type FilterInput,
	type FilterJoin,
	type FilterRow,
	isConditionGroup,
} from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import {
	ConditionEditor,
	compactConditionNode,
	normalizeConditionRoot,
	validateConditionTree,
} from "../condition-editor";
import { sourceTypeLabel } from "../shared";

type FilterFormValues = {
	name: string;
	description: string;
	dataSourceId: string;
	mainTableName: string;
	joins: FilterJoin[];
	conditions: ConditionGroup;
	share: boolean;
	status: boolean;
};

const JOIN_TYPES: Array<{ value: FilterJoin["type"]; label: string }> = [
	{ value: "INNER JOIN", label: "INNER JOIN" },
	{ value: "LEFT JOIN", label: "LEFT JOIN" },
	{ value: "RIGHT JOIN", label: "RIGHT JOIN" },
];

function emptyFilterForm(): FilterFormValues {
	return {
		name: "",
		description: "",
		dataSourceId: "",
		mainTableName: "",
		joins: [],
		conditions: { logic: "AND", items: [] },
		share: false,
		status: true,
	};
}

function filterToForm(row: FilterRow): FilterFormValues {
	return {
		name: row.name,
		description: row.description ?? "",
		dataSourceId: row.config.dataSourceId,
		mainTableName: row.config.mainTableName,
		joins: (row.config.joins ?? []).map((join) => ({ ...join })),
		conditions: normalizeConditionRoot(row.config.conditions),
		share: row.share === 1,
		status: row.status === 1,
	};
}

function nextJoinType(value: string | null): FilterJoin["type"] {
	if (value === "INNER JOIN" || value === "RIGHT JOIN") return value;
	return "LEFT JOIN";
}

/** 筛选条件新建 / 编辑弹窗:数据源 + 主表 + JOIN 列表 + 条件树编辑器。 */
export function BiFilterForm({
	editing,
	pending,
	error,
	onCancel,
	onSubmit,
}: {
	editing: FilterRow | null;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSubmit: (input: FilterInput) => void;
}) {
	const [values, setValues] = useState<FilterFormValues>(() => (editing ? filterToForm(editing) : emptyFilterForm()));
	const [localError, setLocalError] = useState<string | null>(null);
	const joinKeys = useStableKeys(values.joins.length, "bi-filter-join");
	const tableListId = useId();

	const dataSourceQuery = useQuery(biApi.dataSources.all.queryOptions());
	const dataSources = dataSourceQuery.data ?? [];
	const schemaQuery = useQuery({
		...biApi.dataSources.schema.queryOptions(values.dataSourceId),
		enabled: Boolean(values.dataSourceId),
	});
	const tables = schemaQuery.data?.tables ?? [];
	const selectedSource = dataSources.find((source) => source.id === values.dataSourceId);

	function updateMeta(patch: Partial<FilterFormValues>) {
		setLocalError(null);
		setValues((previous) => ({ ...previous, ...patch }));
	}

	function updateJoin(index: number, patch: Partial<FilterJoin>) {
		setLocalError(null);
		setValues((previous) => ({
			...previous,
			joins: previous.joins.map((join, joinIndex) => (joinIndex === index ? { ...join, ...patch } : join)),
		}));
	}

	function addJoin() {
		setLocalError(null);
		setValues((previous) => ({
			...previous,
			joins: [...previous.joins, { type: "LEFT JOIN", table: "", alias: "", on: "" }],
		}));
	}

	function removeJoin(index: number) {
		setLocalError(null);
		setValues((previous) => ({ ...previous, joins: previous.joins.filter((_, joinIndex) => joinIndex !== index) }));
	}

	function tableNameHint(): string {
		if (!values.dataSourceId) return "先选择数据源,再填写主表名。";
		if (schemaQuery.isPending) return "正在读取该数据源的表结构…";
		if (schemaQuery.isError) {
			return `未能读取表结构:${toApiError(schemaQuery.error).message};可直接手动填写表名。`;
		}
		if (tables.length === 0) return "该数据源没有返回可选的表,可直接手动填写表名。";
		return `共 ${tables.length} 张表可选,输入表名时会给出候选。`;
	}

	function submit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (pending) return;
		setLocalError(null);
		const name = values.name.trim();
		if (!name) {
			setLocalError("请填写筛选条件名称");
			return;
		}
		if (!values.dataSourceId) {
			setLocalError("请选择数据源");
			return;
		}
		const mainTableName = values.mainTableName.trim();
		if (!mainTableName) {
			setLocalError("请填写主表名");
			return;
		}
		const joins: FilterJoin[] = [];
		for (const [index, join] of values.joins.entries()) {
			const table = join.table.trim();
			const alias = join.alias.trim();
			const on = join.on.trim();
			if (!table) {
				setLocalError(`第 ${index + 1} 个 JOIN 缺少关联表名`);
				return;
			}
			if (!alias) {
				setLocalError(`第 ${index + 1} 个 JOIN 缺少别名`);
				return;
			}
			if (!on) {
				setLocalError(`第 ${index + 1} 个 JOIN 缺少连接条件`);
				return;
			}
			joins.push({ type: join.type || "LEFT JOIN", table, alias, on });
		}
		const conditionError = validateConditionTree(values.conditions);
		if (conditionError) {
			setLocalError(conditionError);
			return;
		}
		const conditions = compactConditionNode(values.conditions);
		const config: FilterConfig = {
			dataSourceId: values.dataSourceId,
			mainTableName,
			joins,
			...(conditions ? { conditions } : {}),
		};
		onSubmit({
			name,
			description: values.description.trim(),
			config,
			share: values.share ? 1 : 0,
			status: values.status ? 1 : 0,
		});
	}

	const displayError = localError ?? error;
	const dataSourceHint = dataSourceQuery.isPending
		? "正在读取数据源列表…"
		: dataSourceQuery.isError
			? "数据源列表读取失败,暂时无法选择数据源。"
			: dataSources.length === 0
				? "还没有可用数据源,请先到「数据源」页新建。"
				: "关联表与筛选条件都基于该数据源执行。";

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !pending) onCancel();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-4xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">
						{editing ? `编辑筛选条件 · ${editing.name}` : "新增筛选条件"}
					</DialogTitle>
					<DialogDescription>
						配置可复用的关联表与条件树。字段可写裸字段或 `别名.字段`;主表别名为 `main`。
					</DialogDescription>
				</DialogHeader>

				<form className="contents" onSubmit={submit}>
					<DialogBody className="flex flex-col gap-2 pr-1">
						<DetailRow label="名称" htmlFor="bi-filter-name" align="center">
							<Input
								id="bi-filter-name"
								value={values.name}
								className="h-8 text-sm"
								placeholder="如 华东有效订单…"
								autoComplete="off"
								maxLength={128}
								onChange={(event) => updateMeta({ name: event.target.value })}
							/>
						</DetailRow>
						<DetailRow label="说明" htmlFor="bi-filter-description" align="center">
							<Input
								id="bi-filter-description"
								value={values.description}
								className="h-8 text-sm"
								placeholder="这个筛选条件用来限定什么…"
								autoComplete="off"
								maxLength={2000}
								onChange={(event) => updateMeta({ description: event.target.value })}
							/>
						</DetailRow>
						<DetailRow label="数据源" htmlFor="bi-filter-source" align="center" hint={dataSourceHint}>
							<Select value={values.dataSourceId} onValueChange={(next) => updateMeta({ dataSourceId: next ?? "" })}>
								<SelectTrigger
									id="bi-filter-source"
									className="h-8 w-full min-w-0"
									disabled={dataSourceQuery.isPending || dataSources.length === 0}
								>
									<SelectValue>
										{selectedSource
											? `${selectedSource.name} · ${sourceTypeLabel(selectedSource.sourceType)}`
											: "选择数据源"}
									</SelectValue>
								</SelectTrigger>
								<SelectContent alignItemWithTrigger={false} align="start">
									{dataSources.map((source) => (
										<SelectItem key={source.id} value={source.id}>
											{source.name} · {sourceTypeLabel(source.sourceType)}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</DetailRow>
						<DetailRow label="主表名" htmlFor="bi-filter-main-table" align="center" hint={tableNameHint()}>
							<Input
								id="bi-filter-main-table"
								value={values.mainTableName}
								list={tableListId}
								className="h-8 font-mono text-xs"
								placeholder="如 orders"
								autoComplete="off"
								translate="no"
								spellCheck={false}
								onChange={(event) => updateMeta({ mainTableName: event.target.value })}
							/>
						</DetailRow>
						<datalist id={tableListId}>
							{tables.map((table) => (
								<option key={table.name} value={table.name}>
									{table.comment || table.name}
								</option>
							))}
						</datalist>
						<DetailRow label="共享" align="center" hint="共享后其他有权限的用户可在指标配置中引用该筛选条件。">
							<Switch
								aria-label="共享筛选条件"
								checked={values.share}
								label={values.share ? "已共享" : "私有"}
								onCheckedChange={(next) => updateMeta({ share: next })}
							/>
						</DetailRow>
						<DetailRow label="状态" align="center" hint="停用后不再作为新指标配置的候选。">
							<Switch
								aria-label="启用筛选条件"
								checked={values.status}
								label={values.status ? "启用" : "停用"}
								onCheckedChange={(next) => updateMeta({ status: next })}
							/>
						</DetailRow>

						<section className="space-y-2">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<Label className="text-xs">JOIN 关联表（可选）</Label>
								<ActionButton onClick={addJoin}>新增 JOIN</ActionButton>
							</div>
							{values.joins.length === 0 ? (
								<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
									未配置关联表时只查询主表。
								</p>
							) : (
								<div className="space-y-1.5">
									{values.joins.map((join, index) => (
										<div
											key={joinKeys[index]}
											className="grid gap-1.5 rounded-md border border-border bg-card p-2 sm:grid-cols-[8.5rem_minmax(0,1fr)_7rem_minmax(0,1.3fr)_auto] sm:items-center"
										>
											<Select
												value={String(join.type || "LEFT JOIN")}
												onValueChange={(next) => updateJoin(index, { type: nextJoinType(next) })}
											>
												<SelectTrigger
													aria-label={`第 ${index + 1} 个 JOIN 的类型`}
													className="h-8 w-full min-w-0 text-xs"
												>
													<SelectValue>{String(join.type || "LEFT JOIN")}</SelectValue>
												</SelectTrigger>
												<SelectContent alignItemWithTrigger={false} align="start">
													{JOIN_TYPES.map((option) => (
														<SelectItem key={option.value} value={option.value}>
															{option.label}
														</SelectItem>
													))}
												</SelectContent>
											</Select>
											<Input
												aria-label={`第 ${index + 1} 个 JOIN 的表名`}
												value={join.table}
												list={tableListId}
												placeholder="关联表名"
												className="h-8 min-w-0 font-mono text-xs"
												autoComplete="off"
												translate="no"
												spellCheck={false}
												onChange={(event) => updateJoin(index, { table: event.target.value })}
											/>
											<Input
												aria-label={`第 ${index + 1} 个 JOIN 的别名`}
												value={join.alias}
												placeholder="别名"
												className="h-8 min-w-0 font-mono text-xs"
												autoComplete="off"
												translate="no"
												spellCheck={false}
												onChange={(event) => updateJoin(index, { alias: event.target.value })}
											/>
											<Input
												aria-label={`第 ${index + 1} 个 JOIN 的连接条件`}
												value={join.on}
												placeholder="连接条件,如 u.id = main.user_id"
												className="h-8 min-w-0 font-mono text-xs"
												autoComplete="off"
												translate="no"
												spellCheck={false}
												onChange={(event) => updateJoin(index, { on: event.target.value })}
											/>
											<ActionButton
												tone="danger"
												aria-label={`删除第 ${index + 1} 个 JOIN`}
												onClick={() => removeJoin(index)}
											>
												删除
											</ActionButton>
										</div>
									))}
								</div>
							)}
						</section>

						<section className="space-y-2">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<Label className="text-xs">筛选条件</Label>
								<span className="text-xs text-muted-foreground">空条件组不参与筛选</span>
							</div>
							<ConditionEditor
								node={values.conditions}
								onChange={(next) =>
									updateMeta({
										conditions: isConditionGroup(next) ? next : { logic: "AND", items: [next] },
									})
								}
							/>
						</section>
					</DialogBody>

					{displayError ? (
						<Alert variant="danger" title="保存失败" className="mx-1 shrink-0">
							{displayError}
						</Alert>
					) : null}

					<DialogFooter>
						<Button type="button" variant="ghost" disabled={pending} onClick={onCancel}>
							取消
						</Button>
						<Button type="submit" loading={pending}>
							{editing ? "保存" : "创建"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
