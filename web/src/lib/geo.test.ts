import assert from "node:assert/strict";
import test from "node:test";
import { boundaryWkt, formatCoordinate, gcj02ToWgs84, parseBoundaryPolygons, wgs84ToGcj02 } from "./geo.ts";

// 档案里存 WGS-84,高德底图是 GCJ-02:两个方向都要转得回来,不然地图上会偏几百米。
test("WGS-84 与 GCJ-02 互转可往返", () => {
	const [gcjLng, gcjLat] = wgs84ToGcj02(121.49, 31.07);
	assert.ok(gcjLng > 121.49 && gcjLat < 31.07, "上海一带的 GCJ-02 偏移量应可见");
	const [lng, lat] = gcj02ToWgs84(gcjLng, gcjLat);
	assert.ok(Math.abs(lng - 121.49) < 1e-6 && Math.abs(lat - 31.07) < 1e-6, "往返误差应在 1e-6 内");
});

test("解析 MULTIPOLYGON:外环与洞分组", () => {
	const polygons = parseBoundaryPolygons(
		"MULTIPOLYGON (((0 0, 10 0, 10 10, 0 10, 0 0), (3 3, 3 7, 7 7, 7 3, 3 3)), ((20 20, 30 20, 30 30, 20 30, 20 20)))",
	);
	assert.equal(polygons.length, 2);
	assert.equal(polygons[0].outer.length, 5);
	assert.equal(polygons[0].holes.length, 1);
	assert.equal(polygons[1].holes.length, 0);
});

test("解析 POLYGON 与 geo 库裸括号坐标", () => {
	const polygon = parseBoundaryPolygons("POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (3 3, 3 7, 7 7, 7 3, 3 3))");
	assert.equal(polygon.length, 1);
	assert.equal(polygon[0].holes.length, 1);
	const bare = parseBoundaryPolygons(
		"(((121.489 31.069, 121.491 31.069, 121.491 31.071, 121.489 31.071, 121.489 31.069)))",
	);
	assert.equal(bare.length, 1);
	assert.equal(bare[0].outer[0][0], 121.489);
	assert.deepEqual(parseBoundaryPolygons(""), []);
	assert.deepEqual(parseBoundaryPolygons("不是坐标"), []);
});

test("写回 WKT 会闭合环,并能被重新解析", () => {
	const polygons = [
		{
			outer: [
				[121.489, 31.069],
				[121.491, 31.069],
				[121.491, 31.071],
			],
			holes: [],
		},
	];
	const wkt = boundaryWkt(polygons);
	assert.ok(wkt.startsWith("MULTIPOLYGON ((("));
	const parsed = parseBoundaryPolygons(wkt);
	assert.equal(parsed.length, 1);
	assert.equal(parsed[0].outer.length, 4);
	assert.deepEqual(parsed[0].outer[0], parsed[0].outer[3]);
});

test("解析多包一层括号的 MULTIPOLYGON（楼栋同步数据）", () => {
	const polygons = parseBoundaryPolygons(
		"MULTIPOLYGON ((((121.489434824 31.118401614, 121.489493285 31.118420013, 121.4895 31.1185, 121.489434824 31.118401614))))",
	);
	assert.equal(polygons.length, 1);
	assert.ok(polygons[0].outer.length >= 3);
});

test("坐标文本保留 8 位小数并去掉末尾 0", () => {
	assert.equal(formatCoordinate(121.49), "121.49");
	assert.equal(formatCoordinate(121.4903840401), "121.49038404");
	assert.equal(formatCoordinate(31), "31");
});
