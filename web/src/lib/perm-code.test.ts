import assert from "node:assert/strict";
import test from "node:test";
import { isPermPattern, pagePermOf, permMatches } from "./perm-code.ts";

test("权限模式识别整段通配", () => {
	assert.equal(isPermPattern("sys:role:*"), true);
	assert.equal(isPermPattern("*:*:*"), true);
	assert.equal(isPermPattern("sys:role:edit"), false);
});

test("权限逐段匹配且段数必须一致", () => {
	assert.equal(permMatches("sys:role:*", "sys:role:edit"), true);
	assert.equal(permMatches("sys:role:edit", "sys:role:edit"), true);
	assert.equal(permMatches("sys:role:*", "sys:dept:edit"), false);
	assert.equal(permMatches("sys:role", "sys:role:edit"), false);
	assert.equal(permMatches("*:*:*", "a:b:c"), true);
	assert.equal(permMatches("sys:*:edit", "sys:role:view"), false);
});

test("菜单路径折成三段权限码", () => {
	assert.equal(pagePermOf("/settings/logs"), "page:settings_logs:view");
	assert.equal(pagePermOf("/"), "page:root:view");
	assert.equal(pagePermOf("/data/Raw"), "page:data_raw:view");
	assert.equal(pagePermOf("/a-b/c"), "page:a_b_c:view");
	assert.equal(pagePermOf("/settings/logs/"), "page:settings_logs:view");
	assert.equal(pagePermOf("/a-b/c//"), "page:a_b_c:view");
});
