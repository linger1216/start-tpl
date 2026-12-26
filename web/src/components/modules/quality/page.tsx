import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CircleCheck, CircleX, Lightbulb, ListChecks, Loader2, Play } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { QualityCatalogTab } from "#/components/modules/quality/catalog-tab";
import { QualityCategoryFilter } from "#/components/modules/quality/category-filter";
import { QualityChecksTab } from "#/components/modules/quality/checks-tab";
import { QualityKnowledgeTab } from "#/components/modules/quality/knowledge-tab";
import { QualityRunDialog } from "#/components/modules/quality/run-dialog";
import { QualityRunsTab } from "#/components/modules/quality/runs-tab";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { Button } from "#/components/ui/button";
import { Progress } from "#/components/ui/progress";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { useHasPerm } from "#/hooks/use-perms";
import { toastApiError } from "#/lib/api/error";
import { qualityApi } from "#/lib/api/quality";
import { formatLocalMinute } from "#/lib/time";

export function QualityPage() {
	const queryClient = useQueryClient();
	const canRun = useHasPerm("sys:quality:run");
	const [tab, setTab] = useState("catalog");
	const [categoryFilter, setCategoryFilter] = useState<string | null>(null);
	const [runOpen, setRunOpen] = useState(false);
	const [activeRunId, setActiveRunId] = useState<string | null>(null);

	const catalogQuery = useQuery(qualityApi.catalog.queryOptions());
	const runsQuery = useQuery(qualityApi.runs.queryOptions({ page: 1, pageSize: 10 }));
	const catalog = catalogQuery.data;
	const categories = catalog?.categories ?? [];
	const inventory = catalog?.inventory ?? [];
	const totalCases = categories.reduce((sum, category) => sum + category.total, 0);
	const latest = catalog?.latestRun ?? null;
	const latestTime = latest?.startedAt ? formatLocalMinute(latest.startedAt) : "尚未运行";
	const testPassed = inventory.filter((item) => item.latestStatus === "passed").length;
	const testFailed = inventory.filter((item) => item.latestStatus === "failed").length;
	const testUnverified = inventory.filter((item) => item.latestStatus === "unverified").length;
	const runningRun = (runsQuery.data?.rows ?? []).find((row) => row.runStatus === "running") ?? null;
	const runningTotal = runningRun?.progressTotal || runningRun?.totalCount || 0;
	const runningDone = runningRun?.progressDone ?? 0;
	const runningPercent = runningTotal > 0 ? (runningDone / runningTotal) * 100 : null;

	const startRun = useMutation({
		...qualityApi.startRun.mutationOptions(),
		onSuccess: async (detail) => {
			await queryClient.invalidateQueries(qualityApi.pathFilter());
			setRunOpen(false);
			setTab("runs");
			setActiveRunId(detail.id);
			toast.success("已开始质量测试", { description: "可在运行记录中查看进度与报告。" });
		},
		onError: toastApiError,
	});

	const statItems: StatItem[] = [
		{
			key: "cases",
			label: "测试用例",
			value: catalog?.inventoryTotal ?? totalCases,
			description: `${categories.length} 类标准 · ${totalCases} 项检查`,
			Icon: ListChecks,
			tone: "bg-hue-blue-soft text-hue-blue-fg",
			unit: "条",
		},
		{
			key: "passed",
			label: "最近通过",
			value: inventory.length > 0 ? testPassed : (latest?.passedCount ?? 0),
			description: latestTime,
			Icon: CircleCheck,
			tone: "bg-hue-teal-soft text-hue-teal-fg",
			unit: "条",
		},
		{
			key: "failed",
			label: "最近失败",
			value: inventory.length > 0 ? testFailed : (latest?.failedCount ?? 0),
			description:
				latest?.runStatus === "running"
					? "测试运行中"
					: inventory.length > 0
						? `${latestTime} · 未验证 ${testUnverified}`
						: latestTime,
			Icon: CircleX,
			tone: "bg-hue-rose-soft text-hue-rose-fg",
			unit: "条",
		},
		{
			key: "knowledge",
			label: "修复经验",
			value: catalog?.knowledgeTotal ?? 0,
			description: "quality/knowledge/",
			Icon: Lightbulb,
			tone: "bg-hue-violet-soft text-hue-violet-fg",
			unit: "条",
		},
	];

	return (
		<PageFrame>
			<PageHeader
				title="质量管理"
				description="按六类标准查看测试用例、运行测试并沉淀修复经验；用例与标准来自仓库 quality/cases，经验来自 quality/knowledge。"
				actions={
					<div className="flex items-center gap-2">
						<RefreshButton
							busy={catalogQuery.isFetching}
							onClick={() => void queryClient.invalidateQueries(qualityApi.pathFilter())}
						/>
						{canRun ? (
							<Button size="sm" onClick={() => setRunOpen(true)}>
								<Play className="size-3.5" /> 运行测试
							</Button>
						) : null}
					</div>
				}
			/>
			<StatCards items={statItems} />
			{runningRun ? (
				<div
					data-slot="quality-progress-banner"
					className="rounded-card border border-border bg-card px-4 py-3"
					aria-live="polite"
				>
					<div className="flex flex-wrap items-center justify-between gap-2 text-sm">
						<span className="flex items-center gap-2 font-medium">
							<Loader2 className="size-4 animate-spin text-primary" aria-hidden />
							正在运行测试
						</span>
						<span className="text-xs text-muted-foreground tabular-nums">
							{runningTotal > 0 ? `${runningDone}/${runningTotal}` : "准备中"}
							{runningPercent !== null ? ` · ${Math.round(runningPercent)}%` : ""}
						</span>
					</div>
					<Progress value={runningPercent} ariaLabel="测试进度" className="mt-2" />
					<div className="mt-1.5 flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
						<span>
							{runningRun.currentCaseTitle
								? `当前：${runningRun.currentCaseCategory ? `${runningRun.currentCaseCategory} / ` : ""}${runningRun.currentCaseTitle}`
								: "准备中…"}
							{runningRun.progressDetail ? ` · ${runningRun.progressDetail}` : ""}
						</span>
						<Button
							size="xs"
							variant="outline"
							onClick={() => {
								setTab("runs");
								setActiveRunId(runningRun.id);
							}}
						>
							查看报告
						</Button>
					</div>
				</div>
			) : null}
			<Tabs value={tab} onValueChange={setTab} variant="segmented" className="gap-3">
				<TabsList>
					<TabsTrigger value="catalog" count={catalog?.inventoryTotal ?? 0}>
						测试用例
					</TabsTrigger>
					<TabsTrigger value="checks" count={totalCases}>
						质量检查项
					</TabsTrigger>
					<TabsTrigger value="runs">运行记录</TabsTrigger>
					<TabsTrigger value="knowledge" count={catalog?.knowledgeTotal ?? 0}>
						修复经验
					</TabsTrigger>
				</TabsList>
				<TabsContent value="catalog" className="flex flex-col gap-3">
					<QualityCategoryFilter categories={categories} value={categoryFilter} onChange={setCategoryFilter} />
					<QualityCatalogTab
						key={categoryFilter ?? "all"}
						catalog={catalog}
						categoryFilter={categoryFilter}
						loading={catalogQuery.isPending}
						failed={catalogQuery.isError}
					/>
				</TabsContent>
				<TabsContent value="checks" className="flex flex-col gap-3">
					<QualityCategoryFilter categories={categories} value={categoryFilter} onChange={setCategoryFilter} />
					<QualityChecksTab
						key={categoryFilter ?? "all"}
						catalog={catalog}
						categoryFilter={categoryFilter}
						loading={catalogQuery.isPending}
						failed={catalogQuery.isError}
					/>
				</TabsContent>
				<TabsContent value="runs" className="flex flex-col gap-3">
					<QualityRunsTab activeRunId={activeRunId} onOpenRun={setActiveRunId} />
				</TabsContent>
				<TabsContent value="knowledge" className="flex flex-col gap-3">
					<QualityKnowledgeTab />
				</TabsContent>
			</Tabs>
			<QualityRunDialog
				open={runOpen}
				onOpenChange={setRunOpen}
				categories={categories}
				pending={startRun.isPending}
				onConfirm={(selected) => startRun.mutate({ categories: selected })}
			/>
		</PageFrame>
	);
}
