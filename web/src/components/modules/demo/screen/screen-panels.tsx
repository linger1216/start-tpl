import type { LucideIcon } from "lucide-react";
import {
	Activity,
	AlertTriangle,
	BarChart3,
	Building2,
	Clock3,
	Grid3x3,
	MapPinned,
	PieChart,
	Radio,
	TrendingUp,
	Users,
	Wifi,
} from "lucide-react";
import { type ReactNode, useMemo } from "react";
import {
	ActiveRingChart,
	BorderBox1,
	BorderBox3,
	BorderBox8,
	BorderBox12,
	BorderBox13,
	CapsuleChart,
	Decoration3,
	Decoration11,
	DigitalFlop,
	PercentPond,
	ScrollBoard,
	ScrollRankingBoard,
	WaterLevelPond,
} from "#/components/ui/datav";
import { type ThemePalette, withAlpha } from "#/lib/theme-palette";
import {
	ALERT_TYPES,
	AREA_EVENTS,
	DEPARTMENT_RANKING,
	DEVICE_ONLINE,
	DUTY_STATS,
	EVENT_CATEGORIES,
	GRID_PASS_RATE,
	HOURLY_TREND,
	RECENT_EVENTS,
	SCREEN_SUMMARY,
	STREET_RANKING,
} from "./data";

const PANEL_FRAMES = [BorderBox12, BorderBox8, BorderBox3, BorderBox13, BorderBox1, BorderBox12] as const;

export type ScreenPanelKey =
	| "overview"
	| "category"
	| "street"
	| "disposal"
	| "grid"
	| "focus"
	| "trend"
	| "events"
	| "department"
	| "alerts"
	| "duty"
	| "devices";

export type ScreenPanelSpec = {
	key: ScreenPanelKey;
	title: string;
	subtitle: string;
	icon: LucideIcon;
};

export const LEFT_PANEL_SPECS: ScreenPanelSpec[] = [
	{ key: "overview", title: "事件总览", subtitle: "EVENT OVERVIEW", icon: Activity },
	{ key: "category", title: "事件分类", subtitle: "CATEGORY SHARE", icon: PieChart },
	{ key: "street", title: "街镇排行", subtitle: "STREET RANKING", icon: BarChart3 },
	{ key: "disposal", title: "处置时效", subtitle: "DISPOSAL EFFICIENCY", icon: Clock3 },
	{ key: "grid", title: "网格达标", subtitle: "GRID PASS RATE", icon: Grid3x3 },
	{ key: "focus", title: "重点区域", subtitle: "FOCUS AREAS", icon: MapPinned },
];

export const RIGHT_PANEL_SPECS: ScreenPanelSpec[] = [
	{ key: "trend", title: "趋势分析", subtitle: "24H TREND", icon: TrendingUp },
	{ key: "events", title: "实时事件", subtitle: "LIVE EVENTS", icon: Radio },
	{ key: "department", title: "部门响应", subtitle: "DEPARTMENT RANKING", icon: Building2 },
	{ key: "alerts", title: "告警分布", subtitle: "ALERT TYPES", icon: AlertTriangle },
	{ key: "duty", title: "值班力量", subtitle: "DUTY TEAMS", icon: Users },
	{ key: "devices", title: "设备在线", subtitle: "DEVICE ONLINE", icon: Wifi },
];

export function ScreenPanel({
	spec,
	index,
	palette,
	children,
}: {
	spec: ScreenPanelSpec;
	index: number;
	palette: ThemePalette;
	children: ReactNode;
}) {
	const Frame = PANEL_FRAMES[index % PANEL_FRAMES.length];
	const Icon = spec.icon;
	const warm = spec.key === "alerts" || spec.key === "duty" || spec.key === "disposal";
	const colors = warm ? [palette.amber, palette.orange] : [palette.blue, palette.sky];
	return (
		<Frame color={colors} backgroundColor="transparent" className="dv-screen-panel-frame">
			<div className="dv-screen-panel">
				<header className="dv-screen-panel-head">
					<span className="dv-screen-panel-icon">
						<Icon aria-hidden="true" />
					</span>
					<div className="dv-screen-panel-title">
						<strong>{spec.title}</strong>
						<small>{spec.subtitle}</small>
					</div>
					<Decoration3 color={[palette.sky, "transparent"]} className="dv-screen-panel-deco" />
					<Decoration11 color={[palette.blue, palette.sky]} className="dv-screen-panel-mark" />
				</header>
				<div className="dv-screen-panel-body">{children}</div>
			</div>
		</Frame>
	);
}

