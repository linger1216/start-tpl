// 首屏 JS 体积：解析构建产物 index.html 直接加载与 modulepreload 的 JS 体积。
// 懒加载的异步 chunk（地图、PDF、表格预览等）只记录不参与判定。

import { readdir, readFile, stat } from "node:fs/promises";
import path from "node:path";
import { gzipSync } from "node:zlib";

const MAX_TOTAL_BYTES = 2 * 1024 * 1024;
const MAX_SINGLE_BYTES = 1 * 1024 * 1024;

function formatKb(bytes) {
	return `${(bytes / 1024).toFixed(1)} KB`;
}

export async function run({ root }) {
	const distDir = path.join(root, "web", "dist");
	const assetsDir = path.join(distDir, "assets");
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

	const initialNames = [
		...new Set([...html.matchAll(/["']\/assets\/([^"']+\.js)["']/g)].map((match) => match[1])),
	].sort();
	if (initialNames.length === 0) {
		return { status: "unverified", reason: "index.html 中没有找到入口 JS", evidence: "", metrics: null };
	}

	let totalRaw = 0;
	let totalGzip = 0;
	const files = [];
	for (const name of initialNames) {
		const fullPath = path.join(assetsDir, name);
		let content;
		try {
			content = await readFile(fullPath);
		} catch {
			return {
				status: "failed",
				reason: `index.html 引用了不存在的 JS: ${name}`,
				evidence: "",
				metrics: null,
			};
		}
		const size = content.length;
		const gzipSize = gzipSync(content).length;
		totalRaw += size;
		totalGzip += gzipSize;
		files.push({ name, size, gzipSize });
	}
	files.sort((a, b) => b.size - a.size);
	const largest = files[0];

	let allJsTotalBytes = 0;
	try {
		const entries = await readdir(assetsDir, { withFileTypes: true });
		for (const entry of entries.filter((e) => e.isFile() && e.name.endsWith(".js"))) {
			const info = await stat(path.join(assetsDir, entry.name));
			allJsTotalBytes += info.size;
		}
	} catch {
		// 记录性指标，读取失败不影响判定
	}

	const metrics = {
		initialFiles: files.length,
		totalRawBytes: totalRaw,
		totalGzipBytes: totalGzip,
		largestFile: largest.name,
		largestBytes: largest.size,
		allJsTotalBytes,
	};

	const evidence = [
		`首屏 JS 文件数: ${files.length}`,
		`首屏总体积: ${formatKb(totalRaw)} (gzip ${formatKb(totalGzip)})`,
		`最大首屏文件: ${largest.name} ${formatKb(largest.size)} (gzip ${formatKb(largest.gzipSize)})`,
		"首屏 Top 5:",
		...files.slice(0, 5).map((file) => `- ${file.name}: ${formatKb(file.size)} (gzip ${formatKb(file.gzipSize)})`),
		`全部 JS（含异步 chunk）合计: ${formatKb(allJsTotalBytes)}（仅记录，不参与判定）`,
	].join("\n");

	if (totalRaw > MAX_TOTAL_BYTES || largest.size > MAX_SINGLE_BYTES) {
		return {
			status: "failed",
			reason: `首屏 JS 体积超标：总计 ${formatKb(totalRaw)}（上限 2 MB），单文件最大 ${formatKb(largest.size)}（上限 1 MB）`,
			evidence,
			metrics,
		};
	}
	return {
		status: "passed",
		reason: `首屏 JS 总计 ${formatKb(totalRaw)}，单文件最大 ${formatKb(largest.size)}`,
		evidence,
		metrics,
	};
}
