import { useEffect, useRef } from "react";
import { cn } from "#/lib/utils";
import { type EChartsCoreOption, type EChartsType, echarts } from "./echarts-core";

/**
 * 单个 ECharts 画布的 React 壳：
 * 挂载时 init、卸载时 dispose，容器尺寸变化时 ResizeObserver 重算；
 * option 变化时 `clear()` + `setOption(...)`，保证区间切换 / 重播动画都能从头播放。
 */
export function EChartCanvas({
	option,
	height = 300,
	className,
	ariaLabel,
	animationKey,
}: {
	option: EChartsCoreOption;
	/** 像素高度或 CSS 长度(如 `"100%"`,用于填满 DataV 面板槽位)。 */
	height?: number | string;
	className?: string;
	ariaLabel: string;
	animationKey: string;
}) {
	const containerRef = useRef<HTMLDivElement | null>(null);
	const chartRef = useRef<EChartsType | null>(null);

	useEffect(() => {
		const container = containerRef.current;
		if (!container) return;
		const chart = echarts.init(container, undefined, { renderer: "canvas" });
		chartRef.current = chart;
		const observer = new ResizeObserver(() => {
			chart.resize();
		});
		observer.observe(container);
		return () => {
			observer.disconnect();
			chart.dispose();
			chartRef.current = null;
		};
	}, []);

	useEffect(() => {
		const chart = chartRef.current;
		if (!chart) return;
		chart.clear();
		chart.setOption(option, { notMerge: true });
		chart.resize();
	}, [option, animationKey]);

	return (
		<div
			ref={containerRef}
			role="img"
			aria-label={ariaLabel}
			className={cn("demo-echart h-full w-full min-h-0", className)}
			style={{ height }}
		/>
	);
}
