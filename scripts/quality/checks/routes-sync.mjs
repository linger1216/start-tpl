// 路由树同步：web/src/routes 下每个路由文件都应登记在 web/src/routeTree.gen.ts 中。
// 不直接比对生成器全文（TanStack 生成器输出顺序不稳定），只校验路由路径是否已生成。

import { readdir, readFile } from "node:fs/promises";
import path from "node:path";

const SKIP_DIRS = new Set(["node_modules", ".git"]);

async function walkRouteFiles(dir, result = []) {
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
				await walkRouteFiles(fullPath, result);
			}
		} else if (
			entry.isFile() &&
			entry.name.endsWith(".tsx") &&
			entry.name !== "__root.tsx" &&
			entry.name !== "route.tsx"
		) {
			result.push(fullPath);
		}
	}
	return result;
}

function routePathOf(fileRel) {
	const withoutExt = fileRel.replace(/\.tsx$/, "");
	const segments = withoutExt
		.split("/")
		.filter((segment) => !(segment.startsWith("(") && segment.endsWith(")")))
		.flatMap((segment) => segment.split("."))
		.filter((segment) => segment !== "index");
	if (segments.length === 0) {
		return "/";
	}
	return `/${segments.join("/")}`;
}

export async function run({ root }) {
	const routeTreePath = path.join(root, "web", "src", "routeTree.gen.ts");
	let routeTree;
	try {
		routeTree = await readFile(routeTreePath, "utf8");
	} catch {
		return { status: "failed", reason: "缺少 web/src/routeTree.gen.ts", evidence: "", metrics: null };
	}
	const routesDir = path.join(root, "web", "src", "routes");
	const files = await walkRouteFiles(routesDir);
	const missing = [];
	const checked = [];
	for (const fullPath of files) {
		const fileRel = path.relative(routesDir, fullPath).split(path.sep).join("/");
		const routePath = routePathOf(fileRel);
		checked.push(routePath);
		if (!routeTree.includes(`'${routePath}'`) && !routeTree.includes(`"${routePath}"`)) {
			missing.push(`${fileRel} → ${routePath}`);
		}
	}
	const metrics = { routes: files.length, missing: missing.length };
	if (missing.length === 0) {
		return {
			status: "passed",
			reason: `${files.length} 个路由文件均已登记到 routeTree.gen.ts`,
			evidence: `检查路由: ${checked.sort().join(", ")}`,
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `${missing.length} 个路由文件未生成到 routeTree.gen.ts`,
		evidence: [
			"未登记路由:",
			...missing.map((item) => `- ${item}`),
			"修复：运行 pnpm generate-routes 并提交生成物",
		].join("\n"),
		metrics,
	};
}
