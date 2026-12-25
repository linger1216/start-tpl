/** 城市运行大屏的确定性模拟数据；刷新后同一口径得到同一组数字。 */

export const SCREEN_SUMMARY = {
	totalEvents: 12846,
	todayEvents: 1268,
	resolvedRate: 94.6,
	avgResponse: 8.4,
	closureRate: 91.2,
	activeGrids: 6654,
	dutyGrids: 361,
	fireGrids: 7,
	communities: 1495,
	buildings: 71655,
	pois: 12922,
	onlineRate: 98.7,
};

export const EVENT_CATEGORIES = [
	{ name: "环境卫生", value: 3260 },
	{ name: "市容秩序", value: 2846 },
	{ name: "设施养护", value: 2418 },
	{ name: "安全隐患", value: 2325 },
	{ name: "居民诉求", value: 1997 },
];

export const STREET_RANKING = [
	{ name: "浦锦街道", value: 1268 },
	{ name: "七宝镇", value: 1094 },
	{ name: "莘庄镇", value: 986 },
	{ name: "梅陇镇", value: 921 },
	{ name: "浦江镇", value: 864 },
	{ name: "虹桥镇", value: 742 },
];

export const DEPARTMENT_RANKING = [
	{ name: "城运中心", value: 268 },
	{ name: "城管中队", value: 236 },
	{ name: "环卫所", value: 198 },
	{ name: "房管办", value: 164 },
	{ name: "派出所", value: 132 },
	{ name: "水务站", value: 96 },
];

export const HOURLY_TREND = [
	{ label: "08:00", reported: 86, resolved: 72 },
	{ label: "09:00", reported: 124, resolved: 108 },
	{ label: "10:00", reported: 168, resolved: 142 },
	{ label: "11:00", reported: 142, resolved: 128 },
	{ label: "12:00", reported: 96, resolved: 88 },
	{ label: "13:00", reported: 118, resolved: 102 },
	{ label: "14:00", reported: 176, resolved: 154 },
	{ label: "15:00", reported: 192, resolved: 166 },
	{ label: "16:00", reported: 158, resolved: 148 },
	{ label: "17:00", reported: 136, resolved: 121 },
	{ label: "18:00", reported: 112, resolved: 104 },
	{ label: "19:00", reported: 84, resolved: 78 },
];

export const RECENT_EVENTS = [
	["09:42", "浦锦街道", "垃圾满溢", "处置中"],
	["09:36", "七宝镇", "占道经营", "已派单"],
	["09:31", "莘庄镇", "井盖破损", "处置中"],
	["09:24", "梅陇镇", "消防通道占用", "已办结"],
	["09:18", "浦江镇", "路灯故障", "已派单"],
	["09:12", "虹桥镇", "噪音扰民", "处置中"],
	["09:05", "浦锦街道", "绿化倒伏", "已办结"],
	["08:58", "莘庄镇", "护栏破损", "处置中"],
];

export const GRID_PASS_RATE = [
	{ name: "锦北网格", value: 96.8 },
	{ name: "锦中网格", value: 95.4 },
	{ name: "锦南网格", value: 97.2 },
	{ name: "浦江网格", value: 93.6 },
	{ name: "七宝网格", value: 94.1 },
	{ name: "莘庄网格", value: 92.8 },
];

export const AREA_EVENTS = [
	{ name: "锦北片区", value: 328 },
	{ name: "锦中片区", value: 296 },
	{ name: "锦南片区", value: 274 },
	{ name: "浦江北片", value: 241 },
	{ name: "浦江南片", value: 186 },
];

export const ALERT_TYPES = [
	{ name: "消防通道", value: 86 },
	{ name: "电梯困人", value: 62 },
	{ name: "高空坠物", value: 48 },
	{ name: "燃气隐患", value: 34 },
	{ name: "积水点位", value: 28 },
];

export const DEVICE_ONLINE = [
	{ name: "视频监控", value: 98.9, count: "3,280 路" },
	{ name: "物联感知", value: 97.6, count: "1,462 个" },
	{ name: "单兵终端", value: 99.2, count: "186 台" },
];

export const DUTY_STATS = [
	{ label: "应到", value: "186" },
	{ label: "在岗", value: "142" },
	{ label: "巡查", value: "38" },
	{ label: "备勤", value: "6" },
];

export type ScreenScatterLayer = "dutyGrids" | "fireGrids" | "communities" | "buildings";

export type ScreenScatterPoint = {
	id: string;
	layer: ScreenScatterLayer;
	name: string;
	lng: number;
	lat: number;
	/** 聚合计数的权重：责任/消防/小区为 1，楼栋为抽样代表的楼栋数。 */
	weight: number;
	area: string;
	status: string;
};

export const SCREEN_SCATTER_LAYERS: Array<{
	key: ScreenScatterLayer;
	label: string;
	count: number;
	hint: string;
}> = [
	{ key: "dutyGrids", label: "责任网格", count: SCREEN_SUMMARY.dutyGrids, hint: "361 个责任网格撒点" },
	{ key: "fireGrids", label: "消防网格", count: SCREEN_SUMMARY.fireGrids, hint: "7 个消防网格撒点" },
	{ key: "communities", label: "小区", count: SCREEN_SUMMARY.communities, hint: "1,495 个小区撒点" },
	{ key: "buildings", label: "楼栋", count: SCREEN_SUMMARY.buildings, hint: "71,655 栋楼宇撒点（抽样聚合）" },
];

