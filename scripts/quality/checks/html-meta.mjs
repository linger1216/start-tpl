// 页面基础元信息：lang / charset / viewport / title 必须存在。

import { readFile } from "node:fs/promises";
import path from "node:path";

export async function run({ root }) {
	let html;
	try {
		html = await readFile(path.join(root, "web", "index.html"), "utf8");
	} catch (error) {
		return { status: "failed", reason: `读取 web/index.html 失败: ${error.message}`, evidence: "", metrics: null };
	}
	const checks = [
		{ key: "lang", ok: /<html[^>]*\blang=["'][^"']+["']/i.test(html) },
		{ key: "charset", ok: /<meta[^>]*\bcharset=/i.test(html) },
		{ key: "viewport", ok: /<meta[^>]*name=["']viewport["'][^>]*width=device-width/i.test(html) },
		{ key: "title", ok: /<title>\s*[^<\s][^<]*<\/title>/i.test(html) },
	];
	const missing = checks.filter((item) => !item.ok).map((item) => item.key);
	const metrics = { checks: checks.length, missing: missing.length };
	if (missing.length === 0) {
		return {
			status: "passed",
			reason: "HTML 基础元信息齐全（lang / charset / viewport / title）",
			evidence: checks.map((item) => `${item.key}: 存在`).join("\n"),
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `web/index.html 缺少: ${missing.join(", ")}`,
		evidence: checks.map((item) => `${item.key}: ${item.ok ? "存在" : "缺失"}`).join("\n"),
		metrics,
	};
}
