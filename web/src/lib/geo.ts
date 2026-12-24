/**
 * 地图坐标与面文本的小工具。
 *
 * 档案里的经纬度与 boundary 都是 WGS-84;高德底图是 GCJ-02,
 * 所以画到地图上之前要把 WGS-84 转成 GCJ-02,在地图上点选/画出来的点再转回 WGS-84 存回档案。
 */

export type MapPolygon = { outer: number[][]; holes: number[][][] };

const GCJ_A = 6378245.0;
// 偏心率平方的标准值;double 精度下等价于 0.00669342162296594323。
const GCJ_EE = 0.006693421622965943;

function outOfChina(lng: number, lat: number) {
	return !(lng > 73.66 && lng < 135.05 && lat > 3.86 && lat < 53.55);
}

function transformLat(x: number, y: number) {
	let r = -100 + 2 * x + 3 * y + 0.2 * y * y + 0.1 * x * y + 0.2 * Math.sqrt(Math.abs(x));
	r += ((20 * Math.sin(6 * x * Math.PI) + 20 * Math.sin(2 * x * Math.PI)) * 2) / 3;
	r += ((20 * Math.sin(y * Math.PI) + 40 * Math.sin((y / 3) * Math.PI)) * 2) / 3;
	r += ((160 * Math.sin((y / 12) * Math.PI) + 320 * Math.sin((y * Math.PI) / 30)) * 2) / 3;
	return r;
}

function transformLng(x: number, y: number) {
	let r = 300 + x + 2 * y + 0.1 * x * x + 0.1 * x * y + 0.1 * Math.sqrt(Math.abs(x));
	r += ((20 * Math.sin(6 * x * Math.PI) + 20 * Math.sin(2 * x * Math.PI)) * 2) / 3;
	r += ((20 * Math.sin(x * Math.PI) + 40 * Math.sin((x / 3) * Math.PI)) * 2) / 3;
	r += ((150 * Math.sin((x / 12) * Math.PI) + 300 * Math.sin((x / 30) * Math.PI)) * 2) / 3;
	return r;
}

/** WGS-84 → GCJ-02(高德底图用)。 */
export function wgs84ToGcj02(lng: number, lat: number): [number, number] {
	if (!Number.isFinite(lng) || !Number.isFinite(lat) || outOfChina(lng, lat)) return [lng, lat];
	let dLat = transformLat(lng - 105, lat - 35);
	let dLng = transformLng(lng - 105, lat - 35);
	const radLat = (lat / 180) * Math.PI;
	let magic = Math.sin(radLat);
	magic = 1 - GCJ_EE * magic * magic;
	const sqrtMagic = Math.sqrt(magic);
	dLat = (dLat * 180) / (((GCJ_A * (1 - GCJ_EE)) / (magic * sqrtMagic)) * Math.PI);
	dLng = (dLng * 180) / ((GCJ_A / sqrtMagic) * Math.cos(radLat) * Math.PI);
	return [lng + dLng, lat + dLat];
}

/** GCJ-02 → WGS-84(地图点选/画面后转回档案坐标用);和坐标转换服务一样迭代三次逼近。 */
export function gcj02ToWgs84(lng: number, lat: number): [number, number] {
	if (!Number.isFinite(lng) || !Number.isFinite(lat) || outOfChina(lng, lat)) return [lng, lat];
	let wLng = lng;
	let wLat = lat;
	for (let i = 0; i < 3; i++) {
		const [gLng, gLat] = wgs84ToGcj02(wLng, wLat);
		wLng += lng - gLng;
		wLat += lat - gLat;
	}
	return [wLng, wLat];
}

/** 经纬度文本统一保留到 8 位小数(约 1 毫米),去掉末尾多余的 0。 */
export function formatCoordinate(value: number): string {
	const text = value.toFixed(8);
	if (!text.includes(".")) return text;
	return text.replace(/0+$/, "").replace(/\.$/, "");
}

function nestedDepth(value: unknown): number {
	if (!Array.isArray(value)) return 0;
	let maxChild = 0;
	for (const item of value) {
		maxChild = Math.max(maxChild, nestedDepth(item));
	}
	return maxChild + 1;
}

