import assert from "node:assert/strict";
import test from "node:test";
import {
	ALL_LUCIDE_ICONS,
	ICON_KEYS,
	ICON_NAMES,
	iconToLabel,
	PINNED_ICONS,
	resolveLucideIconKey,
	toKebabCase,
} from "./icons-list.ts";

test("图标名兼容 PascalCase、kebab-case 与旧别名", () => {
	assert.equal(resolveLucideIconKey("LayoutDashboard"), "LayoutDashboard");
	assert.equal(resolveLucideIconKey("map-pin"), "MapPin");
	assert.equal(resolveLucideIconKey(" bar-chart-3 "), "BarChart3");
	assert.equal(resolveLucideIconKey("dashboard"), "LayoutDashboard");
	assert.equal(resolveLucideIconKey("poi"), "MapPin");
	assert.equal(resolveLucideIconKey("community"), "Building2");
	assert.equal(resolveLucideIconKey("bar-chart"), "BarChart3");
	assert.equal(resolveLucideIconKey("not-an-icon"), null);
	assert.equal(resolveLucideIconKey(null), null);
	assert.equal(resolveLucideIconKey("  "), null);
});

test("图标清单、Pascal 集合与固定常用项保持一致", () => {
	assert.equal(ICON_KEYS.size, ICON_NAMES.length);
	assert.equal(ALL_LUCIDE_ICONS.length, ICON_KEYS.size);
	assert.deepEqual(ALL_LUCIDE_ICONS, [...ICON_KEYS].sort());
	assert.ok(PINNED_ICONS.every((name) => ICON_KEYS.has(name)));
	assert.ok(ICON_NAMES.includes("map-pin"));
});

test("Pascal 名转 kebab 与友好搜索标签", () => {
	assert.equal(toKebabCase("LayoutDashboard"), "layout-dashboard");
	assert.equal(toKebabCase("MapPin"), "map-pin");
	assert.equal(toKebabCase("FileText"), "file-text");
	assert.equal(toKebabCase("UsersRound"), "users-round");
	assert.equal(iconToLabel("LayoutDashboard"), "layout dashboard");
	assert.equal(iconToLabel("FileText"), "file text");
});
