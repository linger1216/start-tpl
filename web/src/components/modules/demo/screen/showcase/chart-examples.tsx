// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import { useMemo, useState } from "react";

import { LineChart, type LineSeries } from "#/components/ui/line-chart";
import type { ThemePalette } from "#/lib/theme-palette";
import { ShowcaseButton, ShowcaseCard, type ShowcaseGroup, ShowcaseScene } from "./card";
import { ConfigColorPicker, ConfigSlider, ConfigSwitch, ShowcaseConfigPanel } from "./config";
import "./chart-examples.css";

type LineVariant = "basic" | "area" | "multi";

const LINE_VARIANTS: Record<LineVariant, { title: string; legend: string }> = {
	basic: { title: "折线图 · 单线趋势", legend: "事件上报" },
	area: { title: "折线图 · 面积渐变", legend: "办结量" },
	multi: { title: "折线图 · 多线对比", legend: "上报 / 办结" },
};

function LineExample({ variant, tick, palette }: { variant: LineVariant; tick: number; palette: ThemePalette }) {
	const meta = LINE_VARIANTS[variant];
	const [period, setPeriod] = useState<"24h" | "7d">("24h");
	const [smooth, setSmooth] = useState(variant === "area");
	const [lineWidth, setLineWidth] = useState(2);
	const [lineColor, setLineColor] = useState(variant === "area" ? palette.teal : palette.sky);
	const model = useMemo(() => {
		const labels =
			period === "24h"
				? ["08:00", "10:00", "12:00", "14:00", "16:00", "18:00", "20:00"]
				: ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
		const primaryBase = period === "24h" ? [86, 128, 156, 142, 178, 154, 118] : [120, 180, 150, 220, 260, 210, 300];
		const primary = primaryBase.map((value, index) => value + ((tick + index) % 5) * 3);
		const secondaryBase = period === "24h" ? [76, 112, 144, 136, 160, 140, 108] : [104, 156, 132, 198, 232, 186, 264];
		const secondary = secondaryBase.map((value, index) => value + ((tick + index + 2) % 4) * 2);
		const series: LineSeries[] =
			variant === "multi"
				? [
						{ id: "reported", name: "事件上报（件）", values: primary },
						{ id: "resolved", name: "事件办结（件）", values: secondary },
					]
				: [
						{
							id: variant,
							name: meta.legend,
							values: primary,
						},
					];
		return { labels, series };
	}, [variant, period, tick, meta.legend]);

	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					周期：{period === "24h" ? "24 小时" : "近 7 天"} · 指标：{meta.legend} · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setPeriod((value) => (value === "24h" ? "7d" : "24h"))}>切换周期</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="LineChart 参数"
					description="调整曲线、线宽与主色"
					onReset={() => {
						setSmooth(variant === "area");
						setLineWidth(2);
						setLineColor(variant === "area" ? palette.teal : palette.sky);
					}}
				>
					<ConfigColorPicker label="主线颜色" value={lineColor} onChange={setLineColor} />
					<ConfigSlider label="线宽" value={lineWidth} min={1} max={5} step={1} onChange={setLineWidth} />
					<ConfigSwitch label="平滑曲线" checked={smooth} onChange={setSmooth} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene
				title={`${period === "24h" ? "24 小时" : "近 7 天"} · ${
					variant === "basic" ? "单线" : variant === "area" ? "面积渐变" : "多线对比"
				}`}
				eyebrow="LINE TREND"
			>
				<div className="chart-datav-scene">
					<LineChart
						categories={model.labels}
						series={model.series}
						label={`${meta.title}：${meta.legend}`}
						smooth={smooth}
						area={variant === "area" ? "all" : "none"}
						showPoints={variant !== "area"}
						lineWidth={lineWidth}
						colors={variant === "multi" ? [palette.sky, palette.teal] : [lineColor]}
						unit="件"
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

export function ChartExampleGroups({ tick, palette }: { tick: number; palette: ThemePalette }): ShowcaseGroup[] {
	return [
		{
			key: "line-chart",
			component: "LineChart",
			note: "折线图 · 单线 / 面积渐变 / 多线对比，同一组件 3 个渲染风格",
			cards: [
				<LineExample key="line-basic" variant="basic" tick={tick} palette={palette} />,
				<LineExample key="line-area" variant="area" tick={tick} palette={palette} />,
				<LineExample key="line-multi" variant="multi" tick={tick} palette={palette} />,
			],
		},
	];
}
