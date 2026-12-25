import { Archive, BarChart3, CheckCircle2, Clock, RotateCcw } from "lucide-react";
import { useMemo, useState } from "react";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { Button } from "#/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { CompositionChart, HeatChart, RankingChart, ScatterChart, TrendChart, WaterfallChart } from "./charts";
import { RidgelineDarkCard } from "./ridgeline-card";
import "./charts.css";
import { buildChartsData, RANGE_OPTIONS, type RangeKey, type StreetCode } from "./data";

export function ChartsDemoPage() {
	const [range, setRange] = useState<RangeKey>("30d");
	const [activeStreet, setActiveStreet] = useState<StreetCode | null>(null);
	const [globalReplay, setGlobalReplay] = useState(0);
	const data = useMemo(() => buildChartsData(range, activeStreet), [range, activeStreet]);
	const animationKey = `${globalReplay}-${range}-${activeStreet ?? "all"}`;
	const summary = data.summary;

	const statItems: StatItem[] = [
		{
			key: "total",
			label: "事件总量",
			value: summary.total,
			description: `${data.rangeLabel} · ${data.activeStreetName ?? "全部街镇"}`,
			Icon: BarChart3,
			tone: "bg-hue-blue-soft text-hue-blue-fg",
			unit: "件",
		},
		{
			key: "resolved",
			label: "按期办结率",
			value: summary.resolvedRate,
			description: "已办结事件占全部上报事件",
			Icon: CheckCircle2,
			tone: "bg-hue-teal-soft text-hue-teal-fg",
			unit: "%",
		},
		{
			key: "hours",
			label: "平均处置时长",
			value: summary.avgHours,
			description: "从受理到首次办结",
			Icon: Clock,
			tone: "bg-hue-amber-soft text-hue-amber-fg",
			unit: "小时",
		},
		{
			key: "closure",
			label: "归档闭环率",
			value: summary.closureRate,
			description: "完成整改并复核归档",
			Icon: Archive,
			tone: "bg-hue-violet-soft text-hue-violet-fg",
			unit: "%",
		},
	];

	return (
		<PageFrame>
			<PageHeader
				title="图表"
				description="Lieflat Charts 的 Lupi Basics 模板骨架，结合本地「公文 · 纸墨」设计 token 与模拟数据。全部图表支持悬停明细、点击锁定、区间切换与动画重播。"
				actions={
					<>
						<Tabs
							value={range}
							onValueChange={(value) => setRange(value as RangeKey)}
							variant="segmented"
							className="gap-0"
						>
							<TabsList>
								{RANGE_OPTIONS.map((option) => (
									<TabsTrigger key={option.key} value={option.key}>
										{option.label}
									</TabsTrigger>
								))}
							</TabsList>
						</Tabs>
						<Button size="sm" variant="outline" onClick={() => setGlobalReplay((value) => value + 1)}>
							<RotateCcw className="size-3.5" /> 重播动画
						</Button>
					</>
				}
			/>

			<StatCards items={statItems} />

			<div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 text-xs text-muted-foreground">
				<div className="flex flex-wrap items-center gap-2">
					<span>
						当前口径：{data.rangeLabel} · {data.activeStreetName ?? "全部街镇"}
					</span>
					{activeStreet ? (
						<button type="button" className="text-primary hover:underline" onClick={() => setActiveStreet(null)}>
							取消街镇筛选
						</button>
					) : (
						<span>· 点击排名行或散点可联动筛选街镇</span>
					)}
				</div>
				<span>交互：悬停查明细 · 点击锁定 · 图例开关系列 · 右上角重播动画</span>
			</div>

			<div className="grid min-w-0 grid-cols-1 gap-4 xl:grid-cols-12">
				<div className="min-w-0 xl:col-span-5">
					<div className="h-full min-w-0">
						<RankingChart
							data={data}
							activeStreet={activeStreet}
							onSelectStreet={setActiveStreet}
							animationKey={animationKey}
							className="h-full"
						/>
					</div>
				</div>
				<div className="min-w-0 xl:col-span-7">
					<CompositionChart data={data} animationKey={animationKey} className="h-full" />
				</div>
				<div className="min-w-0 xl:col-span-12">
					<TrendChart data={data} animationKey={animationKey} />
				</div>
				<div className="min-w-0 xl:col-span-5">
					<HeatChart data={data} animationKey={animationKey} className="h-full" />
				</div>
				<div className="min-w-0 xl:col-span-7">
					<ScatterChart
						data={data}
						activeStreet={activeStreet}
						onSelectStreet={setActiveStreet}
						animationKey={animationKey}
						className="h-full"
					/>
				</div>
				<div className="min-w-0 xl:col-span-12">
					<WaterfallChart data={data} animationKey={animationKey} />
				</div>
				<div className="min-w-0 xl:col-span-12">
					<RidgelineDarkCard />
				</div>
			</div>
		</PageFrame>
	);
}
