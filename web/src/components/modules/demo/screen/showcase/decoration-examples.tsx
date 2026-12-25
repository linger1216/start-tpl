import { useState } from "react";

import {
	type DataVComponent,
	Decoration1,
	Decoration2,
	Decoration3,
	Decoration4,
	Decoration5,
	Decoration6,
	Decoration7,
	Decoration8,
	Decoration9,
	Decoration10,
	Decoration11,
	Decoration12,
} from "#/components/ui/datav";
import { useThemePalette } from "#/lib/theme-palette";
import { cn } from "#/lib/utils";
import { ShowcaseButton, ShowcaseCard, type ShowcaseGroup } from "./card";
import {
	ConfigSelect,
	ConfigSlider,
	ConfigSwitch,
	ConfigThemePicker,
	resolveThemeColors,
	ShowcaseConfigPanel,
	type ThemePreset,
} from "./config";

type DecorationKind =
	| "stream"
	| "arrows"
	| "underline"
	| "divider"
	| "headline"
	| "wave"
	| "loadingDots"
	| "flyTitle"
	| "scanner"
	| "doubleLine"
	| "hexTitle"
	| "radar";

type DecorationScenarioDef = {
	name: string;
	component: string;
	Component: DataVComponent;
	title: string;
	kind: DecorationKind;
	action: string;
};

const DECORATION_SCENARIOS: DecorationScenarioDef[] = [
	{
		name: "stream",
		component: "Decoration1",
		Component: Decoration1,
		title: "实时数据流",
		kind: "stream",
		action: "刷新流量",
	},
	{
		name: "arrows",
		component: "Decoration2",
		Component: Decoration2,
		title: "双向标题分隔",
		kind: "arrows",
		action: "翻转方向",
	},
	{
		name: "underline",
		component: "Decoration3",
		Component: Decoration3,
		title: "模块标题下划线",
		kind: "underline",
		action: "切换标题",
	},
	{
		name: "divider",
		component: "Decoration4",
		Component: Decoration4,
		title: "纵向分栏分隔",
		kind: "divider",
		action: "横竖切换",
	},
	{
		name: "headline",
		component: "Decoration5",
		Component: Decoration5,
		title: "大屏主标题双线",
		kind: "headline",
		action: "切换标题",
	},
	{
		name: "wave",
		component: "Decoration6",
		Component: Decoration6,
		title: "声波律动",
		kind: "wave",
		action: "模拟语音",
	},
	{
		name: "loadingDots",
		component: "Decoration7",
		Component: Decoration7,
		title: "数据加载点阵",
		kind: "loadingDots",
		action: "切换加载状态",
	},
	{
		name: "flyTitle",
		component: "Decoration8",
		Component: Decoration8,
		title: "标题飞翼",
		kind: "flyTitle",
		action: "切换方向",
	},
	{
		name: "scanner",
		component: "Decoration9",
		Component: Decoration9,
		title: "雷达扫描装饰",
		kind: "scanner",
		action: "重新扫描",
	},
	{
		name: "doubleLine",
		component: "Decoration10",
		Component: Decoration10,
		title: "标题双线",
		kind: "doubleLine",
		action: "切换标题",
	},
	{
		name: "hexTitle",
		component: "Decoration11",
		Component: Decoration11,
		title: "六边形标题框",
		kind: "hexTitle",
		action: "切换标题",
	},
	{
		name: "radar",
		component: "Decoration12",
		Component: Decoration12,
		title: "圆盘扫描装饰",
		kind: "radar",
		action: "重播扫描",
	},
];

export function DecorationExampleGroups({ tick }: { tick: number }): ShowcaseGroup[] {
	return [
		{
			key: "decoration",
			component: "Decoration",
			note: "Decoration1–12 · 装饰配置器与全部装饰组件示例",
			cards: [
				<DecorationConfigurator key="decoration-config" tick={tick} />,
				...DECORATION_SCENARIOS.map((scenario) => (
					<DecorationScenario key={scenario.component} scenario={scenario} tick={tick} />
				)),
			],
		},
	];
}