function FlopNumber({
	value,
	suffix,
	color,
	fontSize = 28,
	toFixed = 0,
}: {
	value: number;
	suffix?: string;
	color: string;
	fontSize?: number;
	toFixed?: number;
}) {
	const config = useMemo(
		() => ({
			number: [value],
			content: `{nt}${suffix ?? ""}`,
			toFixed,
			textAlign: "left",
			style: { fontSize, fill: color, fontFamily: "inherit" },
			animationFrame: 36,
		}),
		[value, suffix, color, fontSize, toFixed],
	);
	return <DigitalFlop config={config} className="dv-screen-flop" />;
}

function OverviewPanel({ palette }: { palette: ThemePalette }) {
	const cards = [
		{ label: "事件总量", value: SCREEN_SUMMARY.totalEvents, suffix: "件", color: palette.sky, hint: "较昨日 +4.8%" },
		{ label: "今日上报", value: SCREEN_SUMMARY.todayEvents, suffix: "件", color: palette.teal, hint: "实时更新" },
		{
			label: "按期办结率",
			value: SCREEN_SUMMARY.resolvedRate,
			suffix: "%",
			color: palette.emerald,
			hint: "目标 ≥ 92%",
		},
		{ label: "平均处置", value: SCREEN_SUMMARY.avgResponse, suffix: "h", color: palette.amber, hint: "较上周 -0.6h" },
	];
	return (
		<div className="dv-screen-overview">
			<div className="dv-screen-kpi-grid">
				{cards.map((card) => (
					<div key={card.label} className="dv-screen-kpi-card">
						<span className="dv-screen-kpi-label">{card.label}</span>
						<FlopNumber
							value={card.value}
							suffix={card.suffix}
							color={card.color}
							toFixed={card.suffix === "%" || card.suffix === "h" ? 1 : 0}
							fontSize={26}
						/>
						<span className="dv-screen-kpi-hint">{card.hint}</span>
					</div>
				))}
			</div>
			<div className="dv-screen-overview-foot">
				<span>在办事件</span>
				<strong>1,264</strong>
				<span>今日办结</span>
				<strong>1,198</strong>
				<span>超期预警</span>
				<strong className="is-warn">12</strong>
			</div>
		</div>
	);
}

function CategoryPanel({ palette }: { palette: ThemePalette }) {
	const config = useMemo(
		() => ({
			radius: "58%",
			activeRadius: "66%",
			lineWidth: 14,
			activeTimeGap: 2600,
			data: EVENT_CATEGORIES,
			color: [palette.sky, palette.teal, palette.amber, palette.violet, palette.rose],
			digitalFlopStyle: { fontSize: 20, fill: palette.text, fontFamily: "inherit" },
			digitalFlopToFixed: 0,
			digitalFlopUnit: "件",
		}),
		[palette],
	);
	return (
		<div className="dv-screen-category">
			<div className="dv-screen-ring">
				<ActiveRingChart config={config} className="dv-screen-ring-chart" />
			</div>
			<div className="dv-screen-legend-list">
				{EVENT_CATEGORIES.map((item, index) => (
					<div key={item.name} className="dv-screen-legend-row">
						<span className={`dv-screen-dot tone-${["sky", "teal", "amber", "violet", "rose"][index]}`} />
						<span className="dv-screen-legend-name">{item.name}</span>
						<span className="dv-screen-legend-value">{item.value.toLocaleString("zh-CN")}</span>
					</div>
				))}
			</div>
		</div>
	);
}

