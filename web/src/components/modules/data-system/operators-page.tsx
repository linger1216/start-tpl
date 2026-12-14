import { keepPreviousData, useMutation, useQuery } from "@tanstack/react-query";
import { SlidersHorizontal, Waypoints, X } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { StatCards } from "#/components/modules/shared/stat-cards";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Tag } from "#/components/ui/tag";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { type OperatorDef, type OperatorSample, operatorsApi } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { newId } from "#/lib/ids";
import { createAppColumnHelper } from "#/lib/table";
import { DetailTable, RowIndex } from "./detail-kit";
import { paramDisplay } from "./editor-kit";

const col = createAppColumnHelper<OperatorDef>();

/**
 * 数据算子 —— **只读目录**。
 *
 * 算子写在 Go 代码里(service/datasystem/operator_registry.go),新增算子只需加一条注册项并重新编译;
 * 这里只展示槽位与参数,并提供效果预览,没有增删改、共享与启用。
 */
export function DataOperatorsPage() {
	const defaultPageSize = usePageSize();
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [keyword, setKeyword] = useState("");
	const [viewing, setViewing] = useState<OperatorDef | null>(null);
	const list = useQuery({
		...operatorsApi.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: keyword.trim(),
		}),
		placeholderData: keepPreviousData,
	});
	const rows = list.data?.rows ?? [];
	const total = list.data?.total ?? 0;

	const { table, persistColumnSizing } = useLedgerTable({
		columns: col.columns([
			col.accessor("name", {
				header: "算子",
				size: 220,
				cell: ({ row }) => (
					<div className="min-w-0">
						<span className="block truncate font-medium" title={row.original.name}>
							{row.original.name}
						</span>
						<span className="block truncate font-mono text-xs text-muted-foreground" title={row.original.id}>
							{row.original.id}
						</span>
					</div>
				),
			}),
			col.accessor("summary", {
				header: "说明",
				size: 320,
				cell: ({ row }) => (
					<span className="block max-w-80 truncate text-muted-foreground" title={row.original.summary}>
						{row.original.summary}
					</span>
				),
			}),
			col.display({
				id: "params",
				header: "参数",
				size: 180,
				cell: ({ row }) => <ParamSummary operator={row.original} />,
			}),
			col.display({
				id: "slots",
				header: "槽位",
				size: 200,
				cell: ({ row }) => <SlotSummary operator={row.original} />,
			}),
			col.display({
				id: "actions",
				header: "操作",
				size: 96,
				cell: ({ row }) => <ActionButton onClick={() => setViewing(row.original)}>详情</ActionButton>,
			}),
		]),
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "data-operators",
		manualPagination: true,
		rowCount: total,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	return (
		<PageFrame>
			<PageHeader
				title="数据算子"
				description="代码内置的治理算子目录：每个算子固定输入/输出槽，新增算子需改代码重新编译。"
			/>
			<div className="space-y-3">
				<StatCards
					items={[
						{
							key: "total",
							label: "内置算子",
							value: list.isError ? "—" : total,
							Icon: SlidersHorizontal,
							tone: "bg-hue-blue-soft text-hue-blue-fg",
							unit: "个",
						},
						{
							key: "multi",
							label: "多输出算子",
							value: list.isError ? "—" : rows.filter((row) => row.outputs.length > 1).length,
							Icon: Waypoints,
							tone: "bg-hue-teal-soft text-hue-teal-fg",
							unit: "个",
						},
					]}
				/>
				<LedgerToolbar
					search={keyword}
					searchPlaceholder="按名称、ID 或说明搜索"
					onSearchChange={(next) => {
						setKeyword(next);
						setPagination((prev) => ({ ...prev, pageIndex: 0 }));
					}}
				/>
				{list.isError ? <Alert variant="danger">{toApiError(list.error).message}</Alert> : null}
				<LedgerCard
					title="算子目录"
					Icon={SlidersHorizontal}
					count={total}
					total={total}
					busy={list.isFetching}
					showSkeleton={list.isPending}
					emptyText={list.isError ? "读取失败" : "没有匹配的算子"}
					table={table}
					onColumnSizingChange={persistColumnSizing}
				/>
			</div>
			{viewing ? <OperatorDetails operator={viewing} onClose={() => setViewing(null)} /> : null}
		</PageFrame>
	);
}

function ParamSummary({ operator }: { operator: OperatorDef }) {
	const params = operator.params ?? [];
	if (params.length === 0) return <span className="text-muted-foreground/60">—</span>;
	const text = params.map((param) => `${param.label}：${paramDisplay(param.default)}`).join("、");
	return (
		<span className="block truncate font-mono text-xs" title={text}>
			{text}
		</span>
	);
}

function SlotSummary({ operator }: { operator: OperatorDef }) {
	return (
		<div className="flex min-w-0 items-center gap-1 text-xs">
			<span className="truncate text-muted-foreground" title={operator.inputs.map((slot) => slot.label).join("、")}>
				{operator.inputs.map((slot) => slot.label).join("、")}
			</span>
			<span className="text-muted-foreground/50">→</span>
			<span className="truncate" title={operator.outputs.map((slot) => slot.label).join("、")}>
				{operator.outputs.map((slot) => slot.label).join("、")}
			</span>
		</div>
	);
}

function OperatorDetails({ operator, onClose }: { operator: OperatorDef; onClose: () => void }) {
	return (
		<DetailDialog
			open
			title={operator.name}
			onOpenChange={(open) => {
				if (!open) onClose();
			}}
			tag={
				<Tag variant="outline" className="font-mono text-xs">
					{operator.id}
				</Tag>
			}
		>
			<div className="space-y-4">
				<p className="text-sm text-muted-foreground">{operator.summary}</p>
				{(operator.params ?? []).length > 0 ? (
					<DetailRow label="参数">
						<span className="font-mono text-xs">
							{(operator.params ?? [])
								.map((param) => `${param.label}：${param.default ? `「${paramDisplay(param.default)}」` : "无默认值"}`)
								.join("；")}
						</span>
					</DetailRow>
				) : null}
				<DetailTable
					title="输入 / 输出槽"
					count={operator.inputs.length + operator.outputs.length}
					countLabel="槽"
					template="grid-cols-[2rem_5rem_minmax(0,1fr)_minmax(0,1fr)]"
					header={["", "方向", "槽标签", "槽键"]}
					rows={[
						...operator.inputs.map((slot, index) => ({
							key: `in-${slot.key}`,
							cells: [
								<RowIndex key="i" index={index} />,
								<Tag key="d" variant="outline" className="w-fit px-1.5 text-xs">
									输入
								</Tag>,
								<span key="l" className="truncate">
									{slot.label}
								</span>,
								<span key="k" className="truncate font-mono text-xs text-muted-foreground">
									{slot.key}
								</span>,
							],
						})),
						...operator.outputs.map((slot, index) => ({
							key: `out-${slot.key}`,
							cells: [
								<RowIndex key="i" index={operator.inputs.length + index} />,
								<Tag key="d" className="w-fit px-1.5 text-xs">
									输出
								</Tag>,
								<span key="l" className="truncate">
									{slot.label}
								</span>,
								<span key="k" className="truncate font-mono text-xs text-muted-foreground">
									{slot.key}
								</span>,
							],
						})),
					]}
				/>
				<OperatorPreview operator={operator} />
				<p className="text-xs text-muted-foreground">
					算子只定义「怎么做」；治理步骤引用它时，再按槽位绑定本数据源的实际字段。
				</p>
			</div>
		</DetailDialog>
	);
}

type SampleRow = { id: string; values: Record<string, string> };

/** 算子参数的默认值(全部声明参数的默认值,作为预览初始状态)。 */
function defaultParams(operator: OperatorDef) {
	return Object.fromEntries((operator.params ?? []).map((param) => [param.key, param.default ?? ""]));
}

/**
 * 效果预览 —— 自动运行:打开详情、改样例或改参数都会自动重跑(防抖 400ms),无需点按钮。
 */
function OperatorPreview({ operator }: { operator: OperatorDef }) {
	const [samples, setSamples] = useState<SampleRow[]>(() =>
		(operator.samples?.length ? operator.samples : [{}]).map((values) => ({ id: newId(), values })),
	);
	const [params, setParams] = useState<Record<string, string>>(() => defaultParams(operator));
	const preview = useMutation(operatorsApi.preview.mutationOptions(operator.id));
	const results: OperatorSample[] | null = preview.data?.samples ?? null;
	const { mutate } = preview;
	const sampleValues = useMemo(() => samples.map((sample) => sample.values), [samples]);

	useEffect(() => {
		const timer = setTimeout(() => mutate({ samples: sampleValues, params }), 400);
		return () => clearTimeout(timer);
	}, [sampleValues, params, mutate]);

	const hasParams = (operator.params ?? []).length > 0;
	const template = `2rem repeat(${operator.inputs.length}, minmax(0,1fr)) repeat(${operator.outputs.length}, minmax(0,1fr)) 5rem`;

	return (
		<section className="space-y-2">
			<div className="flex items-center justify-between gap-2">
				<h3 className="text-sm font-medium">效果预览</h3>
				<span className="text-xs text-muted-foreground">{preview.isPending ? "计算中…" : "自动运行"}</span>
			</div>
			{hasParams ? (
				<div className="grid gap-2 rounded-md border border-border bg-card px-2.5 py-2 sm:grid-cols-2">
					{(operator.params ?? []).map((param) => (
						<div key={param.key} className="grid min-w-0 gap-1 text-xs">
							<span className="text-muted-foreground">
								{param.label}
								{param.hint ? <span className="ml-1 text-muted-foreground">{param.hint}</span> : null}
							</span>
							<Input
								aria-label={param.label}
								className="h-8 min-w-0 font-mono text-xs"
								value={params[param.key] ?? ""}
								placeholder={paramDisplay(param.default)}
								onChange={(event) => setParams((prev) => ({ ...prev, [param.key]: event.target.value }))}
							/>
						</div>
					))}
				</div>
			) : null}
			{preview.isError ? (
				<p role="alert" className="text-sm text-destructive">
					{toApiError(preview.error).message}
				</p>
			) : null}
			<div className="overflow-hidden rounded-md border border-border">
				<div
					className="grid items-center gap-2 border-b border-border bg-card px-2.5 py-1.5 text-xs font-medium tracking-[0.05em] text-muted-foreground"
					style={{ gridTemplateColumns: template }}
				>
					<span />
					{operator.inputs.map((slot) => (
						<span key={slot.key} className="truncate">
							输入·{slot.label}
						</span>
					))}
					{operator.outputs.map((slot) => (
						<span key={slot.key} className="truncate">
							输出·{slot.label}
						</span>
					))}
					<span />
				</div>
				{samples.map((sample, index) => {
					const result = results?.[index];
					return (
						<div
							key={sample.id}
							className="grid items-center gap-2 border-b border-border/60 px-2.5 py-1.5 last:border-0"
							style={{ gridTemplateColumns: template }}
						>
							<span className="text-right text-xs text-muted-foreground tabular-nums">{index + 1}</span>
							{operator.inputs.map((slot) => (
								<Input
									key={slot.key}
									aria-label={`样例 ${index + 1} 的${slot.label}`}
									className="h-8 min-w-0 font-mono text-xs"
									value={sample.values[slot.key] ?? ""}
									onChange={(event) =>
										setSamples((prev) =>
											prev.map((item) =>
												item.id === sample.id
													? { ...item, values: { ...item.values, [slot.key]: event.target.value } }
													: item,
											),
										)
									}
								/>
							))}
							{operator.outputs.map((slot) => (
								<span
									key={slot.key}
									className={
										result?.error
											? "truncate text-xs text-destructive"
											: "truncate font-mono text-xs text-muted-foreground"
									}
									title={result?.error ?? result?.outputs[slot.key] ?? ""}
								>
									{result?.error ? "—" : (result?.outputs[slot.key] ?? "")}
								</span>
							))}
							<ActionIconButton
								label={`移除样例 ${index + 1}`}
								onClick={() => setSamples((prev) => prev.filter((item) => item.id !== sample.id))}
							>
								<X className="size-3.5" />
							</ActionIconButton>
						</div>
					);
				})}
				{results?.some((result) => result.error) ? (
					<div className="grid gap-1 border-t border-border px-2.5 py-2">
						{results.flatMap((result, index) =>
							result.error
								? [
										<p key={`err-${samples[index]?.id ?? index}`} role="alert" className="text-xs text-destructive">
											第 {index + 1} 条：{result.error}
										</p>,
									]
								: [],
						)}
					</div>
				) : null}
				<div className="border-t border-border px-2.5 py-2">
					<ActionButton
						onClick={() =>
							setSamples((prev) => [
								...prev,
								{ id: newId(), values: Object.fromEntries(operator.inputs.map((slot) => [slot.key, ""])) },
							])
						}
					>
						新增样例
					</ActionButton>
				</div>
			</div>
		</section>
	);
}
