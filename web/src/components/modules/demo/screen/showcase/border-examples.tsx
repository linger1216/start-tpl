import {
	Activity,
	Car,
	ClipboardCheck,
	Gauge,
	ListChecks,
	type LucideIcon,
	MessageSquare,
	Network,
	Package,
	TriangleAlert,
	Users,
	Waves,
	Wind,
	Zap,
} from "lucide-react";
import { Fragment, useState } from "react";

import {
	BorderBox1,
	BorderBox2,
	BorderBox3,
	BorderBox4,
	BorderBox5,
	BorderBox6,
	BorderBox7,
	BorderBox8,
	BorderBox9,
	BorderBox10,
	BorderBox11,
	BorderBox12,
	BorderBox13,
	type DataVComponent,
} from "#/components/ui/datav";
import { useThemePalette, withAlpha } from "#/lib/theme-palette";
import { cn } from "#/lib/utils";
import { ShowcaseButton, ShowcaseCard, type ShowcaseGroup } from "./card";
import { ConfigSelect, ConfigThemePicker, resolveThemeColors, ShowcaseConfigPanel, type ThemePreset } from "./config";

type BorderKind =
	| "overview"
	| "queue"
	| "metrics"
	| "alert"
	| "inspection"
	| "environment"
	| "duty"
	| "drainage"
	| "traffic"
	| "energy"
	| "supplies"
	| "community"
	| "command";

type BorderScenarioDef = {
	component: string;
	Component: DataVComponent;
	title: string;
	subtitle: string;
	kind: BorderKind;
	action: string;
	Icon: LucideIcon;
};

const BORDER_SCENARIOS: BorderScenarioDef[] = [
	{
		component: "BorderBox1",
		Component: BorderBox1,
		title: "城市运行总览",
		subtitle: "CITY OPERATION OVERVIEW",
		Icon: Activity,
		kind: "overview",
		action: "模拟上报",
	},
	{
		component: "BorderBox2",
		Component: BorderBox2,
		title: "工单处置队列",
		subtitle: "WORK ORDER QUEUE",
		Icon: ListChecks,
		kind: "queue",
		action: "模拟上报",
	},
	{
		component: "BorderBox3",
		Component: BorderBox3,
		title: "核心指标监测",
		subtitle: "KEY METRICS",
		Icon: Gauge,
		kind: "metrics",
		action: "刷新指标",
	},
	{
		component: "BorderBox4",
		Component: BorderBox4,
		title: "消防通道预警",
		subtitle: "FIRE LANE ALERT",
		Icon: TriangleAlert,
		kind: "alert",
		action: "模拟告警",
	},
	{
		component: "BorderBox5",
		Component: BorderBox5,
		title: "网格巡检进度",
		subtitle: "GRID INSPECTION",
		Icon: ClipboardCheck,
		kind: "inspection",
		action: "模拟巡检",
	},
	{
		component: "BorderBox6",
		Component: BorderBox6,
		title: "环境质量监测",
		subtitle: "ENVIRONMENT MONITOR",
		Icon: Wind,
		kind: "environment",
		action: "切换站点",
	},
	{
		component: "BorderBox7",
		Component: BorderBox7,
		title: "夜间值班力量",
		subtitle: "DUTY ROSTER",
		Icon: Users,
		kind: "duty",
		action: "切换班次",
	},
	{
		component: "BorderBox8",
		Component: BorderBox8,
		title: "排水防涝监测",
		subtitle: "DRAINAGE MONITOR",
		Icon: Waves,
		kind: "drainage",
		action: "启停泵站",
	},
	{
		component: "BorderBox9",
		Component: BorderBox9,
		title: "道路通行态势",
		subtitle: "TRAFFIC STATUS",
		Icon: Car,
		kind: "traffic",
		action: "模拟拥堵",
	},
	{
		component: "BorderBox10",
		Component: BorderBox10,
		title: "楼宇能耗监测",
		subtitle: "ENERGY MONITOR",
		Icon: Zap,
		kind: "energy",
		action: "切换峰谷",
	},
	{
		component: "BorderBox11",
		Component: BorderBox11,
		title: "应急物资调拨",
		subtitle: "EMERGENCY SUPPLIES",
		Icon: Package,
		kind: "supplies",
		action: "模拟调拨",
	},
	{
		component: "BorderBox12",
		Component: BorderBox12,
		title: "社区服务工单",
		subtitle: "COMMUNITY SERVICE",
		Icon: MessageSquare,
		kind: "community",
		action: "模拟派单",
	},
	{
		component: "BorderBox13",
		Component: BorderBox13,
		title: "指挥联动看板",
		subtitle: "COMMAND LINK",
		Icon: Network,
		kind: "command",
		action: "模拟联动",
	},
];

