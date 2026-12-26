// 前端代码卫生：web/src 生产代码不允许遗留 console.log / debugger。

import { readdir, readFile } from "node:fs/promises";
import path from "node:path";

const SKIP_DIRS = new Set(["node_modules", ".git", "dist"]);

async function walkTsFiles(dir, result = []) {
	let entries;
	try {
		entries = await readdir(dir, { withFileTypes: true });
	} catch {
		return result;
	}
	for (const entry of entries) {
		const fullPath = path.join(dir, entry.name);
		if (entry.isDirectory()) {
			if (!SKIP_DIRS.has(entry.name)) {
				await walkTsFiles(fullPath, result);
			}
		} else if (entry.isFile() && /\.tsx?$/.test(entry.name)) {
			result.push(fullPath);
		}
	}
	return result;
}

export async function run({ root }) {
	const files = await walkTsFiles(path.join(root, "web", "src"));
	const hits = [];
	let scanned = 0;
	for (const fullPath of files) {
		if (/\.test\.tsx?$/.test(fullPath) || fullPath.endsWith("routeTree.gen.ts")) {
			continue;
		}
		scanned += 1;
		const content = await readFile(fullPath, "utf8");
		const lines = content.split(/\r?\n/);
		for (let index = 0; index < lines.length; index += 1) {
			const line = lines[index];
			if (/console\.log\s*\(/.test(line)) {
				hits.push(`${path.relative(root, fullPath)}:${index + 1} console.log`);
			}
			if (/\bdebugger\b/.test(line)) {
				hits.push(`${path.relative(root, fullPath)}:${index + 1} debugger`);
			}
		}
	}
	const metrics = { filesScanned: scanned, hits: hits.length };
	if (hits.length === 0) {
		return {
			status: "passed",
			reason: "生产代码无 console.log / debugger",
			evidence: `扫描 ${scanned} 个前端源码文件，未发现 console.log / debugger`,
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `发现 ${hits.length} 处 console.log / debugger`,
		evidence: hits.slice(0, 30).join("\n"),
		metrics,
	};
}
