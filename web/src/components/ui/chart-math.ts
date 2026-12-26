// 纯函数图表数学工具：箱线统计、坐标轴、漏斗、分类柱、热力分档与日历格生成。
// 不依赖 React/DOM，供 ui 图表组件复用并便于 node --test 直接覆盖。

export function clamp(value: number, low: number, high: number): number {
	return Math.min(high, Math.max(low, value));
}

/** 排序数组的分位数（线性插值）。 */
export function quantile(sorted: number[], q: number): number {
	if (!sorted.length) return 0;
	const at = (sorted.length - 1) * q;
	const low = Math.floor(at);
	const high = Math.ceil(at);
	return sorted[low] + (sorted[high] - sorted[low]) * (at - low);
}

export interface BoxplotStats {
	min: number;
	max: number;
	q1: number;
	median: number;
	q3: number;
	whiskerLow: number;
	whiskerHigh: number;
	outliers: number[];
	count: number;
}

/** 计算一组数值的箱线统计；须为 [q1-k·IQR, q3+k·IQR] 内最远的实际数据点。 */
export function computeBoxplotStats(values: number[], whiskerK = 1.5): BoxplotStats {
	const sorted = values.filter((value) => Number.isFinite(value)).sort((a, b) => a - b);
	if (!sorted.length) {
		return { min: 0, max: 0, q1: 0, median: 0, q3: 0, whiskerLow: 0, whiskerHigh: 0, outliers: [], count: 0 };
	}
	const q1 = quantile(sorted, 0.25);
	const median = quantile(sorted, 0.5);
	const q3 = quantile(sorted, 0.75);
	const iqr = q3 - q1;
	const lowBound = q1 - Math.max(0, whiskerK) * iqr;
	const highBound = q3 + Math.max(0, whiskerK) * iqr;
	const inRange = sorted.filter((value) => value >= lowBound && value <= highBound);
	const whiskerLow = inRange[0] ?? q1;
	const whiskerHigh = inRange[inRange.length - 1] ?? q3;
	const outliers = sorted.filter((value) => value < lowBound || value > highBound);
	return {
		min: sorted[0],
		max: sorted[sorted.length - 1],
		q1,
		median,
		q3,
		whiskerLow,
		whiskerHigh,
		outliers,
		count: sorted.length,
	};
}

export interface NiceAxis {
	min: number;
	max: number;
	ticks: number[];
}

/** 生成覆盖 [min, max] 的整洁坐标轴：nice 步长、向外取整并返回刻度列表。 */
export function niceTicks(min: number, max: number, count = 5): NiceAxis {
	let lo = Number.isFinite(min) ? min : 0;
	let hi = Number.isFinite(max) ? max : 1;
	if (lo > hi) [lo, hi] = [hi, lo];
	if (lo === hi) {
		if (lo === 0) {
			hi = 1;
		} else {
			const pad = Math.abs(lo) * 0.1 || 1;
			lo -= pad;
			hi += pad;
		}
	}
	const span = hi - lo;
	const rawStep = span / Math.max(1, count) || 1;
	const power = 10 ** Math.floor(Math.log10(rawStep));
	const unit = rawStep / power;
	const step = (unit >= 7 ? 10 : unit >= 3 ? 5 : unit >= 1.5 ? 2 : 1) * power;
	const niceLo = Math.floor(lo / step) * step;
	const niceHi = Math.ceil(hi / step) * step;
	const safeHi = niceHi > niceLo ? niceHi : niceLo + step;
	const steps = Math.max(1, Math.round((safeHi - niceLo) / step));
	const ticks = Array.from({ length: steps + 1 }, (_, index) => Number((niceLo + step * index).toFixed(10)));
	return { min: ticks[0], max: ticks[ticks.length - 1], ticks };
}

export interface FunnelStageMetric {
	ratio: number;
	share: number;
	stepRate: number | null;
}