function StreetPanel() {
	const config = useMemo(
		() => ({
			data: STREET_RANKING,
			rowNum: 5,
			waitTime: 2400,
			unit: "件",
			sort: true,
		}),
		[],
	);
	return (
		<div className="dv-screen-ranking">
			<div className="dv-screen-ranking-head">
				<span>街镇</span>
				<span>事件量</span>
			</div>
			<ScrollRankingBoard config={config} className="dv-screen-ranking-board" />
			<div className="dv-screen-ranking-foot">
				<span className="dv-screen-dot tone-teal" />
				<span>浦锦街道本月累计 12,846 件</span>
				<span className="dv-screen-ranking-accent">TOP 1</span>
			</div>
		</div>
	);
}

function DisposalPanel({ palette }: { palette: ThemePalette }) {
	const rateConfig = useMemo(
		() => ({
			value: 94.6,
			colors: [palette.sky, palette.teal],
			textColor: palette.text,
			formatter: "{value}%",
			borderWidth: 2,
			borderGap: 2,
		}),
		[palette],
	);
	const closeConfig = useMemo(
		() => ({
			value: 91.2,
			colors: [palette.amber, palette.orange],
			textColor: palette.text,
			formatter: "{value}%",
			borderWidth: 2,
			borderGap: 2,
		}),
		[palette],
	);
	return (
		<div className="dv-screen-disposal">
			<div className="dv-screen-pond-item">
				<div className="dv-screen-pond">
					<PercentPond config={rateConfig} className="dv-screen-percent-pond" />
				</div>
				<strong>按期办结率</strong>
				<span>目标 92% · 已完成</span>
			</div>
			<div className="dv-screen-pond-item">
				<div className="dv-screen-pond">
					<PercentPond config={closeConfig} className="dv-screen-percent-pond" />
				</div>
				<strong>归档闭环率</strong>
				<span>较上周 +1.8%</span>
			</div>
			<div className="dv-screen-disposal-foot">
				<Decoration3 color={[palette.sky, "transparent"]} className="dv-screen-wide-deco" />
				<span>平均响应 1.6h</span>
				<span>平均处置 8.4h</span>
			</div>
		</div>
	);
}

function GridPanel({ palette }: { palette: ThemePalette }) {
	const config = useMemo(
		() => ({
			data: GRID_PASS_RATE,
			colors: [palette.sky, palette.teal, palette.emerald, palette.amber, palette.violet, palette.blue],
			unit: "%",
			showValue: true,
		}),
		[palette],
	);
	return (
		<div className="dv-screen-grid-panel">
			<div className="dv-screen-grid-stat">
				<span>责任网格</span>
				<FlopNumber value={SCREEN_SUMMARY.activeGrids} color={palette.sky} fontSize={24} />
			</div>
			<div className="dv-screen-grid-chart">
				<CapsuleChart config={config} className="dv-screen-capsule" />
			</div>
			<div className="dv-screen-grid-foot">
				<span>消防网格 {SCREEN_SUMMARY.fireGrids} 个</span>
				<span>达标网格 97.2%</span>
			</div>
		</div>
	);
}

function FocusPanel({ palette }: { palette: ThemePalette }) {
	const config = useMemo(
		() => ({
			data: AREA_EVENTS,
			colors: [palette.sky, palette.teal, palette.emerald, palette.amber, palette.violet],
			unit: "件",
			showValue: true,
		}),
		[palette],
	);
	return (
		<div className="dv-screen-focus">
			<CapsuleChart config={config} className="dv-screen-capsule" />
			<div className="dv-screen-focus-foot">
				<span>重点点位 18 处</span>
				<span>巡查覆盖率 96.4%</span>
			</div>
		</div>
	);
}