function DecorationConfigurator({ tick }: { tick: number }) {
	const palette = useThemePalette();
	const [kindIndex, setKindIndex] = useState(0);
	const [theme, setTheme] = useState<ThemePreset>("default");
	const [reversed, setReversed] = useState(false);
	const [duration, setDuration] = useState(3);
	const [replay, setReplay] = useState(0);
	const scenario = DECORATION_SCENARIOS[kindIndex];
	const colors = resolveThemeColors(theme, palette);
	const supportsReverse = REVERSE_KINDS.has(scenario.kind);
	const supportsDuration = DURATION_KINDS.has(scenario.kind);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前：{scenario.component} · {supportsDuration ? `${duration}s` : "固定时长"} · 重播 {replay} 次
				</>
			}
			actions={<ShowcaseButton onClick={() => setReplay((value) => value + 1)}>重播动画</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="装饰配置"
					description="切换装饰组件并实时预览参数"
					onReset={() => {
						setKindIndex(0);
						setTheme("default");
						setReversed(false);
						setDuration(3);
					}}
				>
					<ConfigSelect
						label="装饰组件"
						value={String(kindIndex)}
						options={DECORATION_SCENARIOS.map((item, index) => ({
							label: item.component,
							value: String(index),
						}))}
						onChange={(value) => setKindIndex(Number(value))}
					/>
					<DecorationParamFields
						theme={theme}
						onThemeChange={setTheme}
						reversed={reversed}
						onReversedChange={setReversed}
						duration={duration}
						onDurationChange={setDuration}
						supportsReverse={supportsReverse}
						supportsDuration={supportsDuration}
					/>
				</ShowcaseConfigPanel>
			}
		>
			<DecorationDemo
				key={`${kindIndex}-${replay}`}
				scenario={scenario}
				tick={tick}
				clicks={0}
				colors={colors}
				reversed={supportsReverse ? reversed : false}
				duration={supportsDuration ? duration : defaultDuration(scenario.kind)}
			/>
		</ShowcaseCard>
	);
}

const REVERSE_KINDS = new Set<DecorationKind>(["arrows", "divider", "flyTitle"]);
const DURATION_KINDS = new Set<DecorationKind>(["arrows", "divider", "headline", "scanner"]);
const TITLE_TEXTS = ["重点指标", "运行态势", "网格治理"];

function DecorationHead({ title, subtitle, component }: { title: string; subtitle: string; component: string }) {
	return (
		<div className="decoration-scene-head">
			<div className="decoration-scene-title">
				<strong>{title}</strong>
				<small>
					{component} · {subtitle}
				</small>
			</div>
		</div>
	);
}

function DecorationParamFields({
	theme,
	onThemeChange,
	reversed,
	onReversedChange,
	duration,
	onDurationChange,
	supportsReverse,
	supportsDuration,
}: {
	theme: ThemePreset;
	onThemeChange: (value: ThemePreset) => void;
	reversed: boolean;
	onReversedChange: (value: boolean) => void;
	duration: number;
	onDurationChange: (value: number) => void;
	supportsReverse: boolean;
	supportsDuration: boolean;
}) {
	return (
		<>
			<ConfigThemePicker value={theme} onChange={onThemeChange} />
			{supportsReverse ? <ConfigSwitch label="翻转方向" checked={reversed} onChange={onReversedChange} /> : null}
			{supportsDuration ? (
				<ConfigSlider
					label="动画时长"
					value={duration}
					min={0.5}
					max={8}
					step={0.5}
					unit="s"
					onChange={onDurationChange}
				/>
			) : null}
		</>
	);
}

function defaultDuration(kind: DecorationKind) {
	if (kind === "arrows") return 6;
	if (kind === "divider" || kind === "scanner") return 3;
	if (kind === "headline") return 1.2;
	return 2;
}

