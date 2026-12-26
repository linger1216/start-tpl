import { useMemo } from "react";
import { EChartCanvas } from "./echart-canvas";
import {
	chordOption,
	customGanttOption,
	type EChartSharedData,
	mapFlowOption,
	parallelOption,
	polarBarOption,
	radarOption,
	sankeyOption,
	sunburstOption,
	themeRiverOption,
	treemapOption,
} from "./echart-chart-options";
import { type EChartPalette, useEChartPalette } from "./echart-palette";
import type { EChartsCoreOption } from "./echarts-core";

/**
 * DataV 大屏版 ECharts 图表组件。
 *
 * 复用 `EChartCanvas`(生命周期 / 自适应 / 动画重播)与 `echart-chart-options`
 * (与 Demo 图表画廊共用同一份 option 构建器),只把取色口径切到大屏暗色
 * (`useEChartPalette("datav")`),因此同一套图表在大屏面板槽位里也能直接使用。
 */

export type DataVChartProps = {
	data: EChartSharedData;
	label: string;
	/** 首序列强调色;不传则跟随 DataV 默认天空蓝。 */
	accent?: string;
	className?: string;
};

function withAccent(palette: EChartPalette, accent?: string): EChartPalette {
	if (!accent) return palette;
	return {
		...palette,
		series: [accent, ...palette.series.slice(1)],
		primary: accent,
	};
}

function DataVCanvas({ option, label, className }: { option: EChartsCoreOption; label: string; className?: string }) {
	return <EChartCanvas option={option} ariaLabel={label} animationKey="datav" height="100%" className={className} />;
}

function DataVOptionChart({
	build,
	data,
	label,
	accent,
	className,
}: DataVChartProps & {
	build: (palette: EChartPalette, data: EChartSharedData) => EChartsCoreOption;
}) {
	const palette = useEChartPalette("datav");
	const option = useMemo(() => build(withAccent(palette, accent), data), [accent, build, data, palette]);
	return <DataVCanvas option={option} label={label} className={className} />;
}

function defineDataVChart(
	displayName: string,
	build: (palette: EChartPalette, data: EChartSharedData) => EChartsCoreOption,
) {
	function DataVChart(props: DataVChartProps) {
		return <DataVOptionChart {...props} build={build} />;
	}
	DataVChart.displayName = displayName;
	return DataVChart;
}

export const ParallelCoordinatesChart = defineDataVChart("ParallelCoordinatesChart", parallelOption);
export const MapFlowChart = defineDataVChart("MapFlowChart", mapFlowOption);
export const GanttStripChart = defineDataVChart("GanttStripChart", customGanttOption);
export const SankeyFlowChart = defineDataVChart("SankeyFlowChart", sankeyOption);
export const ChordRelationChart = defineDataVChart("ChordRelationChart", chordOption);
export const SunburstChart = defineDataVChart("SunburstChart", sunburstOption);
export const RadarChart = defineDataVChart("RadarChart", radarOption);
export const TreemapChart = defineDataVChart("TreemapChart", treemapOption);

export function ThemeRiverChart({ seed = 11, ...props }: DataVChartProps & { seed?: number }) {
	const palette = useEChartPalette("datav");
	const option = useMemo(
		() => themeRiverOption(withAccent(palette, props.accent), props.data, seed),
		[palette, props.accent, props.data, seed],
	);
	return <DataVCanvas option={option} label={props.label} className={props.className} />;
}

export function PolarBarChart({
	seed = 11,
	label,
	accent,
	className,
}: Omit<DataVChartProps, "data"> & { seed?: number }) {
	const palette = useEChartPalette("datav");
	const option = useMemo(() => polarBarOption(withAccent(palette, accent), seed), [palette, accent, seed]);
	return <DataVCanvas option={option} label={label} className={className} />;
}