const ALL_BORDERS = BORDER_SCENARIOS.map((scenario) => ({ name: scenario.component, Component: scenario.Component }));

const ENERGY_BAR_KEYS = ["e1", "e2", "e3", "e4", "e5", "e6", "e7", "e8", "e9", "e10"];
const SIGNAL_BAR_KEYS = ["s1", "s2", "s3", "s4"];

const DUTY_SHIFTS = [
	{ name: "白班", time: "08:00 – 18:00", stats: [142, 45, 8], lead: "张敏 · 城运中心" },
	{ name: "夜班", time: "18:00 – 08:00", stats: [86, 27, 4], lead: "王磊 · 应急指挥" },
	{ name: "备勤", time: "24 小时待命", stats: [38, 12, 6], lead: "陈晨 · 值班室" },
];

const ENVIRONMENT_STATIONS = [
	{ name: "浦锦环境监测站", aqi: 38, temp: 24.6, humidity: 58 },
	{ name: "江川环境监测站", aqi: 52, temp: 23.8, humidity: 64 },
	{ name: "七宝环境监测站", aqi: 76, temp: 25.2, humidity: 49 },
];

function clamp(value: number, min: number, max: number) {
	return Math.max(min, Math.min(max, value));
}

function scenarioContent(kind: BorderKind, tick: number, clicks: number) {
	const wave = (tick % 5) * 2;
	if (kind === "overview") {
		const events = 12846 + tick * 3 + clicks * 7;
		const devices = 3280 - (tick % 3);
		const duty = 142 + (clicks % 5);
		const stats = [
			{
				label: "今日事件",
				value: events.toLocaleString("zh-CN"),
				note: `较昨日 +${(3.1 + (clicks % 4) * 0.2).toFixed(1)}%`,
			},
			{ label: "在线设备", value: devices.toLocaleString("zh-CN"), note: "在线率 98.6%" },
			{ label: "值班人员", value: String(duty), note: "3 个班次在岗" },
		];
		return (
			<>
				<div className="scenario-overview-stats">
					{stats.map((item) => (
						<div key={item.label} className="scenario-overview-item">
							<span>{item.label}</span>
							<strong>{item.value}</strong>
							<small>{item.note}</small>
						</div>
					))}
				</div>
				<div className="scenario-overview-foot">
					<span className="scenario-overview-live">
						<i className="scenario-dot is-ok is-pulse" />
						实时接入
					</span>
					<span>更新于 09:{String(30 + ((tick + clicks) % 29)).padStart(2, "0")}</span>
				</div>
			</>
		);
	}
	if (kind === "queue") {
		const pending = clamp(36 + clicks * 2 - (tick % 4), 1, 99);
		const handling = 18 + (tick % 5) + (clicks % 3);
		const review = 6 + (clicks % 4);
		const total = pending + handling + review;
		const rows = [
			{ label: "待派单", value: pending, dot: "is-warn", color: "var(--showcase-warn)" },
			{ label: "处置中", value: handling, dot: "is-ok is-pulse", color: "var(--hue-sky)" },
			{ label: "复核归档", value: review, dot: "is-ok", color: "var(--hue-teal)" },
		];
		return (
			<div className="scenario-queue">
				<div className="scenario-queue-head">
					<span>在办工单合计</span>
					<strong>
						{total}
						<small> 件</small>
					</strong>
				</div>
				<div className="scenario-queue-list">
					{rows.map((row) => (
						<div key={row.label} className="scenario-queue-row">
							<span>
								<i className={cn("scenario-dot", row.dot)} />
								{row.label}
							</span>
							<div className="scenario-bar">
								<i style={{ width: `${(row.value / total) * 100}%`, background: row.color }} />
							</div>
							<b>{row.value}</b>
						</div>
					))}
				</div>
				<div className="scenario-queue-foot">
					<span>最久等待 04:18</span>
					<span>超时 0 件</span>
				</div>
			</div>
		);
	}
	if (kind === "metrics") {
		const closeRate = clamp(93.8 + (tick % 4) * 0.3 + (clicks % 3) * 0.2, 88, 99);
		const satisfyRate = clamp(95.6 + (tick % 3) * 0.2 + (clicks % 2) * 0.4, 90, 99.5);
		const onlineRate = clamp(98.2 + (tick % 3) * 0.2 - (clicks % 2) * 0.3, 92, 99.8);
		return (
			<div className="scenario-metrics">
				<div className="scenario-metrics-hero">
					<span>按期办结率</span>
					<strong>{closeRate.toFixed(1)}%</strong>
					<small>较昨日 +{(0.4 + (clicks % 3) * 0.2).toFixed(1)} 个百分点</small>
				</div>
				<div className="scenario-metrics-pair">
					<div>
						<span>群众满意率</span>
						<b>{satisfyRate.toFixed(1)}%</b>
					</div>
					<div>
						<span>设备在线率</span>
						<b>{onlineRate.toFixed(1)}%</b>
					</div>
				</div>
			</div>
		);
	}
	if (kind === "alert") {
		const alerts = Array.from({ length: 2 + (clicks % 3) }, (_, index) => ({
			point: ["浦锦北苑 3 号楼", "锦中家园 2 号门", "浦江镇 7 号通道", "七宝镇 12 号通道"][index % 4],
			level: index % 2 === 0 ? "高" : "中",
		}));
		return (
			<div className="scenario-alert">
				<div className="scenario-alert-head">
					<div className="scenario-alert-total">
						<span>待处置告警</span>
						<strong>
							{alerts.length + (tick % 2)}
							<small> 条</small>
						</strong>
					</div>
					<span className="scenario-pill is-danger">
						<i className="scenario-dot is-danger is-pulse" />
						实时监听
					</span>
				</div>
				<div className="scenario-alert-list">
					{alerts.slice(0, 3).map((item, index) => (
						<div key={item.point} className={cn("scenario-alert-row", index === 0 && "is-priority")}>
							<i className={index === 0 ? "scenario-dot is-danger is-pulse" : "scenario-dot is-warn"} />
							<span>{item.point}</span>
							<em className={item.level === "高" ? "is-danger" : "is-warn"}>{item.level}</em>
						</div>
					))}
				</div>
			</div>
		);
	}
	if (kind === "inspection") {
		const checked = ((clicks + Math.floor(tick / 2)) % 4) + 1;
		const items = ["消防设施", "电梯运行", "井盖状态", "路灯照明"];
		return (
			<div className="scenario-inspection">
				<div className="scenario-inspection-head">
					<div className="scenario-inspection-total">
						<span>本轮巡检</span>
						<strong>
							{checked}
							<small> / 4 项</small>
						</strong>
					</div>
					<span className="scenario-pill is-ok">{Math.round((checked / 4) * 100)}%</span>
				</div>
				<div className="scenario-bar">
					<i style={{ width: `${(checked / 4) * 100}%` }} />
				</div>
				<div className="scenario-inspection-grid">
					{items.map((item, index) => (
						<div key={item} className={cn("scenario-inspection-item", index < checked && "is-done")}>
							<i className={index < checked ? "scenario-dot is-ok" : "scenario-dot"} />
							<span>{item}</span>
							<em>{index < checked ? "已完成" : "待巡检"}</em>
						</div>
					))}
				</div>
			</div>
		);
	}
	if (kind === "environment") {
		const station = ENVIRONMENT_STATIONS[clicks % 3];
		const aqi = clamp(station.aqi + (tick % 5) * 2, 20, 150);
		const temp = station.temp + ((tick % 5) - 2) * 0.3 + (clicks % 3) * 0.1;
		const humidity = clamp(station.humidity + (tick % 5) - 2, 30, 90);
		const tone = aqi > 100 ? "danger" : aqi > 50 ? "warn" : "ok";
		const status = tone === "danger" ? "轻度污染" : tone === "warn" ? "空气质量良" : "空气质量优";
		const color =
			tone === "danger" ? "var(--showcase-danger)" : tone === "warn" ? "var(--showcase-warn)" : "var(--showcase-ok)";
		return (
			<div className="scenario-env">
				<div className="scenario-env-head">
					<span>监测站点</span>
					<strong>
						<i className={cn("scenario-dot", `is-${tone}`, "is-pulse")} />
						{station.name}
					</strong>
				</div>
				<div className="scenario-env-grid">
					<div className="scenario-env-aqi">
						<span>AQI</span>
						<b className={`is-${tone}`}>{aqi}</b>
						<small>{status}</small>
					</div>
					<div>
						<span>温度</span>
						<b>{temp.toFixed(1)}℃</b>
						<small>体感 {(temp + 1.2).toFixed(1)}℃</small>
					</div>
					<div>
						<span>湿度</span>
						<b>{humidity}%</b>
						<small>风速 2.1 m/s</small>
					</div>
				</div>
				<div className="scenario-env-scale">
					<div className="scenario-bar">
						<i style={{ width: `${clamp((aqi / 150) * 100, 4, 100)}%`, background: color }} />
					</div>
					<div className="scenario-scale-labels">
						<span>优</span>
						<span>良</span>
						<span>轻度</span>
						<span>中度</span>
					</div>
				</div>
			</div>
		);
	}
	if (kind === "duty") {
		const shift = DUTY_SHIFTS[clicks % 3];
		const stats = shift.stats.map((value, index) => (index === 0 ? value + (tick % 4) : value));
		return (
			<div className="scenario-duty">
				<div className="scenario-duty-head">
					<div className="scenario-duty-shift">
						<span>当前班次</span>
						<strong>{shift.name}</strong>
					</div>
					<span className="scenario-pill is-ok">
						<i className="scenario-dot is-ok is-pulse" />
						在岗值守
					</span>
				</div>
				<div className="scenario-duty-time">{shift.time}</div>
				<div className="scenario-duty-stats">
					{["在岗", "巡查", "备勤"].map((label, index) => (
						<div key={label}>
							<span>{label}</span>
							<b>{stats[index]}</b>
						</div>
					))}
				</div>
				<div className="scenario-duty-foot">
					<span>带班领导</span>
					<b>{shift.lead}</b>
				</div>
			</div>
		);
	}
	if (kind === "drainage") {
		const pump = clicks % 2 === 0;
		const level = clamp(62 + (pump ? -Math.min(12, tick % 5) * 2 : (tick % 5) * 2) + (clicks % 3), 30, 96);
		const flow = pump ? 1280 : 0;
		return (
			<div className="scenario-drainage">
				<div className="scenario-drainage-head">
					<div className="scenario-drainage-total">
						<span>河道水位 · 蒲锦河</span>
						<strong className={level > 85 ? "is-danger" : undefined}>
							{level.toFixed(1)}
							<small> cm</small>
						</strong>
					</div>
					<span className={cn("scenario-pill", pump ? "is-ok" : "is-warn")}>
						<i className={cn("scenario-dot", pump ? "is-ok is-pulse" : "is-warn")} />
						{pump ? "泵站运行" : "泵站待机"}
					</span>
				</div>
				<div className="scenario-gauge">
					<div className="scenario-gauge-track">
						<div className="scenario-bar is-thick">
							<i
								style={{
									width: `${level}%`,
									background: level > 85 ? "var(--showcase-danger)" : "var(--hue-sky)",
								}}
							/>
						</div>
						<span className="scenario-gauge-marker" />
					</div>
					<div className="scenario-scale-labels">
						<span>0 cm</span>
						<span>警戒 85 cm</span>
						<span>100 cm</span>
					</div>
				</div>
				<div className="scenario-line is-between">
					<span>排水流量</span>
					<b>
						{flow.toLocaleString("zh-CN")}
						<small> m³/h</small>
					</b>
				</div>
			</div>
		);
	}
	if (kind === "traffic") {
		const jam = clicks % 3 === 2;
		const roads = [
			{ name: "浦星公路", speed: clamp(42 - wave - (jam ? 18 : 0), 8, 70) },
			{ name: "沪闵高架", speed: clamp(56 - (tick % 4) * 3 - (jam ? 14 : 0), 10, 80) },
			{ name: "陈行公路", speed: clamp(38 + (tick % 3) * 2, 12, 60) },
		];
		const average = Math.round(roads.reduce((sum, road) => sum + road.speed, 0) / roads.length);
		return (
			<div className="scenario-traffic">
				<div className="scenario-traffic-head">
					<div className="scenario-traffic-total">
						<span>重点路段均速</span>
						<strong>{average}</strong>
						<small> km/h</small>
					</div>
					<span className={cn("scenario-pill", jam ? "is-danger" : "is-ok")}>
						<i className={cn("scenario-dot", jam ? "is-danger is-pulse" : "is-ok")} />
						{jam ? "拥堵" : "畅通"}
					</span>
				</div>
				<div className="scenario-traffic-list">
					{roads.map((road) => {
						const speed = Math.round(road.speed);
						const color =
							speed < 25 ? "var(--showcase-danger)" : speed < 40 ? "var(--showcase-warn)" : "var(--showcase-ok)";
						return (
							<div key={road.name} className="scenario-traffic-row">
								<span>{road.name}</span>
								<div className="scenario-bar">
									<i style={{ width: `${clamp(speed, 8, 100)}%`, background: color }} />
								</div>
								<b>
									{speed}
									<small> km/h</small>
								</b>
							</div>
						);
					})}
				</div>
			</div>
		);
	}
	if (kind === "energy") {
		const peak = clicks % 2 === 0;
		const load = (peak ? 1284 : 762) + (tick % 5) * 12;
		return (
			<div className="scenario-energy">
				<div className="scenario-energy-head">
					<div className="scenario-energy-total">
						<span>实时负荷</span>
						<strong>
							{load.toLocaleString("zh-CN")}
							<small> kW</small>
						</strong>
					</div>
					<span className={cn("scenario-pill", peak ? "is-warn" : "is-ok")}>{peak ? "峰时段" : "谷时段"}</span>
				</div>
				<div className="scenario-bars scenario-energy-bars">
					{ENERGY_BAR_KEYS.map((key, index) => (
						<i
							key={key}
							style={{ height: `${clamp(22 + ((index * 13 + tick * 7 + clicks * 11) % 62), 16, 92)}%` }}
							className={cn(peak && index > 4 && "is-warm")}
						/>
					))}
				</div>
				<div className="scenario-scale-labels">
					<span>06:00</span>
					<span>12:00</span>
					<span>18:00</span>
					<span>24:00</span>
				</div>
			</div>
		);
	}
	if (kind === "supplies") {
		const moved = clicks % 6;
		const rows = [
			{ name: "防汛沙袋", stock: clamp(320 - moved * 8, 240, 320), capacity: 320 },
			{ name: "抽水泵", stock: clamp(18 - Math.floor(moved / 2), 12, 18), capacity: 18 },
			{ name: "应急照明", stock: clamp(64 - moved * 2, 48, 64), capacity: 64 },
		];
		return (
			<div className="scenario-supplies">
				<div className="scenario-supplies-head">
					<span>跨仓调拨 · 3 类物资</span>
					<b>{moved === 0 ? "库存充足" : `已调拨 ${moved} 批`}</b>
				</div>
				<div className="scenario-supply-list">
					{rows.map((row) => (
						<div key={row.name} className="scenario-supply-row">
							<span>{row.name}</span>
							<div className="scenario-bar">
								<i style={{ width: `${(row.stock / row.capacity) * 100}%` }} />
							</div>
							<b>
								{row.stock}
								<small> / {row.capacity}</small>
							</b>
						</div>
					))}
				</div>
			</div>
		);
	}
	if (kind === "community") {
		const assigned = 18 + clicks * 2;
		const pending = Math.max(1, 12 + (tick % 3) - clicks);
		const done = 16 + (tick % 4) + clicks;
		const steps = [
			{ label: "待派单", value: pending, tone: "warn", index: "1" },
			{ label: "已派单", value: assigned, tone: "sky", index: "2" },
			{ label: "今日办结", value: done, tone: "ok", index: "3" },
		];
		return (
			<div className="scenario-community">
				<div className="scenario-community-flow">
					{steps.map((step, index) => (
						<Fragment key={step.label}>
							<div className={cn("scenario-flow-node", `is-${step.tone}`)}>
								<i>{step.index}</i>
								<span>{step.label}</span>
								<strong>{step.value}</strong>
							</div>
							{index < steps.length - 1 ? <div className="scenario-flow-link" /> : null}
						</Fragment>
					))}
				</div>
				<div className="scenario-community-foot">
					<span>
						<i className="scenario-dot is-ok" />
						平均响应 1.6h
					</span>
					<b>浦锦街道</b>
				</div>
			</div>
		);
	}
	const links = 12 + clicks + (tick % 4);
	const departments = [
		{ name: "城运中心", base: 12 },
		{ name: "城管执法", base: 16 },
		{ name: "公安指挥", base: 14 },
		{ name: "消防救援", base: 19 },
	];
	return (
		<div className="scenario-command">
			<div className="scenario-command-head">
				<div className="scenario-command-total">
					<span>多部门联动</span>
					<strong>
						{links}
						<small> 次</small>
					</strong>
				</div>
				<span className="scenario-pill is-ok">
					<i className="scenario-dot is-ok is-pulse" />
					链路正常
				</span>
			</div>
			<div className="scenario-command-list">
				{departments.map((department, index) => {
					const latency = department.base + ((tick + index) % 4);
					const signal = 4 - ((clicks + index) % 2);
					return (
						<div key={department.name} className="scenario-command-row">
							<i className="scenario-dot is-ok" />
							<span>{department.name}</span>
							<div className="scenario-signal" aria-hidden="true">
								{SIGNAL_BAR_KEYS.map((key, bar) => (
									<i key={key} className={bar < signal ? "is-on" : undefined} />
								))}
							</div>
							<b>{latency} ms</b>
						</div>
					);
				})}
			</div>
		</div>
	);
}

