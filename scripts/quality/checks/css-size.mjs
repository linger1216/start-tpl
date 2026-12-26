// 首屏 CSS 体积：解析构建产物 index.html 直接加载的样式表体积。

import { readFile } from "node:fs/promises";
import path from "node:path";
import { gzipSync } from "node:zlib";

const MAX_TOTAL_BYTES = 250 * 1024;

function formatKb(bytes) {
	return `${(bytes / 1024).toFixed(1)} KB`;
}

export async function run({ root }) {
	const distDir = path.join(root, "web", "dist");
	let html;
	try {
		html = await readFile(path.join(distDir, "index.html"), "utf8");
	} catch {
		return {
			status: "unverified",
			reason: "未找到 web/dist/index.html（先运行 cq-build 或 pnpm build）",
			evidence: "",
			metrics: null,
		};
	}
	const cssNames = [...new Set([...html.matchAll(/["']\/assets\/([^"']+\.css)["']/g)].map((match) => match[1]))].sort();
	if (cssNames.length === 0) {
		return { status: "unverified", reason: "index.html 中没有找到首屏 CSS", evidence: "", metrics: null };
	}
	let totalRaw = 0;
	let totalGzip = 0;
	const files = [];
	for (const name of cssNames) {
		let content;
		try {
			content = await readFile(path.join(distDir, "assets", name));
		} catch {
			return { status: "failed", reason: `index.html 引用了不存在的 CSS: ${name}`, evidence: "", metrics: null };
		}
		const size = content.length;
		const gzipSize = gzipSync(content).length;
		totalRaw += size;
		totalGzip += gzipSize;
		files.push({ name, size, gzipSize });
	}
	files.sort((a, b) => b.size - a.size);
	const metrics = { files: files.length, totalRawBytes: totalRaw, totalGzipBytes: totalGzip };
	const evidence = [
		`首屏 CSS 文件数: ${files.length}`,
		`首屏 CSS 总体积: ${formatKb(totalRaw)} (gzip ${formatKb(totalGzip)})`,
		...files.slice(0, 5).map((file) => `- ${file.name}: ${formatKb(file.size)} (gzip ${formatKb(file.gzipSize)})`),
	].join("\n");
	if (totalRaw > MAX_TOTAL_BYTES) {
		return {
			status: "failed",
			reason: `首屏 CSS 体积超标：${formatKb(totalRaw)}（上限 250 KB）`,
			evidence,
			metrics,
		};
	}
	return {
		status: "passed",
		reason: `首屏 CSS ${formatKb(totalRaw)} (gzip ${formatKb(totalGzip)})`,
		evidence,
		metrics,
	};
}