/** 漏斗阶段指标：相对首环节占比、占总量的比例、相对上一环节转化率（首环节为 null）。 */
export function funnelMetrics(values: number[]): FunnelStageMetric[] {
	const first = Number.isFinite(values[0]) ? values[0] : 0;
	return values.map((raw, index) => {
		const value = Number.isFinite(raw) ? Math.max(0, raw) : 0;
		const ratio = first > 0 ? clamp(value / first, 0, 1) : 0;
		const previous = index > 0 ? (Number.isFinite(values[index - 1]) ? Math.max(0, values[index - 1]) : 0) : 0;
		const stepRate = index === 0 ? null : previous > 0 ? value / previous : 0;
		return { ratio, share: ratio, stepRate };
	});
}

/** 分类排序：复制输入并按值排序，`none` 保持原顺序；`metric` 可指定排序依据（如堆叠合计）。 */
export function sortCategories<T extends { label: string; value: number }>(
	items: T[],
	sort: "none" | "asc" | "desc",
	metric?: (item: T) => number,
): T[] {
	const copy = items.slice();
	const readMetric = metric ?? ((item: T) => item.value);
	if (sort === "asc") copy.sort((a, b) => readMetric(a) - readMetric(b));
	if (sort === "desc") copy.sort((a, b) => readMetric(b) - readMetric(a));
	return copy;
}

/** 堆叠偏移：返回每个序列在各分类上的起点（负值与非法值按 0 处理）。 */
export function stackOffsets(seriesValues: number[][]): number[][] {
	const offsets: number[][] = [];
	const running: number[] = [];
	for (const values of seriesValues) {
		const row: number[] = [];
		values.forEach((raw, index) => {
			const value = Number.isFinite(raw) && raw > 0 ? raw : 0;
			const start = running[index] ?? 0;
			row.push(start);
			running[index] = start + value;
		});
		offsets.push(row);
	}
	return offsets;
}

/** 最小二乘线性回归：散点趋势线的斜率与截距；点不足或 x 全等时斜率为 0。 */
export function linearRegression(points: Array<{ x: number; y: number }>): { slope: number; intercept: number } {
	const valid = points.filter((point) => Number.isFinite(point.x) && Number.isFinite(point.y));
	if (!valid.length) return { slope: 0, intercept: 0 };
	const meanX = valid.reduce((sum, point) => sum + point.x, 0) / valid.length;
	const meanY = valid.reduce((sum, point) => sum + point.y, 0) / valid.length;
	const denominator = valid.reduce((sum, point) => sum + (point.x - meanX) ** 2, 0);
	if (denominator === 0) return { slope: 0, intercept: meanY };
	const numerator = valid.reduce((sum, point) => sum + (point.x - meanX) * (point.y - meanY), 0);
	const slope = numerator / denominator;
	return { slope, intercept: meanY - slope * meanX };
}

/** 估算文本宽度（按字号）：CJK 全角按 1 字宽，数字与拉丁字母按 0.58 字宽。 */
export function estimateTextWidth(text: string, fontSize: number): number {
	let width = 0;
	for (const char of text) {
		width += (char.codePointAt(0) ?? 0) > 0x2e80 ? fontSize : fontSize * 0.58;
	}
	return width;
}

/** 按可用宽度截断标签：逐字估算，放不下时末尾补省略号。 */
export function fitText(text: string, maxWidth: number, fontSize: number): string {
	const chars = Array.from(text);
	let width = 0;
	let count = 0;
	for (const char of chars) {
		const charWidth = (char.codePointAt(0) ?? 0) > 0x2e80 ? fontSize : fontSize * 0.58;
		if (width + charWidth > maxWidth) break;
		width += charWidth;
		count += 1;
	}
	if (count >= chars.length) return text;
	return `${chars.slice(0, Math.max(1, count - 1)).join("")}…`;
}

/** 按字符数截断标签，超长时补省略号。 */
export function clipText(text: string, maxChars: number): string {
	const chars = Array.from(text);
	if (chars.length <= maxChars) return text;
	return `${chars.slice(0, Math.max(1, maxChars - 1)).join("")}…`;
}