const SCATTER_AREAS = [
	{ name: "锦北片区", center: [121.496, 31.096] as const, spread: [0.013, 0.01] as const },
	{ name: "浦锦北苑", center: [121.52, 31.088] as const, spread: [0.011, 0.009] as const },
	{ name: "锦中家园", center: [121.506, 31.07] as const, spread: [0.011, 0.009] as const },
	{ name: "锦南片区", center: [121.531, 31.063] as const, spread: [0.013, 0.009] as const },
	{ name: "浦江片区", center: [121.478, 31.077] as const, spread: [0.013, 0.011] as const },
	{ name: "陈行片区", center: [121.536, 31.095] as const, spread: [0.011, 0.009] as const },
	{ name: "世博家园", center: [121.492, 31.058] as const, spread: [0.01, 0.008] as const },
	{ name: "芦恒片区", center: [121.514, 31.11] as const, spread: [0.012, 0.008] as const },
];

const COMMUNITY_NAMES = [
	"浦锦北苑",
	"锦中家园",
	"锦南公寓",
	"世博家园",
	"浦江馨苑",
	"陈行新村",
	"芦恒雅苑",
	"锦北花苑",
];

function createRng(seed: number) {
	let value = seed >>> 0;
	return () => {
		value += 0x6d2b79f5;
		let result = Math.imul(value ^ (value >>> 15), 1 | value);
		result ^= result + Math.imul(result ^ (result >>> 7), 61 | result);
		return ((result ^ (result >>> 14)) >>> 0) / 4294967296;
	};
}

function scatterPosition(area: (typeof SCATTER_AREAS)[number], rng: () => number): { lng: number; lat: number } {
	const angle = rng() * Math.PI * 2;
	const radius = Math.sqrt(rng());
	return {
		lng: Number((area.center[0] + Math.cos(angle) * area.spread[0] * radius).toFixed(6)),
		lat: Number((area.center[1] + Math.sin(angle) * area.spread[1] * radius).toFixed(6)),
	};
}

type ScatterArea = (typeof SCATTER_AREAS)[number];

type ScatterLayerSpec = {
	count: number;
	seed: number;
	sample?: number;
	weight?: (index: number) => number;
	name: (area: ScatterArea, index: number) => string;
	status?: (index: number) => string;
};

function buildScatterLayer(layer: ScreenScatterLayer, spec: ScatterLayerSpec): ScreenScatterPoint[] {
	const rng = createRng(spec.seed);
	const size = spec.sample ?? spec.count;
	return Array.from({ length: size }, (_, index) => {
		const area = SCATTER_AREAS[index % SCATTER_AREAS.length];
		const position = scatterPosition(area, rng);
		return {
			id: `${layer}-${index + 1}`,
			layer,
			name: spec.name(area, index),
			...position,
			weight: spec.weight?.(index) ?? 1,
			area: area.name,
			status: spec.status?.(index) ?? "正常",
		};
	});
}

const DUTY_GRID_STATUSES = ["正常", "正常", "正常", "重点关注"];

function buildDutyGridPoints(): ScreenScatterPoint[] {
	return buildScatterLayer("dutyGrids", {
		count: SCREEN_SUMMARY.dutyGrids,
		seed: 20261225,
		name: (area, index) => `${area.name}第 ${String((index % 48) + 1).padStart(2, "0")} 责任网格`,
		status: (index) => DUTY_GRID_STATUSES[index % DUTY_GRID_STATUSES.length],
	});
}

function buildFireGridPoints(): ScreenScatterPoint[] {
	return buildScatterLayer("fireGrids", {
		count: SCREEN_SUMMARY.fireGrids,
		seed: 20261224,
		name: (area) => `${area.name}消防网格`,
		status: () => "在线",
	});
}

function buildCommunityPoints(): ScreenScatterPoint[] {
	return buildScatterLayer("communities", {
		count: SCREEN_SUMMARY.communities,
		seed: 20261226,
		name: (_area, index) =>
			`${COMMUNITY_NAMES[index % COMMUNITY_NAMES.length]} ${Math.floor(index / COMMUNITY_NAMES.length) + 1} 期`,
		status: (index) => (index % 9 === 0 ? "重点关注" : "正常"),
	});
}

function buildBuildingPoints(): ScreenScatterPoint[] {
	const sampleCount = 1800;
	const baseWeight = Math.floor(SCREEN_SUMMARY.buildings / sampleCount);
	const remainder = SCREEN_SUMMARY.buildings - baseWeight * sampleCount;
	return buildScatterLayer("buildings", {
		count: SCREEN_SUMMARY.buildings,
		seed: 20261227,
		sample: sampleCount,
		weight: (index) => baseWeight + (index < remainder ? 1 : 0),
		name: (area, index) => `${area.name} ${String((index % 20) + 1).padStart(2, "0")} 号楼群`,
	});
}

export const SCREEN_SCATTER_POINTS: Record<ScreenScatterLayer, ScreenScatterPoint[]> = {
	dutyGrids: buildDutyGridPoints(),
	fireGrids: buildFireGridPoints(),
	communities: buildCommunityPoints(),
	buildings: buildBuildingPoints(),
};
