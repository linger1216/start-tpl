/** 图表示例的确定性 mock 数据；刷新、切换区间后同一口径得到同一组数字。 */

export type RangeKey = "7d" | "30d" | "60d";

export type Tone = "blue" | "teal" | "amber" | "violet" | "muted";

export const RANGE_OPTIONS: Array<{ key: RangeKey; label: string; days: number }> = [
	{ key: "7d", label: "近 7 天", days: 7 },
	{ key: "30d", label: "近 30 天", days: 30 },
	{ key: "60d", label: "近 60 天", days: 60 },
];

const RANGE_DAYS: Record<RangeKey, number> = { "7d": 7, "30d": 30, "60d": 60 };
const RANGE_SEED: Record<RangeKey, number> = { "7d": 3, "30d": 11, "60d": 29 };
const END_DAY = Date.UTC(2026, 5, 30);

export const WEEKDAYS = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
export const HOURS = Array.from({ length: 12 }, (_, i) => `${String(8 + i).padStart(2, "0")}:00`);

export const STREETS = [
	{ code: "pujin", name: "浦锦街道", short: "浦锦", weight: 1.06 },
	{ code: "qibao", name: "七宝镇", short: "七宝", weight: 0.95 },
	{ code: "xinzhuang", name: "莘庄镇", short: "莘庄", weight: 0.88 },
	{ code: "meilong", name: "梅陇镇", short: "梅陇", weight: 0.84 },
	{ code: "pujiang", name: "浦江镇", short: "浦江", weight: 0.79 },
	{ code: "hongqiao", name: "虹桥镇", short: "虹桥", weight: 0.66 },
] as const;

export type StreetCode = (typeof STREETS)[number]["code"];

export const CATEGORIES: Array<{ key: string; name: string; tone: Tone }> = [
	{ key: "env", name: "环境卫生", tone: "blue" },
	{ key: "order", name: "市容秩序", tone: "teal" },
	{ key: "facility", name: "设施养护", tone: "amber" },
	{ key: "safety", name: "安全隐患", tone: "violet" },
	{ key: "appeal", name: "居民诉求", tone: "muted" },
];

export function toneColor(tone: Tone) {
	if (tone === "blue") return "var(--hue-blue)";
	if (tone === "teal") return "var(--hue-teal)";
	if (tone === "amber") return "var(--hue-amber)";
	if (tone === "violet") return "var(--hue-violet)";
	return "var(--ink-soft)";
}

/** 与 lieflat-charts mono-tokens 同源的确定性伪随机。 */
export function rnd(i: number, k: number) {
	return Math.abs(((i * 73856093) ^ (k * 19349663)) % 1000) / 1000;
}

export type DailyPoint = {
	index: number;
	label: string;
	weekday: number;
	weekend: boolean;
	reported: number;
	resolved: number;
};

export type RankingRow = {
	code: StreetCode;
	name: string;
	short: string;
	total: number;
	resolved: number;
	rate: number;
};

export type CompositionRow = {
	key: string;
	name: string;
	tone: Tone;
	pct: number;
	count: number;
};

export type ScatterPoint = {
	code: StreetCode;
	name: string;
	rate: number;
	satisfaction: number;
	total: number;
};

export type WaterfallStage = {
	key: string;
	label: string;
	value: number;
	from: number;
	to: number;
	kind: "total" | "minus" | "final";
	note: string;
};

export type ChartsData = {
	rangeDays: number;
	rangeLabel: string;
	activeStreetName: string | null;
	daily: DailyPoint[];
	ranking: RankingRow[];
	composition: CompositionRow[];
	heat: number[][];
	heatMax: number;
	heatTotal: number;
	scatter: ScatterPoint[];
	waterfall: {
		stages: WaterfallStage[];
		unit: number;
		total: number;
		finalRate: number;
	};
	summary: {
		total: number;
		resolvedRate: number;
		avgHours: number;
		closureRate: number;
	};
};

function streetIndex(code: StreetCode) {
	return STREETS.findIndex((street) => street.code === code);
}

function dayMeta(days: number, index: number) {
	const date = new Date(END_DAY - (days - 1 - index) * 86_400_000);
	const weekday = (date.getUTCDay() + 6) % 7;
	return {
		label: `${String(date.getUTCMonth() + 1).padStart(2, "0")}-${String(date.getUTCDate()).padStart(2, "0")}`,
		weekday,
		weekend: weekday >= 5,
	};
}