function DecorationDemo({
	scenario,
	tick,
	clicks,
	colors,
	reversed,
	duration,
}: {
	scenario: DecorationScenarioDef;
	tick: number;
	clicks: number;
	colors: string[] | undefined;
	reversed: boolean;
	duration: number;
}) {
	const Decoration = scenario.Component;
	const kind = scenario.kind;
	const titleText = TITLE_TEXTS[clicks % TITLE_TEXTS.length];
	const loadingComplete = clicks % 2 === 1;

	if (kind === "stream") {
		const rate = 1284 + tick * 13 + clicks * 17;
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="实时数据接入" subtitle="DATA ACCESS STREAM" />
				<div className="decoration-stream-canvas">
					<Decoration color={colors} dur={duration} />
				</div>
				<div className="decoration-stat-row">
					<div>
						<span>今日接入</span>
						<b>{(1284000 + tick * 137 + clicks * 171).toLocaleString("zh-CN")}</b>
					</div>
					<div>
						<span>平均延迟</span>
						<b>
							32<small> ms</small>
						</b>
					</div>
					<div>
						<span>成功率</span>
						<b>
							99.98<small>%</small>
						</b>
					</div>
				</div>
				<div className="decoration-scene-foot">
					<span>GIS / 网格 / 12345 三路接入</span>
					<b>{rate.toLocaleString("zh-CN")} 条/秒</b>
				</div>
			</div>
		);
	}
	if (kind === "arrows") {
		const rows = [
			{ label: "事件接入", value: 12846 + tick * 3, color: "var(--hue-sky)" },
			{ label: "按期办结", value: 93.8 + (clicks % 3) * 0.2, color: "var(--showcase-ok)", suffix: "%" },
			{ label: "设备在线", value: 98.2 + (tick % 3) * 0.2, color: "var(--hue-teal)", suffix: "%" },
		];
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="双向标题分隔" subtitle="SECTION TITLE" />
				<div className="decoration-arrows-head">
					<div className={cn("decoration-arrow-side", reversed && "is-mirror")}>
						<Decoration color={colors} dur={duration} />
					</div>
					<strong>{titleText}</strong>
					<div className={cn("decoration-arrow-side", !reversed && "is-mirror")}>
						<Decoration color={colors} dur={duration} />
					</div>
				</div>
				<div className="decoration-scene-sub">SECTION HEADER · 模块小标题</div>
				<div className="decoration-metric-list">
					{rows.map((row) => (
						<div key={row.label} className="decoration-metric-row">
							<span>{row.label}</span>
							<div className="scenario-bar">
								<i
									style={{
										width: `${row.suffix ? row.value : Math.min(100, (row.value / 16000) * 100)}%`,
										background: row.color,
									}}
								/>
							</div>
							<b>{row.suffix ? `${row.value.toFixed(1)}${row.suffix}` : row.value.toLocaleString("zh-CN")}</b>
						</div>
					))}
				</div>
				<div className="decoration-scene-foot">
					<span>方向：{reversed ? "反向" : "正向"}</span>
					<b>实时刷新</b>
				</div>
			</div>
		);
	}
	if (kind === "underline") {
		const rows = [
			{ label: "环境卫生", value: 3260 + tick * 2, color: "var(--hue-sky)" },
			{ label: "市容秩序", value: 2846 + (tick % 4) * 3, color: "var(--hue-teal)" },
			{ label: "设施养护", value: 2418 + clicks * 5, color: "var(--hue-amber)" },
		];
		const max = Math.max(...rows.map((row) => row.value));
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title={titleText} subtitle="EVENT CATEGORY · 今日" />
				<div className="decoration-pattern-strip">
					<Decoration color={colors} dur={duration} />
				</div>
				<div className="decoration-list-block">
					{rows.map((row) => (
						<div key={row.label} className="decoration-list-row">
							<span>
								<i className="scenario-dot" style={{ background: row.color }} />
								{row.label}
							</span>
							<div className="scenario-bar">
								<i style={{ width: `${(row.value / max) * 100}%`, background: row.color }} />
							</div>
							<b>{row.value.toLocaleString("zh-CN")}</b>
						</div>
					))}
				</div>
				<div className="decoration-scene-foot">
					<span>事件分类统计 · 3 类</span>
					<b>12,846 件</b>
				</div>
			</div>
		);
	}
	if (kind === "divider") {
		const items = [
			{ label: "今日受理", value: 12846 + tick * 2 + clicks * 5, note: "待流转 648 件" },
			{ label: "今日办结", value: 12198 + (tick % 5) * 3, note: "办结率 95.0%" },
		];
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="工单流转对比" subtitle="WORK ORDER FLOW" />
				<div className={cn("decoration-divider-layout", reversed ? "is-horizontal" : "is-vertical")}>
					<div className="decoration-divider-stat">
						<span>{items[0].label}</span>
						<strong>{items[0].value.toLocaleString("zh-CN")}</strong>
						<small>{items[0].note}</small>
					</div>
					<div className={cn("decoration-divider-slot", reversed ? "is-horizontal" : "is-vertical")}>
						<Decoration color={colors} dur={duration} reverse={reversed} />
					</div>
					<div className="decoration-divider-stat">
						<span>{items[1].label}</span>
						<strong>{items[1].value.toLocaleString("zh-CN")}</strong>
						<small>{items[1].note}</small>
					</div>
				</div>
				<div className="decoration-scene-foot">
					<span>方向：{reversed ? "横向" : "纵向"}</span>
					<b>动效 {duration}s</b>
				</div>
			</div>
		);
	}
	if (kind === "headline") {
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="大屏主标题双线" subtitle="MAIN HEADLINE" />
				<div className="decoration-headline-hero">
					<Decoration color={colors} dur={duration} />
					<div className="decoration-headline-copy">
						<strong>{titleText}</strong>
						<small>URBAN OPERATION CENTER</small>
					</div>
				</div>
				<div className="decoration-stat-row">
					<div>
						<span>今日事件</span>
						<b>{(12846 + tick * 3 + clicks * 7).toLocaleString("zh-CN")}</b>
					</div>
					<div>
						<span>按期办结</span>
						<b>93.8%</b>
					</div>
					<div>
						<span>在线设备</span>
						<b>{(3280 - (tick % 3)).toLocaleString("zh-CN")}</b>
					</div>
				</div>
				<div className="decoration-scene-foot">
					<span>城市运行综合态势</span>
					<b>实时更新</b>
				</div>
			</div>
		);
	}
	if (kind === "wave") {
		const db = 42 + (tick % 12) + clicks;
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="重点区域噪声监测" subtitle="NOISE WAVE" />
				<div className="decoration-wave-canvas">
					<Decoration color={colors} dur={duration} />
				</div>
				<div className="decoration-wave-reading">
					<strong>
						{db}
						<small> dB</small>
					</strong>
					<span>昼间限值 60 dB</span>
				</div>
				<div className="decoration-scene-foot">
					<span>监测点：浦锦街道文化中心</span>
					<b>{db <= 60 ? "正常" : "超标"}</b>
				</div>
			</div>
		);
	}
	if (kind === "loadingDots") {
		const percent = loadingComplete ? 100 : 32 + (tick % 5) * 9;
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="数据同步" subtitle="DATA SYNC" />
				<div className="decoration-loading-main">
					<Decoration color={colors} dur={duration}>
						<span className="decoration-loading-text">
							{loadingComplete ? "同步完成 100%" : `数据同步中 ${percent}%`}
						</span>
					</Decoration>
					<div className="scenario-bar">
						<i style={{ width: `${percent}%` }} />
					</div>
					<span className="decoration-loading-hint">
						{loadingComplete ? "12,846 条数据已写入 · 耗时 1.8s" : "正在校验字段与权限..."}
					</span>
				</div>
				{loadingComplete ? (
					<div className="showcase-done-state decoration-done">
						<i className="scenario-dot is-ok" />
						<strong>同步完成</strong>
						<span>12,846 条数据已写入 · 耗时 1.8s</span>
					</div>
				) : (
					<div className="decoration-scene-foot">
						<span>数据源：12345 工单</span>
						<b>1.8s</b>
					</div>
				)}
			</div>
		);
	}
	if (kind === "flyTitle") {
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="标题飞翼" subtitle="TITLE WINGS" />
				<div className="decoration-wings-head">
					<div className="decoration-wing-side">
						<Decoration color={colors} dur={duration} reverse={reversed} />
					</div>
					<div className="decoration-wings-copy">
						<strong>城市运行一屏统管</strong>
						<small>CITY OPERATION COMMAND CENTER</small>
					</div>
					<div className="decoration-wing-side">
						<Decoration color={colors} dur={duration} reverse={!reversed} />
					</div>
				</div>
				<div className="decoration-stat-row">
					<div>
						<span>今日事件</span>
						<b>12,846</b>
					</div>
					<div>
						<span>办结率</span>
						<b>93.8%</b>
					</div>
					<div>
						<span>在线设备</span>
						<b>3,280</b>
					</div>
				</div>
				<div className="decoration-scene-foot">
					<span>主屏标题装饰 · 飞翼</span>
					<b>{reversed ? "反向" : "正向"}</b>
				</div>
			</div>
		);
	}
	if (kind === "scanner") {
		const targets = 24 + clicks * 2 + (tick % 3);
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="重点点位扫描" subtitle="RADAR SCAN" />
				<div className="decoration-radar-wrap">
					<Decoration color={colors} dur={duration}>
						<span className="decoration-radar-label">
							<strong>{targets}</strong>
							<small>扫描目标</small>
						</span>
					</Decoration>
				</div>
				<div className="decoration-stat-row">
					<div>
						<span>扫描半径</span>
						<b>
							2.4<small> km</small>
						</b>
					</div>
					<div>
						<span>命中点位</span>
						<b>{targets}</b>
					</div>
					<div>
						<span>异常</span>
						<b>2</b>
					</div>
				</div>
				<div className="decoration-scene-foot">
					<span>轮次 {clicks + 1}</span>
					<b>动效 {duration}s</b>
				</div>
			</div>
		);
	}
	if (kind === "doubleLine") {
		const metrics = [
			{ label: "按期办结率", value: "93.8%" },
			{ label: "群众满意率", value: "95.6%" },
			{ label: "设备在线率", value: "98.2%" },
			{ label: "平均处置", value: "2.4h" },
		];
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="标题双线" subtitle="TITLE LINES" />
				<div className="decoration-double-head">
					<div className="decoration-line-strip">
						<Decoration color={colors} dur={duration} />
					</div>
					<strong>{titleText}</strong>
					<div className="decoration-line-strip">
						<Decoration color={colors} dur={duration} />
					</div>
				</div>
				<div className="decoration-kpi-grid">
					{metrics.map((metric) => (
						<div key={metric.label} className="decoration-kpi-tile">
							<span>{metric.label}</span>
							<b>{metric.value}</b>
						</div>
					))}
				</div>
				<div className="decoration-scene-foot">
					<span>标题双线 · 重点指标</span>
					<b>实时刷新</b>
				</div>
			</div>
		);
	}
	if (kind === "hexTitle") {
		const rows = [
			{ label: "今日事件", value: 12846 + tick * 3, color: "var(--hue-sky)" },
			{ label: "今日办结", value: 12198 + (tick % 5) * 2, color: "var(--hue-teal)" },
			{ label: "待处置", value: 648 + clicks * 3, color: "var(--hue-amber)" },
		];
		const max = Math.max(...rows.map((row) => row.value));
		return (
			<div className="decoration-scene">
				<DecorationHead component={scenario.component} title="六边形标题框" subtitle="HEX TITLE" />
				<div className="decoration-hex-head">
					<Decoration color={colors} dur={duration}>
						<span className="decoration-content-text">{titleText}</span>
					</Decoration>
				</div>
				<div className="decoration-list-block">
					{rows.map((row) => (
						<div key={row.label} className="decoration-list-row">
							<span>
								<i className="scenario-dot" style={{ background: row.color }} />
								{row.label}
							</span>
							<div className="scenario-bar">
								<i style={{ width: `${(row.value / max) * 100}%`, background: row.color }} />
							</div>
							<b>{row.value.toLocaleString("zh-CN")}</b>
						</div>
					))}
				</div>
				<div className="decoration-scene-foot">
					<span>重点模块 · 六边形标题</span>
					<b>实时刷新</b>
				</div>
			</div>
		);
	}
	const percent = 92 + (clicks % 6);
	return (
		<div className="decoration-scene">
			<DecorationHead component={scenario.component} title="网格巡检扫描" subtitle="GRID INSPECTION" />
			<div className="decoration-ring-wrap">
				<div className="decoration-ring-box">
					<Decoration color={colors} dur={duration}>
						<span className="decoration-radar-label">
							<strong>{percent}%</strong>
							<small>巡检完成</small>
						</span>
					</Decoration>
				</div>
			</div>
			<div className="decoration-scene-foot">
				<span>已完成 46 / 50 网格</span>
				<b>重播 {clicks} 次</b>
			</div>
		</div>
	);
}

