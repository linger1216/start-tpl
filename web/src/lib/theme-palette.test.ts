import assert from "node:assert/strict";
import test from "node:test";
import { readThemePalette, withAlpha } from "./theme-palette.ts";

test("颜色透明度支持十六进制与 rgb/rgba", () => {
	assert.equal(withAlpha("#ff8040", 0.5), "rgba(255, 128, 64, 0.5)");
	assert.equal(withAlpha("#000000", 1), "rgba(0, 0, 0, 1)");
	assert.equal(withAlpha("rgb(1, 2, 3)", 0.2), "rgba(1, 2, 3, 0.2)");
	assert.equal(withAlpha("rgba(1,2,3,0.8)", 0.3), "rgba(1, 2, 3, 0.3)");
	assert.equal(withAlpha("var(--hue-sky)", 0.5), "color-mix(in oklab, var(--hue-sky) 50%, transparent)");
});

test("无 document 环境读取主题回落固定色板", () => {
	const palette = readThemePalette();
	assert.equal(palette.text, "#f6f7f9");
	assert.equal(palette.ink, "#17191e");
	assert.deepEqual(Object.keys(palette).sort(), [
		"amber",
		"blue",
		"emerald",
		"ink",
		"orange",
		"rose",
		"sky",
		"teal",
		"text",
		"violet",
	]);
});
