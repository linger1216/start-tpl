import assert from "node:assert/strict";
import test from "node:test";
import {
	activityStats,
	buildMonthGrid,
	calendarGrid,
	calendarHeatLayout,
	categoryBarDomain,
	clipText,
	computeBoxplotStats,
	estimateTextWidth,
	fitText,
	funnelMetrics,
	heatFill,
	heatScale,
	linearRegression,
	linePath,
	matrixHeatLayout,
	monthHeatLayout,
	niceTicks,
	resolveHeatMatrix,
	sortCategories,
	stackOffsets,
} from "./chart-math.ts";

function at<T>(list: T[], index: number): T {
	const item = list[index];
	if (item === undefined) throw new Error(`缺少下标 ${index}`);
	return item;
}

function cellAt<T extends { date: string }>(cells: T[], date: string): T {
	const cell = cells.find((item) => item.date === date);
	if (!cell) throw new Error(`缺少日期 ${date}`);
	return cell;
}

function matrixCellAt(cells: Array<{ row: number; col: number; value: number | null }>, row: number, col: number) {
	const cell = cells.find((item) => item.row === row && item.col === col);
	if (!cell) throw new Error(`缺少矩阵格 ${row},${col}`);
	return cell;
}

test("箱线图统计计算四分位、须与离群点", () => {
	const stats = computeBoxplotStats([1, 2, 3, 4, 5, 6, 7, 8, 9, 100]);
	assert.equal(stats.count, 10);
	assert.equal(stats.min, 1);
	assert.equal(stats.max, 100);
	assert.ok(Math.abs(stats.q1 - 3.25) < 1e-9);
	assert.ok(Math.abs(stats.median - 5.5) < 1e-9);
	assert.ok(Math.abs(stats.q3 - 7.75) < 1e-9);
	assert.deepEqual(stats.outliers, [100]);
	assert.equal(stats.whiskerLow, 1);
	assert.equal(stats.whiskerHigh, 9);
	assert.deepEqual(computeBoxplotStats([]).outliers, []);
});

test("箱线图统计过滤非有限值并支持自定义须系数", () => {
	const stats = computeBoxplotStats([1, 2, 3, 4, Number.NaN, Number.POSITIVE_INFINITY, 10], 3);
	assert.equal(stats.count, 5);
	assert.deepEqual(stats.outliers, []);
	assert.equal(stats.whiskerHigh, 10);
});

test("坐标轴取整刻度覆盖数据范围", () => {
	const axis = niceTicks(0, 97, 5);
	assert.ok(axis.min <= 0);
	assert.ok(axis.max >= 97);
	assert.ok(axis.ticks.length >= 4);
	assert.equal(axis.ticks[0], axis.min);
	assert.equal(axis.ticks[axis.ticks.length - 1], axis.max);
	const zero = niceTicks(5, 5, 4);
	assert.ok(zero.max > zero.min);
});

test("漏斗各阶段计算占比与环节转化率", () => {
	const metrics = funnelMetrics([1000, 600, 300, 300]);
	assert.equal(metrics.length, 4);
	assert.ok(Math.abs(at(metrics, 0).ratio - 1) < 1e-9);
	assert.equal(at(metrics, 0).stepRate, null);
	assert.ok(Math.abs(at(metrics, 1).ratio - 0.6) < 1e-9);
	assert.ok(Math.abs((at(metrics, 1).stepRate ?? Number.NaN) - 0.6) < 1e-9);
	assert.ok(Math.abs((at(metrics, 2).stepRate ?? Number.NaN) - 0.5) < 1e-9);
	assert.ok(Math.abs((at(metrics, 3).stepRate ?? Number.NaN) - 1) < 1e-9);
	assert.equal(funnelMetrics([]).length, 0);
});

test("分类柱状数据排序保持原顺序或升降序且不修改入参", () => {
	const input = [
		{ label: "直营网店", value: 42 },
		{ label: "经销门店", value: 68 },
		{ label: "社区团购", value: 27 },
	];
	assert.deepEqual(
		sortCategories(input, "none").map((item) => item.label),
		["直营网店", "经销门店", "社区团购"],
	);
	assert.deepEqual(
		sortCategories(input, "desc").map((item) => item.label),
		["经销门店", "直营网店", "社区团购"],
	);
	assert.deepEqual(
		sortCategories(input, "asc").map((item) => item.label),
		["社区团购", "直营网店", "经销门店"],
	);
	assert.equal(at(input, 0).label, "直营网店");
	const domain = categoryBarDomain([42, 68, 27]);
	assert.ok(domain.max >= 68);
	assert.equal(at(domain.ticks, 0), 0);
});

test("热力填充色按等级混入强调色且空档走空底色", () => {
	assert.equal(heatFill("#3d9be9", 0, 5), "var(--dvc-heat-empty)");
	assert.equal(heatFill("#3d9be9", 1, 5), "color-mix(in oklab, #3d9be9 32%, var(--dvc-heat-empty))");
	assert.equal(heatFill("#3d9be9", 5, 5), "color-mix(in oklab, #3d9be9 90%, var(--dvc-heat-empty))");
	assert.equal(heatFill("#3d9be9", 9, 5), "color-mix(in oklab, #3d9be9 90%, var(--dvc-heat-empty))");
});