function dailyForStreet(code: StreetCode, range: RangeKey): DailyPoint[] {
	const days = RANGE_DAYS[range];
	const seed = RANGE_SEED[range];
	const sIdx = streetIndex(code);
	const weight = STREETS[sIdx]?.weight ?? 1;
	return Array.from({ length: days }, (_, d) => {
		const meta = dayMeta(days, d);
		const seasonal = 1 + 0.16 * Math.sin((d + seed) / 4.6) + 0.09 * Math.sin((d + seed) / 2.1);
		const base = 24 * weight * seasonal * (meta.weekend ? 0.78 : 1.04);
		const reported = Math.max(6, Math.round(base + rnd(d + 1, seed + sIdx * 3) * 9 - 4));
		const resolved = Math.min(reported, Math.round(reported * (0.82 + rnd(d + 3, seed + sIdx + 2) * 0.14)));
		return { index: d, ...meta, reported, resolved };
	});
}

function aggregateDaily(range: RangeKey, activeStreet: StreetCode | null): DailyPoint[] {
	if (activeStreet) return dailyForStreet(activeStreet, range);
	const perStreet = STREETS.map((street) => dailyForStreet(street.code as StreetCode, range));
	return perStreet[0].map((point, d) => ({
		...point,
		reported: perStreet.reduce((sum, daily) => sum + daily[d].reported, 0),
		resolved: perStreet.reduce((sum, daily) => sum + daily[d].resolved, 0),
	}));
}

function rankingRows(range: RangeKey): RankingRow[] {
	return STREETS.map((street) => {
		const daily = dailyForStreet(street.code as StreetCode, range);
		const total = daily.reduce((sum, point) => sum + point.reported, 0);
		const resolved = daily.reduce((sum, point) => sum + point.resolved, 0);
		return {
			code: street.code as StreetCode,
			name: street.name,
			short: street.short,
			total,
			resolved,
			rate: resolved / total,
		};
	}).sort((a, b) => b.total - a.total);
}

function distributePercent(weights: number[]): number[] {
	const total = weights.reduce((sum, value) => sum + value, 0);
	const raw = weights.map((value) => (value / total) * 100);
	const floors = raw.map(Math.floor);
	let remainder = 100 - floors.reduce((sum, value) => sum + value, 0);
	const order = raw
		.map((value, index) => ({ index, fraction: value - Math.floor(value) }))
		.sort((a, b) => b.fraction - a.fraction);
	for (const item of order) {
		if (remainder <= 0) break;
		floors[item.index] += 1;
		remainder -= 1;
	}
	return floors;
}

function compositionRows(range: RangeKey, activeStreet: StreetCode | null, total: number): CompositionRow[] {
	const seed = RANGE_SEED[range];
	const streetShift = activeStreet ? (streetIndex(activeStreet) - 2) * 1.6 : 0;
	const baseWeights = [24, 21, 18, 22, 15];
	const weights = baseWeights.map((weight, i) =>
		Math.max(4, weight + streetShift * (i % 2 === 0 ? 1 : -0.6) + (rnd(seed + i + 1, 17) - 0.5) * 8),
	);
	const percents = distributePercent(weights);
	return CATEGORIES.map((category, index) => ({
		...category,
		pct: percents[index],
		count: Math.round((total * percents[index]) / 100),
	}));
}

function heatMatrix(range: RangeKey, activeStreet: StreetCode | null) {
	const days = RANGE_DAYS[range];
	const seed = RANGE_SEED[range];
	const scale = (days / 8) * (activeStreet ? (STREETS[streetIndex(activeStreet)]?.weight ?? 1) : 1);
	let max = 0;
	let total = 0;
	const matrix: number[][] = [];
	for (let weekday = 0; weekday < 7; weekday++) {
		const row: number[] = [];
		const dayFactor = weekday < 5 ? 1 : 0.34;
		for (let hour = 0; hour < 12; hour++) {
			const hourFactor = Math.exp(-((hour - 3.6) ** 2) / 5) + 0.55 * Math.exp(-((hour - 8.2) ** 2) / 4) + 0.12;
			const raw = dayFactor * hourFactor * scale * (0.6 + rnd(weekday * 12 + hour + seed, seed + 5) * 0.9) * 4.2;
			const value = Math.max(0, Math.round(raw) - 1);
			row.push(value);
			max = Math.max(max, value);
			total += value;
		}
		matrix.push(row);
	}
	return { matrix, max: Math.max(max, 1), total };
}

