import assert from "node:assert/strict";
import test from "node:test";
import { asMenuType, MENU_TYPE, MENU_TYPE_META, MENU_TYPES } from "./menu-spec.ts";

test("菜单类型码容错收敛到菜单", () => {
	assert.equal(MENU_TYPE.DIR, 1);
	assert.equal(MENU_TYPE.MENU, 2);
	assert.equal(MENU_TYPE.BUTTON, 3);
	assert.equal(asMenuType(1), 1);
	assert.equal(asMenuType("1"), 1);
	assert.equal(asMenuType(2), 2);
	assert.equal(asMenuType("3"), 3);
	for (const bad of [0, 4, "bad", null, undefined, ""]) {
		assert.equal(asMenuType(bad), MENU_TYPE.MENU, String(bad));
	}
});

test("菜单类型元信息覆盖三种类型", () => {
	assert.deepEqual([...MENU_TYPES], [MENU_TYPE.DIR, MENU_TYPE.MENU, MENU_TYPE.BUTTON]);
	for (const type of MENU_TYPES) {
		assert.ok(MENU_TYPE_META[type].label.length > 0);
		assert.ok(MENU_TYPE_META[type].hint.length > 0);
	}
	assert.equal(MENU_TYPE_META[MENU_TYPE.BUTTON].label, "按钮");
});