test("热力等级按最大值分档并处理空值", () => {
	const scale = heatScale([0, 2, 4, 8, 10], 4);
	assert.equal(scale.max, 10);
	assert.equal(scale.levelOf(0), 0);
	assert.equal(scale.levelOf(2), 1);
	assert.equal(scale.levelOf(10), 4);
	assert.equal(scale.levelOf(Number.NaN), 0);
	assert.equal(heatScale([], 5).max, 1);
});

test("年度活动日历按周列排布并生成月份标签", () => {
	const data = [
		{ date: "2026-01-01", value: 3 },
		{ date: "2026-01-05", value: 7 },
		{ date: "2026-02-10", value: 0 },
	];
	const grid = calendarGrid(data, { year: 2026, weekStart: 1 });
	assert.ok(grid.weekCount >= 52 && grid.weekCount <= 54);
	assert.equal(grid.cells.length, 365);
	const first = grid.cells.find((cell) => cell.date === "2026-01-01");
	assert.ok(first);
	assert.equal(first.week, 0);
	assert.equal(first.weekday, 3);
	assert.equal(first.value, 3);
	assert.equal(cellAt(grid.cells, "2026-01-05").value, 7);
	assert.equal(cellAt(grid.cells, "2026-01-02").value, 0);
	assert.ok(grid.months.some((month) => month.label === "1月"));
	assert.ok(grid.months.some((month) => month.label === "2月"));
	const sundayGrid = calendarGrid(data, { year: 2026, weekStart: 0 });
	assert.equal(cellAt(sundayGrid.cells, "2026-01-01").weekday, 4);
});

test("活动日历支持自定义起止日期与去重日期", () => {
	const grid = calendarGrid(
		[
			{ date: "2026-03-02", value: 1 },
			{ date: "2026-03-02", value: 4 },
			{ date: "2026-03-05", value: 2 },
		],
		{ start: "2026-03-01", end: "2026-03-14", weekStart: 1 },
	);
	assert.equal(grid.cells.length, 14);
	assert.equal(cellAt(grid.cells, "2026-03-02").value, 4);
	assert.equal(cellAt(grid.cells, "2026-03-14").week, 2);
});

test("活动统计计算累计、活跃天数与连续天数", () => {
	const stats = activityStats([
		{ date: "2026-01-01", value: 2 },
		{ date: "2026-01-02", value: 1 },
		{ date: "2026-01-03", value: 0 },
		{ date: "2026-01-04", value: 5 },
		{ date: "2026-01-05", value: 3 },
		{ date: "2026-01-06", value: 4 },
	]);
	assert.equal(stats.total, 15);
	assert.equal(stats.activeDays, 5);
	assert.equal(stats.longestStreak, 3);
	assert.equal(stats.latestStreak, 3);
	const broken = activityStats([
		{ date: "2026-01-01", value: 2 },
		{ date: "2026-01-03", value: 1 },
	]);
	assert.equal(broken.longestStreak, 1);
	assert.equal(broken.latestStreak, 1);
});

test("月度面板热力按周生成日期格与前置偏移", () => {
	const grid = buildMonthGrid(
		[
			{ date: "2026-01-01", value: 6 },
			{ date: "2026-01-31", value: 2 },
			{ date: "2026-02-01", value: 9 },
		],
		"2026-01",
		1,
	);
	assert.equal(grid.month, "2026-01");
	assert.equal(grid.leading, 3);
	assert.equal(grid.weekCount, 5);
	assert.equal(grid.cells.length, 31);
	const first = cellAt(grid.cells, "2026-01-01");
	assert.equal(first.week, 0);
	assert.equal(first.weekday, 3);
	assert.equal(first.value, 6);
	assert.equal(cellAt(grid.cells, "2026-01-31").value, 2);
	assert.equal(buildMonthGrid([], "2026-02", 0).leading, 0);
});

test("热力矩阵归一化支持 values 矩阵与稀疏 cells", () => {
	const matrix = resolveHeatMatrix({
		rows: ["A", "B"],
		columns: ["x", "y", "z"],
		values: [
			[1, 2, null],
			[4, null, 6],
		],
	});
	assert.deepEqual(matrix.rows, ["A", "B"]);
	assert.deepEqual(matrix.columns, ["x", "y", "z"]);
	assert.equal(matrixCellAt(matrix.cells, 0, 2).value, null);
	assert.equal(matrixCellAt(matrix.cells, 1, 2).value, 6);

	const sparse = resolveHeatMatrix({
		cells: [
			{ row: "华东", column: "1月", value: 12 },
			{ row: "华北", column: "1月", value: 4 },
			{ row: "华东", column: "2月", value: 8 },
			{ row: "华南", column: "3月", value: null },
		],
	});
	assert.deepEqual(sparse.rows, ["华东", "华北", "华南"]);
	assert.deepEqual(sparse.columns, ["1月", "2月", "3月"]);
	assert.equal(sparse.cells.length, 9);
	assert.equal(matrixCellAt(sparse.cells, 2, 1).value, null);
});