export function BorderExampleGroups({ tick }: { tick: number }): ShowcaseGroup[] {
	return [
		{
			key: "borderbox",
			component: "BorderBox",
			note: "BorderBox1–13 · 边框组件与专属内容组合，按编号依次排列",
			cards: BORDER_SCENARIOS.map((scenario) => (
				<BorderScenario key={scenario.component} scenario={scenario} tick={tick} />
			)),
		},
	];
}

function BorderScenario({ scenario, tick }: { scenario: BorderScenarioDef; tick: number }) {
	const palette = useThemePalette();
	const [clicks, setClicks] = useState(0);
	const initialBorderIndex = Math.max(
		0,
		ALL_BORDERS.findIndex((item) => item.name === scenario.component),
	);
	const [borderIndex, setBorderIndex] = useState(initialBorderIndex);
	const [theme, setTheme] = useState<ThemePreset>("default");
	const [background, setBackground] = useState<"transparent" | "deep" | "ink">("transparent");
	const activeBorder = ALL_BORDERS[borderIndex];
	const Box = activeBorder.Component;
	const color = resolveThemeColors(theme, palette);
	const backgroundColor =
		background === "deep" ? withAlpha(palette.blue, 0.18) : background === "ink" ? palette.ink : "transparent";
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					模拟时钟 T+{tick} · {activeBorder.name} · 已操作 {clicks} 次
				</>
			}
			actions={<ShowcaseButton onClick={() => setClicks((value) => value + 1)}>{scenario.action}</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="边框参数"
					description="切换边框样式、配色与背景填充，实时预览"
					onReset={() => {
						setBorderIndex(initialBorderIndex);
						setTheme("default");
						setBackground("transparent");
					}}
				>
					<ConfigSelect
						label="边框样式"
						value={String(borderIndex)}
						options={ALL_BORDERS.map((item, index) => ({ label: item.name, value: String(index) }))}
						onChange={(value) => setBorderIndex(Number(value))}
					/>
					<ConfigThemePicker value={theme} onChange={setTheme} />
					<ConfigSelect
						label="背景填充"
						value={background}
						options={[
							{ label: "透明", value: "transparent" },
							{ label: "深蓝", value: "deep" },
							{ label: "墨色", value: "ink" },
						]}
						onChange={(value) => setBackground(value as "transparent" | "deep" | "ink")}
					/>
				</ShowcaseConfigPanel>
			}
		>
			<Box
				color={color}
				backgroundColor={backgroundColor}
				title={activeBorder.name === "BorderBox11" ? scenario.title : undefined}
				titleWidth={Math.max(150, scenario.title.length * 20 + 40)}
			>
				<div className={cn("scenario-content", `is-${activeBorder.name.toLowerCase()}`)}>
					{activeBorder.name === "BorderBox11" ? (
						<div className="scenario-panel-subtitle">
							{scenario.subtitle} · {activeBorder.name}
						</div>
					) : (
						<header className="scenario-panel-head">
							<span className="scenario-panel-icon">
								<scenario.Icon aria-hidden="true" />
							</span>
							<div className="scenario-panel-title">
								<strong>{scenario.title}</strong>
								<small>
									{scenario.subtitle} · {activeBorder.name}
								</small>
							</div>
						</header>
					)}
					<div className="scenario-body">{scenarioContent(scenario.kind, tick, clicks)}</div>
				</div>
			</Box>
		</ShowcaseCard>
	);
}