function scatterPoints(ranking: RankingRow[]): ScatterPoint[] {
	return STREETS.map((street, index) => {
		const row = ranking.find((item) => item.code === street.code) as RankingRow;
		const rate = Math.min(99, Math.max(82, row.rate * 100));
		const satisfaction = Math.min(99, Math.max(80, 78 + (rate - 80) * 0.65 + rnd(index + 2, 31) * 5));
		return {
			code: row.code,
			name: row.name,
			rate: Number(rate.toFixed(1)),
			satisfaction: Number(satisfaction.toFixed(1)),
			total: row.total,
		};
	});
}

function niceUnit(value: number) {
	const power = 10 ** Math.floor(Math.log10(Math.max(value, 1)));
	const fraction = value / power;
	const nice = fraction <= 1 ? 1 : fraction <= 2 ? 2 : fraction <= 5 ? 5 : 10;
	return Math.max(1, Math.round(nice * power));
}

function waterfallData(total: number, range: RangeKey, activeStreet: StreetCode | null) {
	const seed = RANGE_SEED[range] + (activeStreet ? streetIndex(activeStreet) + 1 : 0);
	const rates = [0.04, 0.06, 0.1, 0.05];
	const labels = ["受理退回", "重复派单", "超时未结", "复核退回"];
	const notes = [
		"地址或责任主体不清，退回补充材料",
		"同一问题重复上报，合并到主工单",
		"超过处置时限仍未闭环",
		"复核不通过，退回责任单位整改",
	];
	const reductions = rates.map((rate, index) =>
		Math.max(1, Math.round(total * (rate + (rnd(seed + index + 1, 23) - 0.5) * 0.012))),
	);
	let current = total;
	const stages: WaterfallStage[] = [
		{
			key: "reported",
			label: "上报总量",
			value: total,
			from: 0,
			to: total,
			kind: "total",
			note: "统计周期内全部来源的网格事件",
		},
	];
	reductions.forEach((reduction, index) => {
		const from = current;
		const to = current - reduction;
		current = to;
		stages.push({
			key: labels[index],
			label: labels[index],
			value: -reduction,
			from,
			to,
			kind: "minus",
			note: notes[index],
		});
	});
	stages.push({
		key: "closed",
		label: "归档办结",
		value: current,
		from: 0,
		to: current,
		kind: "final",
		note: "完成整改、复核通过并归档的事件",
	});
	return {
		stages,
		unit: niceUnit(total / 32),
		total,
		finalRate: total > 0 ? (current / total) * 100 : 0,
	};
}

export function buildChartsData(range: RangeKey, activeStreetCode: string | null): ChartsData {
	const activeStreet = STREETS.some((street) => street.code === activeStreetCode)
		? (activeStreetCode as StreetCode)
		: null;
	const rangeMeta = RANGE_OPTIONS.find((item) => item.key === range) ?? RANGE_OPTIONS[1];
	const daily = aggregateDaily(range, activeStreet);
	const total = daily.reduce((sum, point) => sum + point.reported, 0);
	const resolved = daily.reduce((sum, point) => sum + point.resolved, 0);
	const ranking = rankingRows(range);
	const composition = compositionRows(range, activeStreet, total);
	const heat = heatMatrix(range, activeStreet);
	const scatter = scatterPoints(ranking);
	const waterfall = waterfallData(total, range, activeStreet);
	const seed = RANGE_SEED[range] + (activeStreet ? streetIndex(activeStreet) + 1 : 0);
	return {
		rangeDays: RANGE_DAYS[range],
		rangeLabel: rangeMeta.label,
		activeStreetName: activeStreet ? (STREETS[streetIndex(activeStreet)]?.name ?? null) : null,
		daily,
		ranking,
		composition,
		heat: heat.matrix,
		heatMax: heat.max,
		heatTotal: heat.total,
		scatter,
		waterfall,
		summary: {
			total,
			resolvedRate: total > 0 ? Number(((resolved / total) * 100).toFixed(1)) : 0,
			avgHours: Number((6.4 + (activeStreet ? rnd(seed, 41) * 1.2 : 0) - (range === "60d" ? 0.4 : 0)).toFixed(1)),
			closureRate: Number(waterfall.finalRate.toFixed(1)),
		},
	};
}