const WEEK_LABELS_MONDAY = ["一", "二", "三", "四", "五", "六", "日"];
const WEEK_LABELS_SUNDAY = ["日", "一", "二", "三", "四", "五", "六"];

/** 周几标签：weekStart=1 为周一，0 为周日。 */
export function weekdayLabels(weekStart: 0 | 1): string[] {
	return weekStart === 0 ? WEEK_LABELS_SUNDAY : WEEK_LABELS_MONDAY;
}

/** 分类柱状图坐标轴：始终从 0 起算，支持显式最大值。 */
export function categoryBarDomain(values: number[], explicitMax?: number): NiceAxis {
	const maxValue = values.reduce((peak, value) => (Number.isFinite(value) ? Math.max(peak, value) : peak), 0);
	const upper = explicitMax !== undefined && Number.isFinite(explicitMax) && explicitMax > 0 ? explicitMax : maxValue;
	return niceTicks(0, upper > 0 ? upper : 1, 4);
}

export interface HeatScale {
	max: number;
	thresholds: number[];
	levels: number;
	levelOf: (value: number) => number;
}

/** 连续值分档：0 或非法值为 0 档，正值按最大值等比映射到 1..levels 档。 */
export function heatScale(values: number[], levels = 5): HeatScale {
	const safeLevels = Math.max(1, Math.round(levels));
	const max =
		values.reduce((peak, value) => (Number.isFinite(value) && value > 0 ? Math.max(peak, value) : peak), 0) || 1;
	const thresholds = Array.from({ length: safeLevels }, (_, index) => (max * (index + 1)) / safeLevels);
	const levelOf = (value: number) => {
		if (!Number.isFinite(value) || value <= 0) return 0;
		return clamp(Math.ceil((value / max) * safeLevels), 1, safeLevels);
	};
	return { max, thresholds, levels: safeLevels, levelOf };
}

/** 热力填充色：空档返回空底色，其余按等级把强调色混入空底色（32%–90%）。 */
export function heatFill(accent: string, level: number, levels: number): string {
	if (level <= 0) return "var(--dvc-heat-empty)";
	const safeLevels = Math.max(1, levels);
	const percent = Math.round(18 + (clamp(level, 1, safeLevels) / safeLevels) * 72);
	return `color-mix(in oklab, ${accent} ${percent}%, var(--dvc-heat-empty))`;
}

export interface HeatDatum {
	date: string;
	value: number;
}

const DAY_MS = 86_400_000;

function parseDateUTC(text: string): number | null {
	const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text);
	if (!match) return null;
	const year = Number(match[1]);
	const month = Number(match[2]);
	const day = Number(match[3]);
	const time = Date.UTC(year, month - 1, day);
	const date = new Date(time);
	if (date.getUTCFullYear() !== year || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) return null;
	return time;
}

function formatDateUTC(time: number): string {
	return new Date(time).toISOString().slice(0, 10);
}

function dateValueMap(data: HeatDatum[]): Map<string, number> {
	const map = new Map<string, number>();
	for (const entry of data) {
		if (parseDateUTC(entry.date) === null) continue;
		map.set(entry.date, Number.isFinite(entry.value) ? entry.value : 0);
	}
	return map;
}

export interface CalendarCell {
	date: string;
	value: number;
	week: number;
	weekday: number;
}

export interface CalendarMonth {
	label: string;
	week: number;
}

export interface CalendarGrid {
	start: string;
	end: string;
	weekCount: number;
	cells: CalendarCell[];
	months: CalendarMonth[];
}

