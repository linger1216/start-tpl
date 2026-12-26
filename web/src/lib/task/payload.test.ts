import assert from "node:assert/strict";
import test from "node:test";
import { blankBlock, isInternalUrl, linkTargetOf, usableLinkUrl } from "./payload.ts";

test("链接可用性排除协议相对地址与脚本协议", () => {
	assert.equal(usableLinkUrl(" https://example.com/a "), true);
	assert.equal(usableLinkUrl("http://example.com/a"), true);
	assert.equal(usableLinkUrl("/settings/users"), true);
	assert.equal(usableLinkUrl("//evil.example/a"), false);
	assert.equal(usableLinkUrl("javascript:alert(1)"), false);
	assert.equal(usableLinkUrl("ftp://example.com/a"), false);
	assert.equal(usableLinkUrl(""), false);
	assert.equal(usableLinkUrl("   "), false);
});

test("站内链接判定识别相对路径并排除协议相对地址", () => {
	assert.equal(isInternalUrl("/settings/users"), true);
	assert.equal(isInternalUrl("//evil.example/a"), false);
	assert.equal(isInternalUrl("https://example.com/a"), false);
	assert.equal(isInternalUrl("not a url"), false);
});

test("同源判定依赖当前页面 host 并给站内/站外标签", () => {
	const previous = (globalThis as unknown as { window?: unknown }).window;
	(globalThis as unknown as { window: { location: { host: string } } }).window = {
		location: { host: "localhost:3000" },
	};
	try {
		assert.equal(isInternalUrl("http://localhost:3000/x"), true);
		assert.equal(isInternalUrl("http://localhost:3001/x"), false);
		assert.equal(isInternalUrl("https://example.com/x"), false);
		assert.deepEqual(linkTargetOf("/x"), { internal: true, label: "站内" });
		assert.deepEqual(linkTargetOf("https://example.com/x"), { internal: false, label: "站外" });
	} finally {
		if (previous === undefined) Reflect.deleteProperty(globalThis, "window");
		else (globalThis as unknown as { window?: unknown }).window = previous;
	}
});

test("空白链接块带链接类型", () => {
	assert.deepEqual(blankBlock(), { kind: "link", url: "" });
});
