import type { CSSProperties, ReactNode } from "react";
import { useState } from "react";

import type { ThemePalette } from "#/lib/theme-palette";
import { cn } from "#/lib/utils";
import { ShowcaseButton, ShowcaseCard, type ShowcaseGroup, ShowcaseScene } from "./card";
import { ConfigColorPicker, ShowcaseConfigPanel } from "./config";
import "./text-examples.css";

type TextScenarioKey = "complaint" | "case" | "hazard" | "investment" | "economy" | "livelihood" | "grid" | "emergency";

const TEXT_SCENARIOS: Array<{
	key: TextScenarioKey;
	title: string;
	eyebrow: string;
	colorKey: keyof ThemePalette;
}> = [
	{ key: "complaint", title: "诉件概览", eyebrow: "PUBLIC COMPLAINTS", colorKey: "sky" },
	{ key: "case", title: "案件概览", eyebrow: "CASE OVERVIEW", colorKey: "violet" },
	{ key: "hazard", title: "隐患概览", eyebrow: "HAZARD OVERVIEW", colorKey: "orange" },
	{ key: "investment", title: "招商概览", eyebrow: "INVESTMENT OVERVIEW", colorKey: "teal" },
	{ key: "economy", title: "经济概览", eyebrow: "ECONOMY OVERVIEW", colorKey: "emerald" },
	{ key: "livelihood", title: "民生概览", eyebrow: "LIVELIHOOD OVERVIEW", colorKey: "sky" },
	{ key: "grid", title: "网格概览", eyebrow: "GRID OVERVIEW", colorKey: "blue" },
	{ key: "emergency", title: "应急概览", eyebrow: "EMERGENCY OVERVIEW", colorKey: "amber" },
];

const ECONOMY_MONTHS = ["6 月", "7 月", "8 月", "9 月", "10 月", "11 月"];

type MetricItem = {
	label: string;
	value: ReactNode;
	note?: string;
	tone?: "danger" | "up";
};

type BarRow = {
	label: string;
	width: number;
	value: string;
	color?: string;
};

function MetricGrid({ columns, items, className }: { columns: 2 | 3 | 4; items: MetricItem[]; className?: string }) {
	return (
		<div className={cn(`ov-grid-${columns}`, className)}>
			{items.map((item) => (
				<div key={item.label}>
					<span>{item.label}</span>
					<b className={item.tone === "danger" ? "is-danger" : undefined}>{item.value}</b>
					{item.note ? <small className={item.tone === "up" ? "ov-up" : undefined}>{item.note}</small> : null}
				</div>
			))}
		</div>
	);
}

function BarList({ rows }: { rows: BarRow[] }) {
	return (
		<div className="ov-list">
			{rows.map((row) => (
				<div key={row.label} className="ov-list-row">
					<span>{row.label}</span>
					<div className="ov-bar">
						<i style={{ width: `${row.width}%`, background: row.color }} />
					</div>
					<b>{row.value}</b>
				</div>
			))}
		</div>
	);
}

export function TextExampleGroups({ tick, palette }: { tick: number; palette: ThemePalette }): ShowcaseGroup[] {
	return [
		{
			key: "metric-overview",
			component: "指标概览",
			note: "同一指标概览组件 · 诉件 / 案件 / 隐患 / 招商 / 经济 / 民生 / 网格 / 应急 8 个场景",
			cards: TEXT_SCENARIOS.map((scenario) => (
				<TextExampleCard key={scenario.key} scenario={scenario} tick={tick} palette={palette} />
			)),
		},
	];
}