/** 生成活动日历网格（周为列、周几为行）；年份视图默认 1/1–12/31，也可传 start/end 自定义。 */
export function calendarGrid(
	data: HeatDatum[],
	options: { start?: string; end?: string; year?: number; weekStart?: 0 | 1 } = {},
): CalendarGrid {
	const weekStart = options.weekStart ?? 1;
	const map = dateValueMap(data);
	let startTime = options.start ? parseDateUTC(options.start) : null;
	let endTime = options.end ? parseDateUTC(options.end) : null;
	if (options.year !== undefined) {
		startTime = Date.UTC(options.year, 0, 1);
		endTime = Date.UTC(options.year, 11, 31);
	}
	if (startTime === null || endTime === null) {
		const dates = [...map.keys()].sort();
		if (dates.length) {
			if (startTime === null) startTime = parseDateUTC(dates[0]) as number;
			if (endTime === null) endTime = parseDateUTC(dates[dates.length - 1]) as number;
		}
	}
	if (startTime === null || endTime === null || endTime < startTime) {
		return { start: "", end: "", weekCount: 0, cells: [], months: [] };
	}
	const startDate = new Date(startTime);
	const offset = (((startDate.getUTCDay() - weekStart + 7) % 7) + 7) % 7;
	const totalDays = Math.round((endTime - startTime) / DAY_MS) + 1;
	const weekCount = Math.ceil((offset + totalDays) / 7);
	const cells: CalendarCell[] = [];
	const months: CalendarMonth[] = [];
	let lastMonth = "";
	for (let index = 0; index < totalDays; index += 1) {
		const time = startTime + index * DAY_MS;
		const date = formatDateUTC(time);
		const position = offset + index;
		const monthKey = date.slice(0, 7);
		const week = Math.floor(position / 7);
		cells.push({
			date,
			value: map.get(date) ?? 0,
			week,
			weekday: position % 7,
		});
		if (monthKey !== lastMonth) {
			lastMonth = monthKey;
			months.push({ label: `${Number(date.slice(5, 7))}月`, week });
		}
	}
	return { start: formatDateUTC(startTime), end: formatDateUTC(endTime), weekCount, cells, months };
}

export interface ActivityStats {
	total: number;
	activeDays: number;
	longestStreak: number;
	latestStreak: number;
}

/** 活动统计：累计值、活跃天数、最长连续活跃天数与截至最后日期的连续活跃天数。 */
export function activityStats(data: HeatDatum[]): ActivityStats {
	const map = dateValueMap(data);
	const dates = [...map.keys()].sort();
	let total = 0;
	let activeDays = 0;
	let longest = 0;
	let streak = 0;
	let previousTime: number | null = null;
	for (const date of dates) {
		const value = map.get(date) ?? 0;
		total += value;
		const time = parseDateUTC(date) as number;
		if (value > 0) {
			activeDays += 1;
			streak = previousTime !== null && time - previousTime === DAY_MS ? streak + 1 : 1;
			longest = Math.max(longest, streak);
		} else {
			streak = 0;
		}
		previousTime = time;
	}
	const lastValue = dates.length ? (map.get(dates[dates.length - 1]) ?? 0) : 0;
	return { total, activeDays, longestStreak: longest, latestStreak: lastValue > 0 ? streak : 0 };
}

export interface MonthCell {
	date: string;
	day: number;
	value: number;
	week: number;
	weekday: number;
}

export interface MonthGrid {
	month: string;
	leading: number;
	weekCount: number;
	cells: MonthCell[];
}

/** 生成单月日历面板（按周排列的日期格）；月份格式 YYYY-MM。 */
export function buildMonthGrid(data: HeatDatum[], month: string, weekStart: 0 | 1 = 1): MonthGrid {
	const match = /^(\d{4})-(\d{2})$/.exec(month);
	if (!match) return { month, leading: 0, weekCount: 0, cells: [] };
	const year = Number(match[1]);
	const monthIndex = Number(match[2]) - 1;
	if (monthIndex < 0 || monthIndex > 11) return { month, leading: 0, weekCount: 0, cells: [] };
	const daysInMonth = new Date(Date.UTC(year, monthIndex + 1, 0)).getUTCDate();
	const firstWeekday = new Date(Date.UTC(year, monthIndex, 1)).getUTCDay();
	const leading = (((firstWeekday - weekStart + 7) % 7) + 7) % 7;
	const map = dateValueMap(data);
	const cells: MonthCell[] = [];
	for (let day = 1; day <= daysInMonth; day += 1) {
		const date = `${month}-${String(day).padStart(2, "0")}`;
		const position = leading + day - 1;
		cells.push({
			date,
			day,
			value: map.get(date) ?? 0,
			week: Math.floor(position / 7),
			weekday: position % 7,
		});
	}
	return { month, leading, weekCount: Math.floor((leading + daysInMonth - 1) / 7) + 1, cells };
}