function TrendChart({ palette }: { palette: ThemePalette }) {
	const max = Math.max(...HOURLY_TREND.map((item) => Math.max(item.reported, item.resolved))) * 1.12;
	const width = 336;
	const height = 132;
	const bottom = 128;
	const top = 12;
	const x = (index: number) => 4 + (index / (HOURLY_TREND.length - 1)) * width;
	const y = (value: number) => bottom - (value / max) * (bottom - top);
	const reportedPoints = HOURLY_TREND.map((item, index) => [x(index), y(item.reported)] as const);
	const resolvedPoints = HOURLY_TREND.map((item, index) => [x(index), y(item.resolved)] as const);
	const pathOf = (points: ReadonlyArray<readonly [number, number]>) =>
		points.map(([px, py], index) => `${index === 0 ? "M" : "L"} ${px.toFixed(1)} ${py.toFixed(1)}`).join(" ");
	const reportedPath = pathOf(reportedPoints);
	const resolvedPath = pathOf(resolvedPoints);
	const areaPath = `${reportedPath} L ${x(HOURLY_TREND.length - 1).toFixed(1)} ${bottom} L 4 ${bottom} Z`;
	return (
		<div className="dv-screen-trend">
			<div className="dv-screen-trend-legend">
				<span>
					<i className="dv-screen-dot tone-sky" /> 上报事件
				</span>
				<span>
					<i className="dv-screen-dot tone-teal" /> 已办结
				</span>
				<span className="dv-screen-trend-total">
					合计 <strong>{HOURLY_TREND.reduce((sum, item) => sum + item.reported, 0)}</strong> 件
				</span>
			</div>
			<div className="dv-screen-trend-chart">
				<svg
					viewBox={`0 0 ${width + 8} ${height + 8}`}
					preserveAspectRatio="none"
					role="img"
					aria-label="近 12 小时事件趋势"
				>
					{[0.25, 0.5, 0.75, 1].map((ratio) => (
						<line
							key={ratio}
							x1="4"
							x2={width + 4}
							y1={bottom - ratio * (bottom - top)}
							y2={bottom - ratio * (bottom - top)}
							className="dv-screen-trend-grid"
						/>
					))}
					<path d={areaPath} fill={palette.sky} fillOpacity={0.16} stroke="none" />
					<path d={reportedPath} className="dv-screen-trend-line is-reported" vectorEffect="non-scaling-stroke" />
					<path d={resolvedPath} className="dv-screen-trend-line is-resolved" vectorEffect="non-scaling-stroke" />
					{reportedPoints.map(([px, py], index) => (
						<circle key={HOURLY_TREND[index].label} cx={px} cy={py} r="2.4" className="dv-screen-trend-point" />
					))}
				</svg>
			</div>
			<div className="dv-screen-trend-axis">
				{HOURLY_TREND.filter((_, index) => index % 2 === 0).map((item) => (
					<span key={item.label}>{item.label}</span>
				))}
			</div>
		</div>
	);
}

function TrendPanel({ palette }: { palette: ThemePalette }) {
	return <TrendChart palette={palette} />;
}

function EventsPanel({ palette }: { palette: ThemePalette }) {
	const config = useMemo(
		() => ({
			header: ["时间", "街镇", "事件", "状态"],
			data: RECENT_EVENTS,
			rowNum: 6,
			headerHeight: 28,
			columnWidth: [54, 104, 116],
			align: ["center", "left", "left", "center"],
			headerBGC: withAlpha(palette.sky, 0.24),
			oddRowBGC: withAlpha(palette.ink, 0.12),
			evenRowBGC: withAlpha(palette.ink, 0.34),
			waitTime: 2600,
			index: false,
			hoverPause: true,
		}),
		[palette],
	);
	return (
		<div className="dv-screen-events">
			<ScrollBoard config={config} className="dv-screen-scroll-board" />
		</div>
	);
}