function TextExampleCard({
	scenario,
	tick,
	palette,
}: {
	scenario: (typeof TEXT_SCENARIOS)[number];
	tick: number;
	palette: ThemePalette;
}) {
	const [clicks, setClicks] = useState(0);
	const [accent, setAccent] = useState(palette[scenario.colorKey]);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					{scenario.title} · 已切换 {clicks} 次 · T+{tick}
				</>
			}
			actions={<ShowcaseButton onClick={() => setClicks((value) => value + 1)}>切换数值</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="指标概览参数"
					description="调整指标强调色，实时预览概览效果"
					onReset={() => setAccent(palette[scenario.colorKey])}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene
				title={scenario.title}
				eyebrow={scenario.eyebrow}
				className="text-scene"
				style={{ "--ov-accent": accent } as CSSProperties}
			>
				<OverviewContent scenario={scenario.key} tick={tick} clicks={clicks} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function OverviewContent({ scenario, tick, clicks }: { scenario: TextScenarioKey; tick: number; clicks: number }) {
	const shift = (tick % 5) * 6 + clicks * 12;

	if (scenario === "complaint") {
		const total = 1268 + shift;
		const pending = 36 + (clicks % 5) * 4;
		const handling = 142 + (tick % 4) * 3;
		const resolved = total - pending - handling;
		const rate = 94.6 + (clicks % 4) * 0.2;
		return (
			<div className="text-overview">
				<div className="ov-hero">
					<div>
						<span className="ov-kicker">今日受理诉求</span>
						<div className="ov-number ov-number-lg">
							<strong>{total.toLocaleString("zh-CN")}</strong>
							<span>件</span>
						</div>
					</div>
					<div className="ov-hero-side">
						<span className="ov-kicker">按期办结率</span>
						<strong className="ov-number-md ov-accent">{rate.toFixed(1)}%</strong>
						<small className="ov-trend">较昨日 +1.2%</small>
					</div>
				</div>
				<MetricGrid
					columns={3}
					items={[
						{ label: "待派单", value: pending },
						{ label: "处置中", value: handling },
						{ label: "今日办结", value: resolved.toLocaleString("zh-CN") },
					]}
				/>
				<BarList
					rows={[
						{ label: "环境卫生", width: 68, value: "328" },
						{ label: "物业管理", width: 54, value: "256" },
						{ label: "市容秩序", width: 43, value: "208" },
					]}
				/>
				<div className="ov-foot">热点诉求：环境卫生 · 物业管理 · 市容秩序 · 居民服务</div>
			</div>
		);
	}

	if (scenario === "case") {
		const filed = 486 + Math.round(shift / 2);
		const closed = 412 + Math.round(shift / 3);
		const open = filed - closed;
		const closeRate = (closed / filed) * 100;
		const types = [
			["市容秩序", 42],
			["环境卫生", 28],
			["规划建设", 18],
			["其他案件", 12],
		] as const;
		return (
			<div className="text-overview">
				<div className="ov-headline">
					<div>
						<span className="ov-kicker">本月立案</span>
						<div className="ov-number">
							<strong>{filed}</strong>
							<span>件</span>
						</div>
					</div>
					<span className="ov-chip">结案率 {closeRate.toFixed(1)}%</span>
				</div>
				<MetricGrid
					columns={4}
					items={[
						{ label: "已结案", value: closed },
						{ label: "在办", value: open },
						{ label: "重大案件", value: 12 },
						{
							label: "平均办理",
							value: (
								<>
									3.2<small>天</small>
								</>
							),
						},
					]}
				/>
				<BarList rows={types.map(([label, width]) => ({ label, width, value: `${width}%` }))} />
				<div className="ov-foot">案件类型：市容秩序 42% · 环境卫生 28% · 规划建设 18%</div>
			</div>
		);
	}

	if (scenario === "hazard") {
		const total = 258 + Math.round(shift / 4);
		const fixed = 241 + Math.round(shift / 5);
		const fixedRate = (fixed / total) * 100;
		return (
			<div className="text-overview">
				<div className="ov-headline">
					<div>
						<span className="ov-kicker">累计排查隐患</span>
						<div className="ov-number">
							<strong>{total}</strong>
							<span>项</span>
						</div>
					</div>
					<span className="ov-chip is-warn">重大隐患 8 项</span>
				</div>
				<MetricGrid
					columns={3}
					items={[
						{ label: "已整改", value: fixed },
						{ label: "整改率", value: `${fixedRate.toFixed(1)}%` },
						{ label: "逾期未改", value: 3, tone: "danger" },
					]}
				/>
				<BarList
					rows={[
						{ label: "重大隐患", width: 22, value: "8", color: "var(--hue-rose)" },
						{ label: "较大隐患", width: 46, value: "36", color: "var(--hue-orange)" },
						{ label: "一般隐患", width: 82, value: "214", color: "var(--hue-amber)" },
					]}
				/>
				<div className="ov-foot">重点领域：消防通道 86 · 电梯困人 62 · 燃气隐患 34</div>
			</div>
		);
	}

	if (scenario === "investment") {
		const projects = 36 + (clicks % 4);
		const investment = 128.6 + (clicks % 5) * 1.4;
		return (
			<div className="text-overview">
				<div className="ov-hero">
					<div>
						<span className="ov-kicker">签约项目</span>
						<div className="ov-number">
							<strong>{projects}</strong>
							<span>个</span>
						</div>
					</div>
					<div className="ov-hero-side">
						<span className="ov-kicker">投资总额</span>
						<strong className="ov-number-md ov-accent">
							{investment.toFixed(1)}
							<small>亿元</small>
						</strong>
						<small className="ov-trend">同比增长 +8.6%</small>
					</div>
				</div>
				<MetricGrid
					columns={2}
					items={[
						{
							label: "到位资金",
							value: (
								<>
									62.4<small>亿元</small>
								</>
							),
							note: "到位率 48.5%",
						},
						{
							label: "重点产业占比",
							value: (
								<>
									68<small>%</small>
								</>
							),
							note: "数字经济 / 生物医药",
						},
						{
							label: "已开工项目",
							value: (
								<>
									21<small>个</small>
								</>
							),
							note: "开工率 58.3%",
						},
						{
							label: "意向项目",
							value: (
								<>
									14<small>个</small>
								</>
							),
							note: "重点跟进 6 个",
						},
					]}
				/>
				<div className="ov-foot">重点项目：浦锦数字产业园 · 锦南智造基地 · 陈行商务中心</div>
			</div>
		);
	}

	if (scenario === "economy") {
		const values = [
			{ label: "规上工业产值", value: 286.4 + (clicks % 4) * 1.2, delta: "+5.8%" },
			{ label: "社零总额", value: 96.2 + (clicks % 3) * 0.6, delta: "+4.2%" },
			{ label: "固定资产投资", value: 72.8 + (clicks % 5) * 0.8, delta: "+7.1%" },
			{ label: "一般公共预算", value: 18.6 + (clicks % 3) * 0.3, delta: "+3.9%" },
		];
		return (
			<div className="text-overview text-overview-economy">
				<div className="ov-section-head">
					<span className="ov-kicker">主要经济指标 · 2026 年 1—11 月</span>
					<span className="ov-chip">总体平稳</span>
				</div>
				<MetricGrid
					columns={4}
					className="ov-grid-economy"
					items={values.map((item) => ({
						label: item.label,
						value: (
							<>
								{item.value.toFixed(1)}
								<small>亿元</small>
							</>
						),
						note: item.delta,
						tone: "up" as const,
					}))}
				/>
				<div className="ov-bars-block">
					<div className="ov-section-head">
						<span>近 6 月规上工业产值</span>
						<small>单位：亿元</small>
					</div>
					<div className="ov-bars">
						{[72, 78, 76, 84, 88, 94].map((value, index) => (
							<i key={ECONOMY_MONTHS[index]} style={{ height: `${value}%` }} />
						))}
					</div>
					<div className="ov-bars-labels">
						{ECONOMY_MONTHS.map((month) => (
							<span key={month}>{month}</span>
						))}
					</div>
				</div>
				<div className="ov-foot">重点项目投资 42.6 亿元 · 新增市场主体 1,286 户</div>
			</div>
		);
	}

	if (scenario === "livelihood") {
		const done = 21 + (clicks % 3);
		const total = 28;
		const rate = Math.min(100, Math.round((done / total) * 100));
		return (
			<div className="text-overview">
				<div className="ov-hero">
					<div>
						<span className="ov-kicker">民生实事项目</span>
						<div className="ov-number">
							<strong>{total}</strong>
							<span>项</span>
						</div>
					</div>
					<div className="ov-hero-side">
						<span className="ov-kicker">总体完成度</span>
						<strong className="ov-number-md ov-accent">{rate}%</strong>
						<small className="ov-trend">已完成 {done} 项</small>
					</div>
				</div>
				<div className="ov-progress">
					<div className="ov-bar">
						<i style={{ width: `${rate}%` }} />
					</div>
					<span>
						{done} / {total} 项
					</span>
				</div>
				<BarList
					rows={[
						{ label: "加装电梯", width: 75, value: "18 / 24" },
						{ label: "老年助餐点", width: 80, value: "12 / 15" },
						{ label: "口袋公园", width: 75, value: "6 / 8" },
					]}
				/>
				<div className="ov-foot">受益居民 12.6 万人 · 群众满意度 96.8%</div>
			</div>
		);
	}

	if (scenario === "grid") {
		return (
			<div className="text-overview text-overview-grid">
				<div className="ov-hero">
					<div>
						<span className="ov-kicker">责任网格总数</span>
						<div className="ov-number">
							<strong>6,654</strong>
							<span>个</span>
						</div>
					</div>
					<div className="ov-hero-side">
						<span className="ov-kicker">网格达标率</span>
						<strong className="ov-number-md ov-accent">97.2%</strong>
						<small className="ov-trend">达标网格 6,468 个</small>
					</div>
				</div>
				<MetricGrid
					columns={3}
					items={[
						{
							label: "在线网格员",
							value: (
								<>
									142<small>人</small>
								</>
							),
						},
						{
							label: "今日巡查",
							value: (
								<>
									486<small>次</small>
								</>
							),
						},
						{
							label: "事件上报",
							value: (
								<>
									{326 + (clicks % 5) * 4}
									<small>件</small>
								</>
							),
						},
					]}
				/>
				<MetricGrid
					columns={2}
					items={[
						{
							label: "消防网格",
							value: (
								<>
									7<small>个</small>
								</>
							),
							note: "重点点位 18 处",
						},
						{
							label: "居民小区",
							value: (
								<>
									1,495<small>个</small>
								</>
							),
							note: "楼栋 71,655 栋",
						},
					]}
				/>
				<div className="ov-foot">重点区域巡查覆盖率 96.4% · 平均处置时长 1.6h</div>
			</div>
		);
	}

	const incidents = 42 + (clicks % 4);
	const resolved = incidents - 3;
	return (
		<div className="text-overview text-overview-emergency">
			<div className="ov-headline">
				<div>
					<span className="ov-kicker">应急事件</span>
					<div className="ov-number">
						<strong>{incidents}</strong>
						<span>起</span>
					</div>
				</div>
				<div className="ov-hero-side">
					<span className="ov-kicker">同比下降</span>
					<strong className="ov-number-md ov-accent">18.6%</strong>
					<small className="ov-trend">处置完成 {resolved} 起</small>
				</div>
			</div>
			<MetricGrid
				columns={4}
				items={[
					{
						label: "平均响应",
						value: (
							<>
								8<small>分钟</small>
							</>
						),
					},
					{
						label: "重点点位",
						value: (
							<>
								18<small>处</small>
							</>
						),
					},
					{
						label: "在线设备",
						value: (
							<>
								3,280<small>路</small>
							</>
						),
					},
					{
						label: "值班力量",
						value: (
							<>
								142<small>人</small>
							</>
						),
					},
				]}
			/>
			<div className="ov-tags">
				<span>防汛防台 12</span>
				<span>消防安全 10</span>
				<span>燃气安全 8</span>
				<span>电梯困人 6</span>
				<span>其他 6</span>
			</div>
			<div className="ov-foot">重点监测：积水点位 12 处 · 消防通道 86 处 · 老旧小区 28 个</div>
		</div>
	);
}
