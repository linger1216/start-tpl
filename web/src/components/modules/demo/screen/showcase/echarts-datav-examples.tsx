import { useState } from "react";

import {
	ChordRelationChart,
	GanttStripChart,
	MapFlowChart,
	ParallelCoordinatesChart,
	PolarBarChart,
	RadarChart,
	SankeyFlowChart,
	SunburstChart,
	ThemeRiverChart,
	TreemapChart,
} from "#/components/ui/datav-echarts";
import type { ThemePalette } from "#/lib/theme-palette";
import { buildChartsData } from "../../charts/data";
import { ShowcaseCard, type ShowcaseGroup, ShowcaseScene } from "./card";
import { ConfigColorPicker, ShowcaseConfigPanel } from "./config";

/** 确定性模拟数据 —— 与图表 Demo 页同一口径,大屏槽位里直接复用同一批 ECharts option 构建器。 */
const CHART_DATA = buildChartsData("30d", null);

type DataVExampleDefinition = {
	key: string;
	component: string;
	note: string;
	title: string;
	eyebrow: string;
	status: string;
	configTitle: string;
	configDescription: string;
	render: (accent: string) => React.ReactNode;
};

const EXAMPLE_DEFINITIONS: DataVExampleDefinition[] = [
	{
		key: "echarts-parallel",
		component: "ParallelCoordinatesChart",
		note: "ECharts 平行坐标图 · 五维效能并排对比,支持强调色切换",
		title: "街镇多维效能平行坐标",
		eyebrow: "PARALLEL COORDINATES",
		status: "ECharts · 平行坐标",
		configTitle: "平行坐标参数",
		configDescription: "调整首条坐标线的强调色",
		render: (accent) => <ParallelCoordinatesChart data={CHART_DATA} accent={accent} label="街镇多维效能平行坐标图" />,
	},
	{
		key: "echarts-map-flow",
		component: "MapFlowChart",
		note: "ECharts 地图流向 · 区域着色 + 涟漪散点 + 动态流向线",
		title: "街镇分布与事件流向",
		eyebrow: "MAP · LINES · EFFECT SCATTER",
		status: "ECharts · 地图流向",
		configTitle: "地图流向参数",
		configDescription: "调整区域与流向线的强调色",
		render: (accent) => <MapFlowChart data={CHART_DATA} accent={accent} label="街镇分布与事件流向地图" />,
	},
	{
		key: "echarts-theme-river",
		component: "ThemeRiverChart",
		note: "ECharts 主题河流图 · 五类事件月度此消彼长",
		title: "事件主题河流图",
		eyebrow: "THEME RIVER",
		status: "ECharts · 主题河流",
		configTitle: "主题河流参数",
		configDescription: "调整首条河流带的强调色",
		render: (accent) => <ThemeRiverChart data={CHART_DATA} accent={accent} label="事件分类月度主题河流图" />,
	},
	{
		key: "echarts-gantt",
		component: "GanttStripChart",
		note: "ECharts 自定义系列 · 街镇工单处置窗口胶囊甘特条",
		title: "工单处置甘特条",
		eyebrow: "CUSTOM SERIES · GANTT",
		status: "ECharts · 自定义系列",
		configTitle: "甘特条参数",
		configDescription: "调整首条进度胶囊的强调色",
		render: (accent) => <GanttStripChart data={CHART_DATA} accent={accent} label="街镇工单处置窗口甘特条" />,
	},
	{
		key: "echarts-sankey",
		component: "SankeyFlowChart",
		note: "ECharts 桑基图 · 来源、分类与处置去向三段流向",
		title: "来源到归口的流转",
		eyebrow: "SANKEY FLOW",
		status: "ECharts · 桑基图",
		configTitle: "桑基流参数",
		configDescription: "调整首段流带的强调色",
		render: (accent) => <SankeyFlowChart data={CHART_DATA} accent={accent} label="事件来源到处置去向桑基图" />,
	},
	{
		key: "echarts-chord",
		component: "ChordRelationChart",
		note: "ECharts 和弦图 · 分类交叉协同关系与高亮联动",
		title: "事件类型协同关系",
		eyebrow: "CHORD RELATION",
		status: "ECharts · 和弦图",
		configTitle: "和弦图参数",
		configDescription: "调整首个分类节点的强调色",
		render: (accent) => <ChordRelationChart data={CHART_DATA} accent={accent} label="事件类型协同关系和弦图" />,
	},
	{
		key: "echarts-sunburst",
		component: "SunburstChart",
		note: "ECharts 旭日图 · 分类到街镇的两层占比展开",
		title: "分类层级旭日图",
		eyebrow: "SUNBURST",
		status: "ECharts · 旭日图",
		configTitle: "旭日图参数",
		configDescription: "调整首个分类扇区的强调色",
		render: (accent) => <SunburstChart data={CHART_DATA} accent={accent} label="事件分类与街镇层级旭日图" />,
	},
	{
		key: "echarts-radar",
		component: "RadarChart",
		note: "ECharts 雷达图 · 两个街镇五维效能对比",
		title: "街镇效能雷达",
		eyebrow: "RADAR",
		status: "ECharts · 雷达图",
		configTitle: "雷达图参数",
		configDescription: "调整主序列的描边与填充色",
		render: (accent) => <RadarChart data={CHART_DATA} accent={accent} label="街镇事件处置效能五维雷达图" />,
	},
	{
		key: "echarts-treemap",
		component: "TreemapChart",
		note: "ECharts 矩形树图 · 分类体量与街镇分布同框",
		title: "分类与街镇矩形树图",
		eyebrow: "TREEMAP",
		status: "ECharts · 矩形树图",
		configTitle: "矩形树图参数",
		configDescription: "调整首个分类区块的强调色",
		render: (accent) => <TreemapChart data={CHART_DATA} accent={accent} label="事件分类与街镇矩形树图" />,
	},
	{
		key: "echarts-polar-bar",
		component: "PolarBarChart",
		note: "ECharts 极坐标柱状图 · 十二个月事件节律",
		title: "月度事件节律",
		eyebrow: "POLAR BAR",
		status: "ECharts · 极坐标柱状",
		configTitle: "极坐标柱参数",
		configDescription: "调整月份柱的强调色",
		render: (accent) => <PolarBarChart accent={accent} label="十二个月事件量极坐标柱状图" />,
	},
];

function DataVExampleCard({
	definition,
	tick,
	palette,
}: {
	definition: DataVExampleDefinition;
	tick: number;
	palette: ThemePalette;
}) {
	const [accent, setAccent] = useState(palette.sky);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					{definition.status} · T+{tick}
				</>
			}
			config={
				<ShowcaseConfigPanel
					title={definition.configTitle}
					description={definition.configDescription}
					onReset={() => setAccent(palette.sky)}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title={definition.title} eyebrow={definition.eyebrow} className="chart-scene">
				<div className="chart-datav-scene">{definition.render(accent)}</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

export function EChartsDatavExampleGroups({ tick, palette }: { tick: number; palette: ThemePalette }): ShowcaseGroup[] {
	return EXAMPLE_DEFINITIONS.map((definition) => ({
		key: definition.key,
		component: definition.component,
		note: definition.note,
		cards: [<DataVExampleCard key={definition.key} definition={definition} tick={tick} palette={palette} />],
	}));
}
