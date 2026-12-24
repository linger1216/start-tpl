import assert from "node:assert/strict";
import test from "node:test";
import {
	formatLocalDate,
	formatLocalDateTime,
	formatLocalMinute,
	isValidIsoDateTime,
	localDateEndIso,
	localDateToIso,
	parseLocalDateText,
	parseLocalDateTime,
	toLocalMinuteInput,
} from "./time.ts";

// 回归:datetime-local 的值进出都必须走本地时区,
// 防止再次出现「回填比实际早 8 小时」的 UTC 偏移。
test("datetime 填报值往返保留时分", () => {
	const stored = parseLocalDateTime("2026-01-01T10:30");
	assert.equal(formatLocalMinute(stored), "2026-01-01 10:30");
	assert.equal(toLocalMinuteInput(stored), "2026-01-01T10:30");
	assert.equal(parseLocalDateTime("2026-01-01 10:30"), stored);
});

test("本地格式化函数处理空值、非法值与有效值", () => {
	for (const empty of [null, undefined, "", "not-a-date"]) {
		assert.equal(formatLocalDateTime(empty), "");
		assert.equal(formatLocalMinute(empty), "");
		assert.equal(formatLocalDate(empty), "");
		assert.equal(toLocalMinuteInput(empty), "");
	}
	const date = new Date(2026, 0, 2, 3, 4, 5);
	assert.equal(formatLocalDateTime(date), "2026-01-02 03:04:05");
	assert.equal(formatLocalMinute(date), "2026-01-02 03:04");
	assert.equal(formatLocalDate(date), "2026-01-02");
	assert.equal(toLocalMinuteInput(date), "2026-01-02T03:04");
	assert.equal(formatLocalDateTime(date.getTime()), "2026-01-02 03:04:05");
});

test("本地日期转 ISO 上下界", () => {
	assert.equal(localDateToIso(""), null);
	assert.equal(localDateToIso("2026-13-40"), null);
	assert.equal(localDateEndIso(null), null);
	const start = localDateToIso("2026-01-02");
	const end = localDateEndIso("2026-01-02");
	assert.ok(start && end);
	assert.equal(Number(new Date(end)) - Number(new Date(start)), 86_400_000 - 1);
});

test("带时区 ISO 校验拦截进位与非法分量", () => {
	assert.equal(isValidIsoDateTime("2026-01-02T03:04:05Z"), true);
	assert.equal(isValidIsoDateTime("2026-01-02T03:04:05.123456789+08:00"), true);
	assert.equal(isValidIsoDateTime("2026-01-02T03:04+08:00"), true);
	for (const bad of [
		"not-iso",
		"0000-01-01T00:00:00Z",
		"2026-13-01T00:00:00Z",
		"2026-01-32T00:00:00Z",
		"2026-02-30T00:00:00Z",
		"2026-01-01T24:00:00Z",
		"2026-01-01T00:60:00Z",
		"2026-01-01T00:00:60Z",
		"2026-01-01T00:00:00+24:00",
		"2026-01-01T00:00:00+08:60",
	]) {
		assert.equal(isValidIsoDateTime(bad), false, bad);
	}
});

test("parseLocalDateTime 处理空值、Excel 序列号、本地文本与 ISO", () => {
	assert.equal(parseLocalDateTime(null), null);
	assert.equal(parseLocalDateTime(undefined), null);
	assert.equal(parseLocalDateTime(""), null);
	assert.equal(parseLocalDateTime(0), null);
	assert.equal(parseLocalDateTime(-1), null);
	assert.equal(parseLocalDateTime(2_958_466), null);
	const serial = parseLocalDateTime(46024.5);
	assert.ok(serial);
	assert.equal(parseLocalDateTime("2026/1/2 3:04:05"), parseLocalDateTime("2026-01-02T03:04:05"));
	assert.equal(parseLocalDateTime("2026-01-02T03:04:05Z"), "2026-01-02T03:04:05Z");
	assert.equal(parseLocalDateTime("2026-01-02 03:04:05"), parseLocalDateTime("2026-01-02T03:04:05"));
	for (const bad of [
		"garbage",
		"2026-13-01 00:00",
		"2026-01-32 00:00",
		"2026-01-01 24:00",
		"2026-01-01 00:60",
		"2026-01-01 00:00:60",
		"2026-02-31 00:00",
		"2026-01-01T24:00:00Z",
	]) {
		assert.equal(parseLocalDateTime(bad), null, bad);
	}
});

test("parseLocalDateText 处理空值、Excel 序列号、非法日期与有效日期", () => {
	for (const empty of [null, undefined, "", "bad", "2026-13-01", "2026-01-32", "2026-02-31"]) {
		assert.equal(parseLocalDateText(empty), null, String(empty));
	}
	assert.equal(parseLocalDateText(0), null);
	assert.equal(parseLocalDateText(-5), null);
	assert.equal(parseLocalDateText(2_958_466), null);
	assert.equal(parseLocalDateText(46024), "2026-01-02");
	assert.equal(parseLocalDateText("2026/1/2"), "2026-01-02");
	assert.equal(parseLocalDateText("2026-01-02"), "2026-01-02");
});