/** 解析 WKT 面文本:支持 MULTIPOLYGON / POLYGON,以及 geo 库里省略关键字的裸括号坐标。 */
export function parseBoundaryPolygons(text: string | undefined | null): MapPolygon[] {
	const trimmed = (text ?? "").trim();
	if (!trimmed) return [];
	let rest = trimmed;
	let kind = "";
	const upper = trimmed.toUpperCase();
	for (const keyword of ["MULTIPOLYGON", "POLYGON"]) {
		if (!upper.startsWith(keyword)) continue;
		const after = trimmed.slice(keyword.length).trim();
		if (!after) continue;
		const first = after[0];
		if (first === "(" || /[ZMz z]/.test(first)) {
			kind = keyword;
			rest = after;
			break;
		}
	}
	rest = rest.trim();
	if (/^[ZzMm]/.test(rest)) {
		const index = rest.indexOf("(");
		if (index > 0) rest = rest.slice(index).trim();
	}
	if (!rest.startsWith("(")) return [];

	let pos = 0;
	const skipSpace = () => {
		while (pos < rest.length && /[\s,]/.test(rest[pos])) pos++;
	};
	const parseGroup = (): unknown[] | null => {
		if (rest[pos] !== "(") return null;
		pos++;
		const items: unknown[] = [];
		for (;;) {
			skipSpace();
			if (pos >= rest.length) return null;
			if (rest[pos] === ")") {
				pos++;
				return items;
			}
			if (rest[pos] === "(") {
				const nested = parseGroup();
				if (!nested) return null;
				items.push(nested);
				continue;
			}
			// 读一个坐标点:两个数字。
			const numbers: number[] = [];
			for (let index = 0; index < 2; index++) {
				skipSpace();
				const start = pos;
				while (pos < rest.length && /[-+0-9.eE]/.test(rest[pos])) pos++;
				if (pos === start) return null;
				const number = Number(rest.slice(start, pos));
				if (!Number.isFinite(number)) return null;
				numbers.push(number);
			}
			items.push(numbers);
		}
	};
	const root = parseGroup();
	if (!root) return [];
	skipSpace();
	if (pos !== rest.length) return [];

	const asPoint = (value: unknown): number[] | null =>
		Array.isArray(value) && value.length >= 2 && typeof value[0] === "number" && typeof value[1] === "number"
			? [value[0], value[1]]
			: null;
	const asRing = (value: unknown): number[][] | null => {
		if (!Array.isArray(value)) return null;
		const ring: number[][] = [];
		for (const item of value) {
			const point = asPoint(item);
			if (!point) return null;
			ring.push(point);
		}
		return ring.length >= 3 ? ring : null;
	};
	const asPolygon = (value: unknown): MapPolygon | null => {
		if (!Array.isArray(value)) return null;
		const rings: number[][][] = [];
		for (const item of value) {
			const ring = asRing(item);
			if (!ring) return null;
			rings.push(ring);
		}
		if (rings.length === 0) return null;
		return { outer: rings[0], holes: rings.slice(1) };
	};

	let geometryKind = kind;
	if (!geometryKind) {
		const depth = nestedDepth(root);
		if (depth === 4) geometryKind = "MULTIPOLYGON";
		else if (depth === 3) geometryKind = "POLYGON";
		else return [];
	}
	const polygons: MapPolygon[] = [];
	if (geometryKind === "MULTIPOLYGON") {
		for (const item of root) {
			// 有些同步脚本把面拼成 MULTIPOLYGON ((((…))))，多包了一层括号；
			// 这里逐层剥掉单元素外壳，正常四层结构会直接一次解析成功。
			let candidate: unknown = item;
			let guard = 0;
			while (!asPolygon(candidate) && Array.isArray(candidate) && candidate.length === 1 && guard < 3) {
				candidate = candidate[0];
				guard++;
			}
			const polygon = asPolygon(candidate);
			if (polygon) polygons.push(polygon);
		}
	} else {
		const polygon = asPolygon(root);
		if (polygon) polygons.push(polygon);
	}
	return polygons;
}

/** 把画面结果写成标准 WKT(面环闭合)。 */
export function boundaryWkt(polygons: MapPolygon[]): string {
	const ringText = (ring: number[][]) => {
		const closed = [...ring];
		const first = closed[0];
		const last = closed[closed.length - 1];
		if (first[0] !== last[0] || first[1] !== last[1]) closed.push(first);
		return `(${closed.map(([lng, lat]) => `${formatCoordinate(lng)} ${formatCoordinate(lat)}`).join(", ")})`;
	};
	const polygonsText = polygons
		.map((polygon) => `(${[polygon.outer, ...polygon.holes].map(ringText).join(", ")})`)
		.join(", ");
	return `MULTIPOLYGON (${polygonsText})`;
}
