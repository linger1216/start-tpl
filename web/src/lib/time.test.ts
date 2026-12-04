import assert from "node:assert/strict";
import test from "node:test";
import { formatLocalMinute, parseLocalDateTime, toLocalMinuteInput } from "./time.ts";

// 回归:datetime-local 的值进出都必须走本地时区,
// 防止再次出现「回填比实际早 8 小时」的 UTC 偏移。
test("datetime 填报值往返保留时分", () => {
	const stored = parseLocalDateTime("2026-01-01T10:30");
	assert.equal(formatLocalMinute(stored), "2026-01-01 10:30");
	assert.equal(toLocalMinuteInput(stored), "2026-01-01T10:30");
	assert.equal(parseLocalDateTime("2026-01-01 10:30"), stored);
});
