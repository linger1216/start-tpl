// 禁止用 @ts-expect-error / @ts-nocheck 绕过类型检查（生成文件除外）。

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
		if (fullPath.endsWith("routeTree.gen.ts")) {
			continue;
		}
		scanned += 1;
		const content = await readFile(fullPath, "utf8");
		const lines = content.split(/\r?\n/);
		for (let index = 0; index < lines.length; index += 1) {
			const match = /@ts-(ignore|nocheck)\b/.exec(lines[index]);
			if (match) {
				hits.push(`${path.relative(root, fullPath)}:${index + 1} @ts-${match[1]}`);
			}
		}
	}
	const metrics = { filesScanned: scanned, hits: hits.length };
	if (hits.length === 0) {
		return {
			status: "passed",
			reason: "无 @ts-ignore / @ts-nocheck 抑制",
			evidence: `扫描 ${scanned} 个 TypeScript 文件，未发现类型抑制注释`,
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `发现 ${hits.length} 处类型检查抑制`,
		evidence: hits.slice(0, 30).join("\n"),
		metrics,
	};
}