export interface HeatMatrixCell {
	row: number;
	col: number;
	rowLabel: string;
	colLabel: string;
	value: number | null;
}

export interface HeatMatrix {
	rows: string[];
	columns: string[];
	cells: HeatMatrixCell[];
}

export interface HeatMatrixInput {
	rows?: string[];
	columns?: string[];
	values?: Array<Array<number | null>>;
	cells?: Array<{ row: string | number; column: string | number; value: number | null }>;
}

/** 归一化热力矩阵输入：支持二维 values 矩阵，或稀疏 {row, column, value} 列表。 */
export function resolveHeatMatrix(input: HeatMatrixInput): HeatMatrix {
	const rows = input.rows ? input.rows.slice() : [];
	const columns = input.columns ? input.columns.slice() : [];
	if (input.values) {
		const values = input.values;
		const rowCount = Math.max(rows.length, values.length);
		const columnCount = Math.max(columns.length, ...values.map((row) => row.length));
		while (rows.length < rowCount) rows.push(`${rows.length + 1}`);
		while (columns.length < columnCount) columns.push(`${columns.length + 1}`);
		const cells: HeatMatrixCell[] = [];
		for (let row = 0; row < rowCount; row += 1) {
			for (let col = 0; col < columnCount; col += 1) {
				const raw = values[row]?.[col];
				cells.push({
					row,
					col,
					rowLabel: rows[row],
					colLabel: columns[col],
					value: raw === undefined || raw === null || !Number.isFinite(raw) ? null : raw,
				});
			}
		}
		return { rows, columns, cells };
	}
	const sparse = input.cells ?? [];
	const values = new Map<string, number | null>();
	const rowSeen = new Set<string>();
	const colSeen = new Set<string>();
	for (const cell of sparse) {
		const rowKey = String(cell.row);
		const colKey = String(cell.column);
		if (!rows.includes(rowKey)) {
			if (!rowSeen.has(rowKey)) rows.push(rowKey);
			rowSeen.add(rowKey);
		}
		if (!columns.includes(colKey)) {
			if (!colSeen.has(colKey)) columns.push(colKey);
			colSeen.add(colKey);
		}
		const value = cell.value === null || !Number.isFinite(cell.value) ? null : cell.value;
		values.set(`${rowKey}\u0000${colKey}`, value);
	}
	const cells: HeatMatrixCell[] = [];
	for (let row = 0; row < rows.length; row += 1) {
		for (let col = 0; col < columns.length; col += 1) {
			const value = values.get(`${rows[row]}\u0000${columns[col]}`);
			cells.push({
				row,
				col,
				rowLabel: rows[row],
				colLabel: columns[col],
				value: value === undefined ? null : value,
			});
		}
	}
	return { rows, columns, cells };
}

/** 热力格模型：三种布局（矩阵 / 年度日历 / 月度面板）共用的定位结果。 */
export interface HeatCellModel {
	/** 唯一键：矩阵为 `行:列`，日历与月度面板为日期。 */
	key: string;
	/** 键盘导航用的网格行。 */
	row: number;
	/** 键盘导航用的网格列。 */
	col: number;
	x: number;
	y: number;
	width: number;
	height: number;
	rx: number;
	value: number | null;
	/** 悬停提示标题。 */
	title: string;
	/** 格内左侧文本（月度面板的日期号）。 */
	label?: string;
}

export interface HeatLabelModel {
	x: number;
	y: number;
	text: string;
	anchor: "start" | "middle" | "end";
	fontSize: number;
}

