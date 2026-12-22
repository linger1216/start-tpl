import { useQueries, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Search } from "lucide-react";
import { useMemo, useState } from "react";

import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { SkeletonList } from "#/components/ui/skeleton";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "#/components/ui/tooltip";
import { sessionQueryOptions } from "#/lib/api/auth";
import { biApi, type DataSourceRow, type MetricRow } from "#/lib/api/bi";

type MetricScope = "all" | "owned" | "shared";

const SCOPE_OPTIONS: Array<{ value: MetricScope; label: string }> = [
	{ value: "all", label: "全部" },
	{ value: "owned", label: "我创建的" },
	{ value: "shared", label: "已共享" },
];

export function MetricLibraryPanel({
	metrics,
	dataSources,
	loading,
	error,
	onRetry,
	sheetId,
	onAdd,
}: {
	metrics: MetricRow[];
	dataSources: DataSourceRow[];
	loading?: boolean;
	error?: string | null;
	onRetry?: () => void;
	/** 只有已保存报表(编辑模式)才做兼容性检查;新建/克隆传 null。 */
	sheetId?: string | null;
	onAdd: (metric: MetricRow) => void;
}) {
	const [search, setSearch] = useState("");
	const [scope, setScope] = useState<MetricScope>("all");
	const sessionQuery = useQuery(sessionQueryOptions());
	const myId = sessionQuery.data?.id;

	const dataSourceNames = useMemo(() => new Map(dataSources.map((source) => [source.id, source.name])), [dataSources]);
	const uniqueDataSourceIds = useMemo(
		() => [...new Set(metrics.map((metric) => metric.config.dataSourceId).filter(Boolean))],
		[metrics],
	);
	const schemaQueries = useQueries({
		queries: uniqueDataSourceIds.map((sourceId) => ({
			...biApi.dataSources.schema.queryOptions(sourceId),
			staleTime: 5 * 60_000,
		})),
	});
	const tablesBySource = useMemo(() => {
		const map = new Map<string, Map<string, string>>();
		uniqueDataSourceIds.forEach((sourceId, index) => {
			const tables = schemaQueries[index]?.data?.tables ?? [];
			const tableMap = new Map<string, string>();
			for (const table of tables) tableMap.set(table.name, table.comment || table.name);
			map.set(sourceId, tableMap);
		});
		return map;
	}, [uniqueDataSourceIds, schemaQueries]);

	const compatQueries = useQueries({
		queries: sheetId
			? metrics.map((metric) => ({
					...biApi.sheets.compat.queryOptions({ id: sheetId, newMetricId: metric.id }),
					staleTime: 30_000,
				}))
			: [],
	});
	const compatByMetric = useMemo(() => {
		const map = new Map<string, { ok: boolean; reason?: string }>();
		if (!sheetId) return map;
		metrics.forEach((metric, index) => {
			const data = compatQueries[index]?.data;
			if (data) map.set(metric.id, { ok: data.ok, reason: data.reason });
		});
		return map;
	}, [metrics, compatQueries, sheetId]);

	const searchMatched = useMemo(() => {
		const keyword = search.trim().toLowerCase();
		if (!keyword) return metrics;
		return metrics.filter(
			(metric) => metric.name.toLowerCase().includes(keyword) || metric.description.toLowerCase().includes(keyword),
		);
	}, [metrics, search]);

	const counts = useMemo(() => {
		let owned = 0;
		let shared = 0;
		for (const metric of searchMatched) {
			if (myId && metric.createdBy === myId) owned += 1;
			else if (metric.share === 1) shared += 1;
		}
		return { all: searchMatched.length, owned, shared };
	}, [searchMatched, myId]);

	const scoped = useMemo(() => {
		if (scope === "all") return searchMatched;
		if (scope === "owned") return searchMatched.filter((metric) => myId && metric.createdBy === myId);
		return searchMatched.filter((metric) => metric.share === 1 && metric.createdBy !== myId);
	}, [scope, searchMatched, myId]);

	function tableLabelOf(metric: MetricRow): string {
		const tableName = metric.config.mainTableName || "未填主表";
		const comment = tablesBySource.get(metric.config.dataSourceId)?.get(tableName);
		return comment || tableName;
	}

	return (
		<TooltipProvider delay={200}>
			<div className="flex h-full min-h-0 flex-col">
				<div className="space-y-2.5 border-b border-border p-3">
					<h3 className="flex items-center gap-2 font-heading text-sm font-semibold text-foreground">
						指标库
						<Tag variant="outline" className="tabular-nums">
							{metrics.length}
						</Tag>
					</h3>
					<div className="relative">
						<Search
							className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
							aria-hidden="true"
						/>
						<Input
							value={search}
							onChange={(event) => setSearch(event.target.value)}
							placeholder="搜索指标名称 / 说明"
							aria-label="搜索指标"
							className="h-8 pl-8 text-xs"
						/>
					</div>
					<Tabs
						variant="segmented"
						value={scope}
						onValueChange={(next) => setScope(next as MetricScope)}
						className="gap-0"
					>
						<TabsList className="flex w-full">
							{SCOPE_OPTIONS.map((option) => (
								<TabsTrigger key={option.value} value={option.value} className="flex-1 justify-center px-1 text-[11px]">
									{option.label}
									{counts[option.value] > 0 ? (
										<span className="text-[10px] text-muted-foreground tabular-nums">{counts[option.value]}</span>
									) : null}
								</TabsTrigger>
							))}
						</TabsList>
					</Tabs>
				</div>

				<div className="min-h-0 flex-1 overflow-y-auto p-2.5">
					{loading ? (
						<SkeletonList rows={5} avatar={false} />
					) : error ? (
						<Alert variant="danger" title="指标库读取失败">
							{error}
							{onRetry ? (
								<Button type="button" size="xs" variant="outline" className="mt-2" onClick={onRetry}>
									重试
								</Button>
							) : null}
						</Alert>
					) : scoped.length === 0 ? (
						<div className="rounded-lg border border-dashed border-border px-3 py-8 text-center">
							<p className="text-xs text-muted-foreground">
								{metrics.length === 0
									? "还没有可用指标，请到「指标」页新建。"
									: search.trim()
										? "没有匹配的指标。"
										: "该可见范围下没有指标。"}
							</p>
						</div>
					) : (
						<div className="space-y-1.5">
							{scoped.map((metric) => {
								const compat = compatByMetric.get(metric.id);
								const incompatible = Boolean(compat && !compat.ok);
								const sourceName = dataSourceNames.get(metric.config.dataSourceId) ?? "未知数据源";
								return (
									// biome-ignore lint/a11y/noStaticElementInteractions: 卡片支持原生拖拽到画布,点击动作由内部「添加」按钮承担
									<div
										key={metric.id}
										draggable={!incompatible}
										onDragStart={(event) => {
											if (incompatible) {
												event.preventDefault();
												return;
											}
											event.dataTransfer.setData("application/x-bi-metric", metric.id);
											event.dataTransfer.effectAllowed = "copy";
										}}
										className={`rounded-md border bg-background p-2.5 transition-colors duration-150 ease-brand ${
											incompatible ? "border-dashed border-border opacity-60" : "border-border hover:border-primary/45"
										}`}
									>
										<div className="mb-1.5 flex items-start justify-between gap-2">
											<p className="min-w-0 flex-1 truncate text-sm font-medium text-foreground" title={metric.name}>
												{metric.name}
											</p>
											<Button
												type="button"
												size="xs"
												variant="outline"
												disabled={incompatible}
												title={incompatible ? compat?.reason : "添加到画布"}
												className="h-6 shrink-0 px-2 text-xs"
												onClick={() => onAdd(metric)}
											>
												添加
											</Button>
										</div>
										<div className="flex flex-wrap items-center gap-1.5">
											<Tag
												variant="outline"
												className="h-4.5 max-w-28 truncate border-transparent bg-hue-blue-soft px-1.5 text-[11px] text-hue-blue-fg"
											>
												{sourceName}
											</Tag>
											<span
												className="min-w-0 flex-1 truncate font-mono text-[11px] text-muted-foreground"
												title={metric.config.mainTableName}
											>
												{tableLabelOf(metric)}
											</span>
											{metric.share === 1 ? (
												<Tag variant="outline" className="h-4.5 px-1.5 text-[11px] text-muted-foreground">
													共享
												</Tag>
											) : null}
											{incompatible ? (
												<Tooltip>
													<TooltipTrigger
														type="button"
														aria-label={`不兼容：${compat?.reason ?? "无法加入当前报表"}`}
														className="inline-flex h-4.5 items-center gap-0.5 rounded-full bg-danger-soft px-1.5 text-[11px] text-danger-fg"
													>
														<AlertTriangle className="size-3" aria-hidden="true" />
														不兼容
													</TooltipTrigger>
													<TooltipContent side="right">{compat?.reason ?? "无法加入当前报表"}</TooltipContent>
												</Tooltip>
											) : compat ? (
												<Tag
													variant="outline"
													className="h-4.5 border-transparent bg-success-soft px-1.5 text-[11px] text-success-fg"
												>
													兼容
												</Tag>
											) : null}
										</div>
									</div>
								);
							})}
						</div>
					)}
				</div>
			</div>
		</TooltipProvider>
	);
}