function DecorationScenario({ scenario, tick }: { scenario: DecorationScenarioDef; tick: number }) {
	const palette = useThemePalette();
	const [clicks, setClicks] = useState(0);
	const [theme, setTheme] = useState<ThemePreset>("default");
	const [reversed, setReversed] = useState(false);
	const [duration, setDuration] = useState(defaultDuration(scenario.kind));
	const colors = resolveThemeColors(theme, palette);
	const supportsReverse = REVERSE_KINDS.has(scenario.kind);
	const supportsDuration = DURATION_KINDS.has(scenario.kind);

	function handleAction() {
		if (supportsReverse) setReversed((value) => !value);
		setClicks((value) => value + 1);
	}

	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					{decorationStatus(scenario.kind, tick, clicks, reversed, supportsDuration ? duration : undefined)}
				</>
			}
			actions={<ShowcaseButton onClick={handleAction}>{scenario.action}</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="装饰参数"
					description="调整配色、方向与动画速度，实时预览"
					onReset={() => {
						setTheme("default");
						setReversed(false);
						setDuration(defaultDuration(scenario.kind));
					}}
				>
					<DecorationParamFields
						theme={theme}
						onThemeChange={setTheme}
						reversed={reversed}
						onReversedChange={setReversed}
						duration={duration}
						onDurationChange={setDuration}
						supportsReverse={supportsReverse}
						supportsDuration={supportsDuration}
					/>
				</ShowcaseConfigPanel>
			}
		>
			<DecorationDemo
				key={clicks}
				scenario={scenario}
				tick={tick}
				clicks={clicks}
				colors={colors}
				reversed={supportsReverse ? reversed : false}
				duration={supportsDuration ? duration : defaultDuration(scenario.kind)}
			/>
		</ShowcaseCard>
	);
}

function decorationStatus(
	kind: DecorationKind,
	tick: number,
	clicks: number,
	reversed: boolean,
	duration: number | undefined,
) {
	const speed = duration === undefined ? "" : ` · 动效 ${duration}s`;
	if (kind === "stream") return `数据流量 ${(1284 + tick * 13 + clicks * 17).toLocaleString("zh-CN")} 条/秒`;
	if (kind === "arrows" || kind === "flyTitle") return `当前方向：${reversed ? "反向" : "正向"}${speed}`;
	if (kind === "underline") return `标题已切换 ${clicks + 1} 次`;
	if (kind === "divider") return `布局方向：${reversed ? "横向" : "纵向"}${speed}`;
	if (kind === "headline") return `第 ${clicks + 1} 版标题${speed}`;
	if (kind === "doubleLine" || kind === "hexTitle") return `第 ${clicks + 1} 版标题`;
	if (kind === "wave") return `环境噪声 ${42 + (tick % 12) + clicks} dB`;
	if (kind === "loadingDots") return clicks % 2 === 1 ? "加载完成" : "加载中";
	if (kind === "scanner") return `扫描轮次 ${clicks + 1}${speed}`;
	return `圆盘扫描 ${92 + (clicks % 6)}%`;
}