export interface HeatLayoutModel {
	width: number;
	height: number;
	cells: HeatCellModel[];
	labels: HeatLabelModel[];
	rowCount: number;
	colCount: number;
}

/** 矩阵热力布局：左侧行标签、底部列标签，格子按行列等分。 */
export function matrixHeatLayout(
	matrix: HeatMatrix,
	options: { width?: number; height?: number; showRowLabels?: boolean; showColumnLabels?: boolean } = {},
): HeatLayoutModel {
	const width = options.width ?? 320;
	const height = options.height ?? 188;
	const showRowLabels = options.showRowLabels !== false;
	const showColumnLabels = options.showColumnLabels !== false;
	const top = 4;
	const right = 6;
	const bottom = showColumnLabels ? 24 : 6;
	const rowFont = matrix.rows.length > 14 ? 7 : 8.5;
	const maxRowChars = matrix.rows.reduce((peak, item) => Math.max(peak, Array.from(item).length), 0);
	const left = showRowLabels ? Math.round(clamp(maxRowChars * rowFont * 0.72 + 8, 26, 68)) : 6;
	const cellWidth = (width - left - right) / Math.max(1, matrix.columns.length);
	const cellHeight = (height - top - bottom) / Math.max(1, matrix.rows.length);
	const gap = clamp(Math.min(cellWidth, cellHeight) * 0.14, 0.6, 1.8);
	const rx = clamp(gap, 0.6, 2.2);
	const labels: HeatLabelModel[] = [];
	if (showRowLabels) {
		matrix.rows.forEach((rowLabel, row) => {
			labels.push({
				x: left - 5,
				y: top + (row + 0.5) * cellHeight + rowFont * 0.32,
				text: clipText(rowLabel, Math.floor((left - 6) / (rowFont * 0.72))),
				anchor: "end",
				fontSize: rowFont,
			});
		});
	}
	if (showColumnLabels) {
		const columnStep = Math.max(1, Math.ceil(16 / cellWidth));
		matrix.columns.forEach((columnLabel, col) => {
			if (col % columnStep !== 0) return;
			labels.push({
				x: left + (col + 0.5) * cellWidth,
				y: height - 7,
				text: clipText(columnLabel, Math.max(2, Math.floor((columnStep * cellWidth * 0.62) / 4.2))),
				anchor: "middle",
				fontSize: 7.5,
			});
		});
	}
	const cells: HeatCellModel[] = matrix.cells.map((cell) => ({
		key: `${cell.row}:${cell.col}`,
		row: cell.row,
		col: cell.col,
		x: left + cell.col * cellWidth + gap / 2,
		y: top + cell.row * cellHeight + gap / 2,
		width: cellWidth - gap,
		height: cellHeight - gap,
		rx,
		value: cell.value,
		title: `${cell.rowLabel} · ${cell.colLabel}`,
	}));
	return {
		width,
		height,
		cells,
		labels,
		rowCount: matrix.rows.length,
		colCount: matrix.columns.length,
	};
}

/** 年度日历热力布局：周为列、周几为行，顶部月份标签、左侧周几标签。 */
export function calendarHeatLayout(
	grid: CalendarGrid,
	options: {
		weekStart?: 0 | 1;
		showMonthLabels?: boolean;
		showWeekdayLabels?: boolean;
		pitch?: number;
		cell?: number;
	} = {},
): HeatLayoutModel {
	const pitch = options.pitch ?? 5.6;
	const size = options.cell ?? 4.4;
	const showMonthLabels = options.showMonthLabels !== false;
	const showWeekdayLabels = options.showWeekdayLabels !== false;
	const left = showWeekdayLabels ? 24 : 6;
	const top = showMonthLabels ? 12 : 4;
	const labels: HeatLabelModel[] = [];
	if (showMonthLabels) {
		let lastX = Number.NEGATIVE_INFINITY;
		for (const month of grid.months) {
			const x = left + month.week * pitch;
			if (x - lastX < 18) continue;
			labels.push({ x, y: 8, text: month.label, anchor: "start", fontSize: 7.5 });
			lastX = x;
		}
	}
	if (showWeekdayLabels) {
		const names = weekdayLabels(options.weekStart ?? 1);
		for (const row of options.weekStart === 0 ? [1, 3, 5] : [0, 2, 4]) {
			labels.push({ x: left - 4, y: top + row * pitch + size - 0.4, text: names[row], anchor: "end", fontSize: 7.5 });
		}
	}
	const cells: HeatCellModel[] = grid.cells.map((cell) => ({
		key: cell.date,
		row: cell.weekday,
		col: cell.week,
		x: left + cell.week * pitch,
		y: top + cell.weekday * pitch,
		width: size,
		height: size,
		rx: 1.1,
		value: cell.value,
		title: cell.date,
	}));
	return {
		width: left + Math.max(1, grid.weekCount) * pitch + 6,
		height: top + 7 * pitch + 4,
		cells,
		labels,
		rowCount: 7,
		colCount: Math.max(1, grid.weekCount),
	};
}

