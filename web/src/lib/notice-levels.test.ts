import assert from "node:assert/strict";
import test from "node:test";
import { NOTICE_LEVEL_VALUES, NOTICE_LEVELS, noticeLevelOf } from "./notice-levels.ts";

test("通知级别清单顺序与取值唯一", () => {
	assert.deepEqual(NOTICE_LEVEL_VALUES, ["info", "success", "warn", "danger"]);
	assert.deepEqual(
		NOTICE_LEVELS.map((level) => level.shortLabel),
		["通知", "成功", "提醒", "告警"],
	);
});

test("未知或空级别回落到 info", () => {
	assert.equal(noticeLevelOf("warn").shortLabel, "提醒");
	assert.equal(noticeLevelOf("success").label, "成功 —— 完成了什么");
	assert.equal(noticeLevelOf("retired").value, "info");
	assert.equal(noticeLevelOf(null).value, "info");
	assert.equal(noticeLevelOf(undefined).value, "info");
});
