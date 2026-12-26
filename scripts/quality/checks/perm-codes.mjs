// 权限码声明检查：代码里使用的 sys:/page: 权限码必须在 sys_menu 种子（或页面路径推导）中声明。
// 存量未声明项登记在 quality/baseline/perm-codes.json，只允许减少不允许新增。

import { readdir, readFile } from "node:fs/promises";
import path from "node:path";

const SKIP_DIRS = new Set(["node_modules", ".git", "dist"]);

async function walkFiles(dir, predicate, result = []) {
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
				await walkFiles(fullPath, predicate, result);
			}
		} else if (entry.isFile() && predicate(entry.name)) {
			result.push(fullPath);
		}
	}
	return result;
}

function pagePermission(pathname) {
	let key = pathname
		.toLowerCase()
		.replace(/^\/+/, "")
		.replace(/[^a-z0-9]+/g, "_");
	if (!key) {
		key = "root";
	}
	return `page:${key}:view`;
}

async function loadAvailableCodes(root) {
	const available = new Set();
	const migrationsDir = path.join(root, "server", "migrations", "mysql");
	const files = (await readdir(migrationsDir)).filter((name) => name.endsWith(".sql")).sort();
	for (const name of files) {
		const sql = await readFile(path.join(migrationsDir, name), "utf8");
		for (const block of sql.matchAll(/insert\s+(?:ignore\s+)?into\s+`?sys_menu`?[\s\S]*?;/gi)) {
			const statement = block[0];
			for (const match of statement.matchAll(/'(sys:[a-z0-9_:*]+)'/g)) {
				available.add(match[1]);
			}
			for (const match of statement.matchAll(/'\/([A-Za-z0-9\-_/.[\]]*)'/g)) {
				available.add(pagePermission(`/${match[1]}`));
			}
		}
	}
	return available;
}

async function loadUsedCodes(root) {
	const used = new Map();
	const add = (code, source) => {
		const list = used.get(code) ?? [];
		if (!list.includes(source)) {
			list.push(source);
		}
		used.set(code, list);
	};
	const webFiles = await walkFiles(path.join(root, "web", "src"), (name) => /\.tsx?$/.test(name));
	for (const fullPath of webFiles) {
		const content = await readFile(fullPath, "utf8");
		for (const match of content.matchAll(/useHasPerm\(\s*["']([^"']+)["']\s*\)/g)) {
			add(match[1], path.relative(root, fullPath).split(path.sep).join("/"));
		}
	}
	const controllerFiles = await walkFiles(
		path.join(root, "server", "internal", "controller"),
		(name) => name.endsWith(".go") && !name.endsWith("_test.go"),
	);
	for (const fullPath of controllerFiles) {
		const content = await readFile(fullPath, "utf8");
		for (const call of content.matchAll(/guard\.Require\(([\s\S]*?)\)/g)) {
			for (const quoted of call[1].matchAll(/"([^"]+)"/g)) {
				const code = quoted[1];
				if (/^(?:sys|page):[a-z0-9_*]+:[a-z0-9_*]+$/.test(code)) {
					add(code, path.relative(root, fullPath).split(path.sep).join("/"));
				}
			}
		}
	}
	return used;
}

async function loadBaseline(root) {
	try {
		const data = JSON.parse(await readFile(path.join(root, "quality", "baseline", "perm-codes.json"), "utf8"));
		const accepted = Array.isArray(data.accepted) ? data.accepted : [];
		const codes = new Set();
		for (const entry of accepted) {
			const code = typeof entry === "string" ? entry : String(entry?.code ?? "");
			if (code) {
				codes.add(code);
			}
		}
		return codes;
	} catch {
		return new Set();
	}
}

export async function run({ root }) {
	const [available, used, baseline] = await Promise.all([
		loadAvailableCodes(root),
		loadUsedCodes(root),
		loadBaseline(root),
	]);
	const missing = [...used.keys()].filter((code) => !available.has(code)).sort();
	const fresh = missing.filter((code) => !baseline.has(code));
	const stale = [...baseline].filter((code) => !missing.includes(code));
	const metrics = {
		available: available.size,
		used: used.size,
		missing: missing.length,
		freshMissing: fresh.length,
		baselineAccepted: missing.length - fresh.length,
		staleBaseline: stale.length,
	};
	const evidenceLines = [
		`可用权限码（种子 + 页面推导）: ${available.size}；代码使用: ${used.size}`,
		...(stale.length > 0 ? [`基线中已不再缺失（可清理）: ${stale.join(", ")}`] : []),
		...(fresh.length > 0
			? ["未声明的权限码:", ...fresh.map((code) => `- ${code} ← ${(used.get(code) ?? []).slice(0, 3).join(", ")}`)]
			: []),
		`存量基线已接受: ${missing.length - fresh.length} 条`,
	];
	if (fresh.length === 0) {
		return {
			status: "passed",
			reason: `未声明权限码 = 0（存量基线接受 ${missing.length - fresh.length} 条）`,
			evidence: evidenceLines.join("\n"),
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `发现 ${fresh.length} 个未在菜单/权限种子中声明的权限码`,
		evidence: evidenceLines.join("\n"),
		metrics,
	};
}
