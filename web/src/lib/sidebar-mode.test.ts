import assert from "node:assert/strict";
import test from "node:test";
import { parseSidebarCollapseMode, SIDEBAR_COLLAPSE_MODE_DEFAULT, SIDEBAR_MODE_CONFIG_KEY } from "./sidebar-mode.ts";

test("折叠模式解析容错回落默认 rail", () => {
	assert.equal(parseSidebarCollapseMode("rail"), "rail");
	assert.equal(parseSidebarCollapseMode("hidden"), "hidden");
	for (const bad of [null, undefined, "", "ra il", "HIDDEN", "full"]) {
		assert.equal(parseSidebarCollapseMode(bad), "rail", String(bad));
	}
	assert.equal(SIDEBAR_COLLAPSE_MODE_DEFAULT, "rail");
	assert.equal(SIDEBAR_MODE_CONFIG_KEY, "ui.sidebar.collapsed_mode");
});
