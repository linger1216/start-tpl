import { Pause, Play, RefreshCw } from "lucide-react";
import { useEffect, useState } from "react";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { useThemePalette } from "#/lib/theme-palette";
import { cn } from "#/lib/utils";
import { BorderExampleGroups } from "./border-examples";
import { ShowcaseButton, type ShowcaseGroup } from "./card";
import { ChartExampleGroups } from "./chart-examples";
import { DatavChartExampleGroups } from "./datav-chart-examples";
import { DecorationExampleGroups } from "./decoration-examples";
import { EChartsDatavExampleGroups } from "./echarts-datav-examples";
import { TextExampleGroups } from "./text-examples";
import { WidgetExampleGroups } from "./widget-examples";
import "./showcase.css";

type ShowcaseFilter = "all" | "border" | "decoration" | "widget" | "chart" | "text";
type SlotMode = "1920" | "3840";

const FILTERS: Array<{ key: ShowcaseFilter; label: string; count: number }> = [
	{ key: "all", label: "全部", count: 77 },
	{ key: "border", label: "边框成品", count: 13 },
	{ key: "decoration", label: "装饰成品", count: 13 },
	{ key: "widget", label: "数据与容器", count: 14 },
	{ key: "chart", label: "图表专题", count: 29 },
	{ key: "text", label: "文字专题", count: 8 },
];

export function ScreenShowcasePage() {
	const palette = useThemePalette();
	const [filter, setFilter] = useState<ShowcaseFilter>("all");
	const [slotMode, setSlotMode] = useState<SlotMode>("1920");
	const [paused, setPaused] = useState(false);
	const [tick, setTick] = useState(0);
	const [refreshKey, setRefreshKey] = useState(0);

	useEffect(() => {
		if (paused) return;
		const timer = window.setInterval(() => setTick((value) => value + 1), 2400);
		return () => window.clearInterval(timer);
	}, [paused]);

	function refreshAll() {
		setTick((value) => value + 1);
		setRefreshKey((value) => value + 1);
	}

	const categories: Record<Exclude<ShowcaseFilter, "all">, ShowcaseGroup[]> = {
		border: BorderExampleGroups({ tick }),
		decoration: DecorationExampleGroups({ tick }),
		widget: WidgetExampleGroups({ tick, palette }),
		chart: [
			...ChartExampleGroups({ tick, palette }),
			...DatavChartExampleGroups({ tick, palette }),
			...EChartsDatavExampleGroups({ tick, palette }),
		],
		text: TextExampleGroups({ tick, palette }),
	};
	const groups =
		filter === "all"
			? [...categories.border, ...categories.decoration, ...categories.widget, ...categories.chart, ...categories.text]
			: categories[filter];

	return (
		<PageFrame className="min-h-0">
			<PageHeader
				title="成品示例"
				description="按内部组件聚合的 77 个成品场景：同一组件的多个内容/渲染风格连续展示，相似组件合并分组；每个预览严格按大屏面板槽位（1920 单栏 360×303、3840 双栏 373×303）渲染。"
			/>
			<div className={cn("showcase-catalog", slotMode === "3840" && "is-3840")}>
				<div className="showcase-toolbar">
					<div className="showcase-tabs" role="tablist" aria-label="成品示例分类">
						{FILTERS.map((item) => (
							<button
								key={item.key}
								type="button"
								role="tab"
								aria-selected={filter === item.key}
								className={cn("showcase-tab", filter === item.key && "is-active")}
								onClick={() => setFilter(item.key)}
							>
								{item.label}
								<span>{item.count}</span>
							</button>
						))}
					</div>
					<div className="showcase-global-actions">
						<div className="showcase-mode">
							<button
								type="button"
								aria-pressed={slotMode === "1920"}
								className={cn("showcase-mode-btn", slotMode === "1920" && "is-active")}
								onClick={() => setSlotMode("1920")}
							>
								1920 · 单栏
							</button>
							<button
								type="button"
								aria-pressed={slotMode === "3840"}
								className={cn("showcase-mode-btn", slotMode === "3840" && "is-active")}
								onClick={() => setSlotMode("3840")}
							>
								3840 · 双栏
							</button>
						</div>
						<span className="showcase-clock">
							<i className={paused ? "scenario-dot is-warn" : "scenario-dot is-ok is-pulse"} />
							模拟时钟 T+{tick}
						</span>
						<ShowcaseButton onClick={() => setPaused((value) => !value)}>
							{paused ? <Play aria-hidden="true" /> : <Pause aria-hidden="true" />}
							{paused ? "继续模拟" : "暂停模拟"}
						</ShowcaseButton>
						<ShowcaseButton onClick={refreshAll}>
							<RefreshCw aria-hidden="true" />
							刷新全部
						</ShowcaseButton>
					</div>
				</div>

				<div key={refreshKey} className="showcase-sections">
					{groups.map((group) => (
						<section key={group.key} className="showcase-section">
							<header className="showcase-section-head">
								<div>
									<h2>{group.component}</h2>
									<p>{group.note}</p>
								</div>
								<span className="showcase-section-count">{group.cards.length} 个场景</span>
							</header>
							<div className="showcase-grid">{group.cards}</div>
						</section>
					))}
				</div>
			</div>
		</PageFrame>
	);
}