/** 月度面板热力布局：周为行、周几为列，顶部周几标签，格内可带日期号。 */
export function monthHeatLayout(
	grid: MonthGrid,
	options: { weekStart?: 0 | 1; showWeekdays?: boolean; width?: number; cellHeight?: number; gap?: number } = {},
): HeatLayoutModel {
	const width = options.width ?? 320;
	const cellHeight = options.cellHeight ?? 23;
	const gap = options.gap ?? 2;
	const showWeekdays = options.showWeekdays !== false;
	const left = showWeekdays ? 24 : 6;
	const right = 6;
	const top = showWeekdays ? 16 : 4;
	const cellWidth = (width - left - right) / 7;
	const names = weekdayLabels(options.weekStart ?? 1);
	const labels: HeatLabelModel[] = [];
	if (showWeekdays) {
		names.forEach((name, index) => {
			labels.push({ x: left + index * cellWidth + cellWidth / 2, y: 10, text: name, anchor: "middle", fontSize: 8 });
		});
	}
	const cells: HeatCellModel[] = grid.cells.map((cell) => ({
		key: cell.date,
		row: cell.week,
		col: cell.weekday,
		x: left + cell.weekday * cellWidth + gap / 2,
		y: top + cell.week * cellHeight + gap / 2,
		width: cellWidth - gap,
		height: cellHeight - gap,
		rx: 3,
		value: cell.value,
		title: `${cell.date} 周${names[cell.weekday]}`,
		label: String(cell.day),
	}));
	return {
		width,
		height: top + grid.weekCount * cellHeight + 4,
		cells,
		labels,
		rowCount: Math.max(1, grid.weekCount),
		colCount: 7,
	};
}

/** 折线路径：straight 折线或 Catmull-Rom 平滑曲线（三次贝塞尔）。 */
export function linePath(points: Array<[number, number]>, smooth = false): string {
	if (!points.length) return "";
	const fmt = (value: number) => value.toFixed(2);
	if (!smooth || points.length < 3) {
		return points.map(([x, y], index) => `${index === 0 ? "M" : "L"} ${fmt(x)} ${fmt(y)}`).join(" ");
	}
	const at = (index: number) => points[Math.max(0, Math.min(points.length - 1, index))] as [number, number];
	let path = `M ${fmt(points[0][0])} ${fmt(points[0][1])}`;
	for (let index = 0; index < points.length - 1; index += 1) {
		const previous = at(index - 1);
		const current = at(index);
		const next = at(index + 1);
		const after = at(index + 2);
		const c1x = current[0] + (next[0] - previous[0]) / 6;
		const c1y = current[1] + (next[1] - previous[1]) / 6;
		const c2x = next[0] - (after[0] - current[0]) / 6;
		const c2y = next[1] - (after[1] - current[1]) / 6;
		path += ` C ${fmt(c1x)} ${fmt(c1y)}, ${fmt(c2x)} ${fmt(c2y)}, ${fmt(next[0])} ${fmt(next[1])}`;
	}
	return path;
}
