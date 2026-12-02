import assert from "node:assert/strict";
import { test } from "node:test";
import { guestMayView } from "../web/src/lib/share-access.ts";

test("有效访客可访问所有页面,包括系统设置", () => {
	assert.equal(guestMayView(["/demo"], "/demo/grid"), true);
	assert.equal(guestMayView(["/demo-grid"], "/demo/grid"), true);
	assert.equal(guestMayView(["/demo"], "/settings/users"), true);
});
