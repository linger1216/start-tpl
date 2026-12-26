import { LayoutGrid, RotateCcw } from "lucide-react";
import { type CSSProperties, useMemo, useState } from "react";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { Button } from "#/components/ui/button";
import { Card } from "#/components/ui/card";
import { EChartCanvas } from "#/components/ui/echart-canvas";
import { useEChartPalette } from "#/components/ui/echart-palette";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { cn } from "#/lib/utils";
import { buildChartSpecs, type ChartCategory, type ChartSpec } from "./echarts-options";
import "./echarts-gallery.css";
import { RANGE_OPTIONS, type RangeKey } from "./data";

type CategoryFilter = "all" | ChartCategory;

const CATEGORY_OPTIONS: Array<{ key: CategoryFilter; label: string }> = [
	{ key: "all", label: "全部" },
	{ key: "trend", label: "趋势对比" },
	{ key: "distribution", label: "分布占比" },
	{ key: "relation", label: "关系层级" },
	{ key: "timeline", label: "时间流程" },
];

const SPAN_CLASS: Record<ChartSpec["span"], string> = {
	4: "lg:col-span-4",
	6: "lg:col-span-6",
	8: "lg:col-span-8",
	12: "lg:col-span-12",
};

export function ChartsDemoPage() {
	const [category, setCategory] = useState<CategoryFilter>("all");
	const [range, setRange] = useState<RangeKey>("30d");
	const [replay, setReplay] = useState(0);
	const palette = useEChartPalette();
	const specs = useMemo(() => buildChartSpecs(palette, range), [palette, range]);
	const filtered = useMemo(
		() => (category === "all" ? specs : specs.filter((spec) => spec.category === category)),
		[category, specs],
	);
	const animationKey = `${range}-${replay}`;

	return (
		<PageFrame className="w-full max-w-[1500px]">
			<PageHeader
				title="图表"
				description={`基于 Apache ECharts 6 的全类型图表示例:统一${palette.dark ? "夜墨" : "纸墨"}主题、悬停明细、图例切换与入场动画。`}
				descriptionInline
				actions={
					<Button size="sm" variant="outline" onClick={() => setReplay((value) => value + 1)}>
						<RotateCcw className="size-3.5" />
						重播动画
					</Button>
				}
			/>

			<div className="flex flex-wrap items-center justify-between gap-3">
				<Tabs
					value={category}
					onValueChange={(value) => setCategory((value ?? "all") as CategoryFilter)}
					variant="pill"
					className="gap-0"
				>
					<TabsList>
						{CATEGORY_OPTIONS.map((option) => (
							<TabsTrigger key={option.key} value={option.key}>
								{option.label}
							</TabsTrigger>
						))}
					</TabsList>
				</Tabs>
				<div className="flex flex-wrap items-center gap-2">
					<span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
						<LayoutGrid className="size-3.5" aria-hidden />
						数据口径
					</span>
					<Tabs
						value={range}
						onValueChange={(value) => setRange((value ?? "30d") as RangeKey)}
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
				</div>
			</div>

			<div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 text-xs text-muted-foreground">
				<span>共 {filtered.length} 个示例 · 悬停查看明细 · 点击图例切换序列 · 右上角重播全部动画</span>
				<span>数据为确定性模拟口径 · Apache ECharts 6 · 亮暗主题自动适配</span>
			</div>

			<div className="grid min-w-0 grid-cols-1 gap-4 lg:grid-cols-12">
				{filtered.map((spec, index) => (
					<div key={spec.id} className={cn("min-w-0", SPAN_CLASS[spec.span])}>
						<Card
							className="chart-gallery-card h-full min-w-0 gap-0 overflow-hidden p-0"
							style={{ "--card-index": index } as CSSProperties}
						>
							<div className="flex items-start justify-between gap-3 px-4 pt-4">
								<div className="min-w-0 space-y-1">
									<h2 className="font-heading text-[15px] leading-snug font-semibold tracking-[-0.01em] text-foreground text-balance">
										{spec.title}
									</h2>
									<p className="text-xs leading-relaxed text-muted-foreground text-pretty">{spec.subtitle}</p>
								</div>
								<Tag variant="outline" className="h-5 shrink-0 px-2 text-[11px] text-muted-foreground">
									{spec.typeLabel}
								</Tag>
							</div>
							<div className="min-w-0 px-1.5 pt-1 pb-2">
								<EChartCanvas option={spec.option} ariaLabel={spec.ariaLabel} animationKey={animationKey} />
							</div>
						</Card>
					</div>
				))}
			</div>
		</PageFrame>
	);
}