test("堆叠偏移按序列与分类累加且负值归零", () => {
	const offsets = stackOffsets([
		[10, 0, 4],
		[5, -3, 6],
		[2, 8, Number.NaN],
	]);
	assert.deepEqual(offsets, [
		[0, 0, 0],
		[10, 0, 4],
		[15, 0, 10],
	]);
	assert.deepEqual(stackOffsets([]), []);
});

test("分类排序支持自定义排序依据", () => {
	const items = [
		{ label: "A", value: 1, total: 9 },
		{ label: "B", value: 5, total: 6 },
		{ label: "C", value: 3, total: 12 },
	];
	assert.deepEqual(
		sortCategories(items, "desc", (item) => item.total).map((item) => item.label),
		["C", "A", "B"],
	);
	assert.deepEqual(
		sortCategories(items, "asc", (item) => item.total).map((item) => item.label),
		["B", "A", "C"],
	);
});

test("线性回归计算趋势线并处理退化输入", () => {
	const regression = linearRegression([
		{ x: 1, y: 3 },
		{ x: 2, y: 5 },
		{ x: 3, y: 7 },
	]);
	assert.ok(Math.abs(regression.slope - 2) < 1e-9);
	assert.ok(Math.abs(regression.intercept - 1) < 1e-9);
	assert.equal(linearRegression([{ x: 1, y: 4 }]).slope, 0);
	assert.equal(linearRegression([{ x: 1, y: 4 }]).intercept, 4);
	const flat = linearRegression([
		{ x: 2, y: 1 },
		{ x: 2, y: 9 },
	]);
	assert.equal(flat.slope, 0);
	assert.equal(flat.intercept, 5);
	assert.deepEqual(linearRegression([]), { slope: 0, intercept: 0 });
});

test("标签截断与折线路径生成", () => {
	assert.equal(clipText("浦锦街道", 6), "浦锦街道");
	assert.equal(clipText("江川路街道", 4), "江川路…");
	const straight = linePath([
		[0, 10],
		[10, 0],
	]);
	assert.equal(straight, "M 0.00 10.00 L 10.00 0.00");
	const curved = linePath(
		[
			[0, 10],
			[10, 0],
			[20, 10],
		],
		true,
	);
	assert.ok(curved.startsWith("M 0.00 10.00 C"));
	assert.ok(curved.includes("20.00 10.00"));
	assert.equal(linePath([]), "");
});

test("矩阵热力布局按行列定位格子并生成标签", () => {
	const matrix = resolveHeatMatrix({
		rows: ["浦锦街道", "七宝镇"],
		columns: ["01", "02", "03"],
		values: [
			[1, null, 3],
			[4, 5, 6],
		],
	});
	const layout = matrixHeatLayout(matrix);
	assert.equal(layout.cells.length, 6);
	assert.equal(layout.rowCount, 2);
	assert.equal(layout.colCount, 3);
	const first = at(layout.cells, 0);
	assert.equal(first.key, "0:0");
	assert.equal(first.row, 0);
	assert.equal(first.col, 0);
	assert.equal(first.title, "浦锦街道 · 01");
	assert.ok(at(layout.cells, 1).value === null);
	assert.ok(layout.labels.some((label) => label.text === "浦锦街道"));
	const hidden = matrixHeatLayout(matrix, { showRowLabels: false, showColumnLabels: false });
	assert.ok(hidden.cells.length === 6);
	assert.equal(
		hidden.labels.some((label) => label.anchor === "end"),
		false,
	);
});

test("热力格三种布局共用键盘网格坐标", () => {
	const data = [
		{ date: "2026-01-01", value: 3 },
		{ date: "2026-01-02", value: 5 },
	];
	const calendar = calendarHeatLayout(calendarGrid(data, { year: 2026, weekStart: 1 }));
	assert.equal(calendar.cells.length, 365);
	const jan1 = calendar.cells.find((cell) => cell.key === "2026-01-01");
	assert.ok(jan1);
	assert.equal(jan1.row, 3);
	assert.equal(jan1.col, 0);
	assert.equal(jan1.value, 3);
	assert.equal(calendar.rowCount, 7);

	const month = monthHeatLayout(buildMonthGrid(data, "2026-01", 1));
	const day1 = month.cells.find((cell) => cell.key === "2026-01-01");
	assert.ok(day1);
	assert.equal(day1.label, "1");
	assert.equal(day1.title, "2026-01-01 周四");
	assert.equal(month.colCount, 7);
	assert.ok(month.labels.some((label) => label.text === "一"));
});

test("文本宽度估算与按宽截断", () => {
	assert.ok(Math.abs(estimateTextWidth("浦锦", 10) - 20) < 1e-9);
	assert.ok(Math.abs(estimateTextWidth("1234", 10) - 23.2) < 1e-9);
	assert.equal(fitText("08:00", 40, 9), "08:00");
	assert.equal(fitText("08:00", 22, 9), "08:…");
	assert.equal(fitText("江川路街道", 40, 9), "江川路…");
});