function DepartmentPanel() {
	const config = useMemo(
		() => ({
			data: DEPARTMENT_RANKING,
			rowNum: 5,
			waitTime: 2500,
			unit: "件",
			sort: true,
		}),
		[],
	);
	return (
		<div className="dv-screen-ranking">
			<div className="dv-screen-ranking-head">
				<span>响应部门</span>
				<span>处置量</span>
			</div>
			<ScrollRankingBoard config={config} className="dv-screen-ranking-board" />
			<div className="dv-screen-ranking-foot">
				<span className="dv-screen-dot tone-amber" />
				<span>平均响应时长 1.6h · 环比 -12%</span>
				<span className="dv-screen-ranking-accent">SLA</span>
			</div>
		</div>
	);
}

function AlertsPanel({ palette }: { palette: ThemePalette }) {
	const config = useMemo(
		() => ({
			data: ALERT_TYPES,
			colors: [palette.rose, palette.amber, palette.orange, palette.violet, palette.sky],
			unit: "条",
			showValue: true,
		}),
		[palette],
	);
	return (
		<div className="dv-screen-alerts">
			<div className="dv-screen-alert-summary">
				<span className="dv-screen-alert-badge">今日预警 258 条</span>
				<span>已处置 241 条</span>
			</div>
			<CapsuleChart config={config} className="dv-screen-capsule" />
		</div>
	);
}

function DutyPanel({ palette }: { palette: ThemePalette }) {
	const waterConfig = useMemo(
		() => ({
			data: [76],
			shape: "roundRect",
			waveNum: 2,
			waveHeight: 24,
			waveOpacity: 0.35,
			colors: [palette.sky, palette.teal],
			formatter: "{value}%",
		}),
		[palette],
	);
	return (
		<div className="dv-screen-duty">
			<div className="dv-screen-duty-pond">
				<WaterLevelPond config={waterConfig} className="dv-screen-water-pond" />
				<span>在岗率</span>
			</div>
			<div className="dv-screen-duty-list">
				{DUTY_STATS.map((item) => (
					<div key={item.label} className="dv-screen-duty-row">
						<span>{item.label}</span>
						<strong>{item.value}</strong>
						<i className="dv-screen-duty-bar">
							<b style={{ width: `${Math.min(100, (Number(item.value) / 186) * 100)}%` }} />
						</i>
					</div>
				))}
			</div>
		</div>
	);
}

function DevicesPanel({ palette }: { palette: ThemePalette }) {
	const config = useMemo(
		() => ({
			value: SCREEN_SUMMARY.onlineRate,
			colors: [palette.emerald, palette.teal],
			textColor: palette.text,
			formatter: "{value}%",
			borderWidth: 2,
			borderGap: 2,
		}),
		[palette],
	);
	return (
		<div className="dv-screen-devices">
			<div className="dv-screen-device-pond">
				<PercentPond config={config} className="dv-screen-percent-pond" />
				<span>设备在线率</span>
			</div>
			<div className="dv-screen-device-list">
				{DEVICE_ONLINE.map((item) => (
					<div key={item.name} className="dv-screen-device-row">
						<span>{item.name}</span>
						<strong>{item.value}%</strong>
						<small>{item.count}</small>
					</div>
				))}
				<div className="dv-screen-device-total">
					<FlopNumber value={3280} suffix="路" color={palette.sky} fontSize={18} />
					<span>视频监控接入</span>
				</div>
			</div>
		</div>
	);
}

export function ScreenPanelContent({ kind, palette }: { kind: ScreenPanelKey; palette: ThemePalette }) {
	switch (kind) {
		case "overview":
			return <OverviewPanel palette={palette} />;
		case "category":
			return <CategoryPanel palette={palette} />;
		case "street":
			return <StreetPanel />;
		case "disposal":
			return <DisposalPanel palette={palette} />;
		case "grid":
			return <GridPanel palette={palette} />;
		case "focus":
			return <FocusPanel palette={palette} />;
		case "trend":
			return <TrendPanel palette={palette} />;
		case "events":
			return <EventsPanel palette={palette} />;
		case "department":
			return <DepartmentPanel />;
		case "alerts":
			return <AlertsPanel palette={palette} />;
		case "duty":
			return <DutyPanel palette={palette} />;
		case "devices":
			return <DevicesPanel palette={palette} />;
		default:
			return null;
	}
}
