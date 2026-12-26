import assert from "node:assert/strict";
import test from "node:test";
import { recordIdFromMenuDetailPath } from "./menu-detail-path.ts";

test("从参数化菜单路径取出记录 id", () => {
	assert.equal(recordIdFromMenuDetailPath("/data/raw/SRC-260920-153045"), "SRC-260920-153045");
	assert.equal(recordIdFromMenuDetailPath("/data/raw/"), null);
	assert.equal(recordIdFromMenuDetailPath("/data/raw"), null);
	assert.equal(recordIdFromMenuDetailPath("/settings/users"), null);
	assert.equal(recordIdFromMenuDetailPath(""), null);
	assert.equal(recordIdFromMenuDetailPath(null), null);
	assert.equal(recordIdFromMenuDetailPath(undefined), null);
});
