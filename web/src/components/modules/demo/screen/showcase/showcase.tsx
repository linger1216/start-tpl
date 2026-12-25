import { Pause, Play, RefreshCw } from "lucide-react";
import { useEffect, useState } from "react";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { useThemePalette } from "#/lib/theme-palette";
import { cn } from "#/lib/utils";
import { BorderExampleList } from "./border-examples";
import { ShowcaseButton } from "./card";
import { DecorationExampleList } from "./decoration-examples";
import { TextExampleList } from "./text-examples";
import { WidgetExampleList } from "./widget-examples";
import "./showcase.css";

type ShowcaseFilter = "all" | "border" | "decoration" | "widget" | "text";
type SlotMode = "1920" | "3840";

const FILTERS: Array<{ key: ShowcaseFilter; label: string; count: number }> = [
	{ key: "all", label: "全部", count: 55 },
	{ key: "border", label: "边框成品", count: 13 },
	{ key: "decoration", label: "装饰成品", count: 13 },
	{ key: "widget", label: "数据与容器", count: 21 },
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

	return (
		<PageFrame className="min-h-0">
			<PageHeader
				title="成品示例"
				description="覆盖全部 DataV 组件与文字指标样式的 55 个成品场景：每个预览严格按大屏面板槽位（1920 单栏 360×303、3840 双栏 373×303）渲染，便于直接挑选最佳效果。"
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
					{filter === "all" || filter === "border" ? (
						<section className="showcase-section">
							<header className="showcase-section-head">
								<div>
									<h2>边框成品 · 13 个场景</h2>
									<p>按真实大屏面板尺寸展示，每个 BorderBox 都匹配专属业务内容、留白与交互</p>
								</div>
								<span className="showcase-section-count">13 个组件</span>
							</header>
							<BorderExampleList tick={tick} />
						</section>
					) : null}

					{filter === "all" || filter === "decoration" ? (
						<section className="showcase-section">
							<header className="showcase-section-head">
								<div>
									<h2>装饰成品 · 13 个场景</h2>
									<p>每个 Decoration 都落在具体标题 / 分隔 / 扫描 / 加载场景中，按面板比例构图</p>
								</div>
								<span className="showcase-section-count">13 个场景</span>
							</header>
							<DecorationExampleList tick={tick} />
						</section>
					) : null}

					{filter === "all" || filter === "widget" ? (
						<section className="showcase-section">
							<header className="showcase-section-head">
								<div>
									<h2>数据与容器成品 · 21 个场景</h2>
									<p>折线图 3 种 / 柱状图 3 种，翻牌、轮播弹窗、水位、飞线、滚动表等均按面板内容构图</p>
								</div>
								<span className="showcase-section-count">21 个场景</span>
							</header>
							<WidgetExampleList tick={tick} palette={palette} />
						</section>
					) : null}

					{filter === "all" || filter === "text" ? (
						<section className="showcase-section">
							<header className="showcase-section-head">
								<div>
									<h2>文字专题 · 8 个场景</h2>
									<p>市民诉求、案件、隐患、招商、经济、民生、网格、应急等指标概览场景，按大屏面板字号层级排版</p>
								</div>
								<span className="showcase-section-count">8 个场景</span>
							</header>
							<TextExampleList tick={tick} palette={palette} />
						</section>
					) : null}
				</div>
			</div>
		</PageFrame>
	);
}
