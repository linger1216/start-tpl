// 自动发现仓库内的全部自动化测试用例（Go 单测/集成、前端 node 单测、Playwright e2e），
// 按六大质量类别归类，供质量运行器与后端目录接口共用。
//
// ID 约定（必须与各检查脚本产出的测试结果 key 一致）：
//   Go:  go:<packageImportPath>:<TestName>     例 go:stacktpl/server/internal/library/perm:TestMatches
//   Web: web:<repoRelativeFile>:<testTitle>    例 web:web/src/lib/time.test.ts:本地日期转 ISO 上下界
//   E2E: e2e:<repoRelativeFile>:<testTitle>    例 e2e:web/e2e/ux-baseline.spec.ts:登录页...

import { readdir, readFile } from "node:fs/promises";
import path from "node:path";
import { pathToFileURL } from "node:url";

export const CATEGORY_ORDER = ["functional", "permission", "security", "performance", "code-quality", "ux"];

const SKIP_DIRS = new Set([
	"node_modules",
	".git",
	"dist",
	"test-results",
	"playwright-report",
	".pnpm-store",
	".tanstack",
]);

const JS_TEST_PATTERN = /^[ \t]*(?:test|it)\s*\(\s*(?:"([^"]+)"|'([^']+)'|`([^`]+)`)/gm;

async function walkFiles(dir, predicate, result = []) {
	let entries;
	try {
		entries = await readdir(dir, { withFileTypes: true });
	} catch {
		return result;
	}
	for (const entry of entries) {
		if (entry.name.startsWith(".") && entry.name !== ".github") {
			continue;
		}
		const fullPath = path.join(dir, entry.name);
		if (entry.isDirectory()) {
			if (SKIP_DIRS.has(entry.name)) {
				continue;
			}
			await walkFiles(fullPath, predicate, result);
		} else if (entry.isFile() && predicate(entry.name)) {
			result.push(fullPath);
		}
	}
	return result;
}

function toPosix(filePath) {
	return filePath.split(path.sep).join("/");
}

async function readGoModulePath(root) {
	try {
		const content = await readFile(path.join(root, "go.mod"), "utf8");
		const match = /^module\s+(\S+)/m.exec(content);
		return match ? match[1] : "";
	} catch {
		return "";
	}
}

function classifyGoTest(fileRel, testName) {
	const lowerFile = fileRel.toLowerCase();
	const name = testName.toLowerCase();
	if (lowerFile.includes("/library/schema/") || lowerFile.endsWith("api/v1/architecture_test.go")) {
		return "code-quality";
	}
	if (
		/\/(perm|permission|guard|role)\//.test(lowerFile) ||
		lowerFile.includes("menu_role") ||
		lowerFile.includes("datascope") ||
		lowerFile.includes("casbin") ||
		/(perm|permission|casbin|role|datascope)/.test(name)
	) {
		return "permission";
	}
	if (
		/\/(password|captcha|session|ratelimit|storage|audit|softdelete)\//.test(lowerFile) ||
		lowerFile.includes("/middleware/") ||
		/(password|captcha|session|ratelimit|storage|audit|softdelete|security)/.test(name)
	) {
		return "security";
	}
	if (/(perf|benchmark|latency|throughput)/.test(lowerFile) || /(perf|benchmark)/.test(name)) {
		return "performance";
	}
	return "functional";
}

function classifyWebTest(fileRel, title) {
	const text = `${fileRel} ${title}`.toLowerCase();
	if (/(perm|permission|role|权限)/.test(text)) {
		return "permission";
	}
	if (/(security|password|session|ratelimit|audit|安全)/.test(text)) {
		return "security";
	}
	if (/(perf|性能)/.test(text)) {
		return "performance";
	}
	if (/(diff|格式|schema|architecture)/.test(text)) {
		return "code-quality";
	}
	if (/(ux|交互|滚动|弹窗|响应式)/.test(text)) {
		return "ux";
	}
	return "functional";
}

function classifyE2eTest(fileRel) {
	const lower = fileRel.toLowerCase();
	if (lower.includes("ux-")) {
		return "ux";
	}
	if (lower.includes("quality")) {
		return "ux";
	}
	return "functional";
}

function extractGoTests(content) {
	const tests = [];
	const lines = content.split(/\r?\n/);
	let commentLines = [];
	for (const line of lines) {
		const trimmed = line.trim();
		if (trimmed.startsWith("//")) {
			commentLines.push(trimmed.replace(/^\/\/\s?/, ""));
			continue;
		}
		const match = /^func (Test[A-Za-z0-9_]+)\s*\(/.exec(line);
		if (match) {
			tests.push({ name: match[1], comment: commentLines.join(" ").trim() });
		}
		commentLines = [];
	}
	return tests;
}

function splitGoTestName(name) {
	return name
		.replace(/^Test/, "")
		.replace(/IDs/g, "Ids")
		.replace(/URLs/g, "Urls")
		.replace(/APIs/g, "Apis")
		.replace(/MySQL/g, " Mysql")
		.replace(/Postgres/g, " Postgres")
		.replace(/([a-z0-9])([A-Z])/g, "$1 $2")
		.replace(/([A-Z]+)([A-Z][a-z])/g, "$1 $2")
		.split(/[\s_]+/)
		.filter(Boolean);
}

function translateGoTestName(name, words) {
	const parts = splitGoTestName(name).map((token) => words[token.toLowerCase()] ?? token);
	let output = "";
	for (const part of parts) {
		if (!part) {
			continue;
		}
		if (!output) {
			output = part;
			continue;
		}
		if (output.endsWith(part)) {
			continue;
		}
		const hasCjk = /[\u4e00-\u9fff]/.test(output.at(-1)) || /[\u4e00-\u9fff]/.test(part[0]);
		output += hasCjk ? part : ` ${part}`;
	}
	return output.replace(/\s+/g, " ").trim();
}

function describeGoTest(test, fileRel, id, descriptors, fileTestCount) {
	const override = descriptors.tests?.[test.name] ?? descriptors.tests?.[id];
	if (override) {
		return override;
	}
	if (test.comment) {
		const cleaned = test.comment.startsWith(test.name) ? test.comment.slice(test.name.length).trim() : test.comment;
		if (cleaned) {
			return cleaned;
		}
	}
	const filePurpose = descriptors.files?.[fileRel] ?? "";
	const translated = translateGoTestName(test.name, descriptors.words ?? {});
	if (!filePurpose) {
		return translated || test.name;
	}
	if (fileTestCount <= 1 || !translated || translated === filePurpose) {
		return filePurpose;
	}
	if (translated.startsWith(filePurpose)) {
		const rest = translated.slice(filePurpose.length).replace(/^[与和及：:\s]+/, "");
		return rest ? `${filePurpose}：${rest}` : filePurpose;
	}
	return `${filePurpose}：${translated}`;
}

async function loadGoTestDescriptions(root) {
	try {
		const content = await readFile(path.join(root, "quality", "go-test-descriptions.json"), "utf8");
		const parsed = JSON.parse(content);
		return {
			files: parsed.files ?? {},
			words: parsed.words ?? {},
			tests: parsed.tests ?? {},
		};
	} catch {
		return { files: {}, words: {}, tests: {} };
	}
}

function extractJsTests(content) {
	const titles = [];
	for (const match of content.matchAll(JS_TEST_PATTERN)) {
		const title = (match[1] ?? match[2] ?? match[3] ?? "").trim();
		if (title) {
			titles.push(title);
		}
	}
	return titles;
}

/** 发现全部测试用例，按 id 排序返回。 */
export async function discoverTestInventory(root) {
	const items = [];
	const modulePath = await readGoModulePath(root);

	const descriptors = await loadGoTestDescriptions(root);
	const goFiles = await walkFiles(path.join(root, "server"), (name) => name.endsWith("_test.go"));
	for (const fullPath of goFiles) {
		const fileRel = toPosix(path.relative(root, fullPath));
		const dirRel = toPosix(path.relative(root, path.dirname(fullPath)));
		const importPath = modulePath ? `${modulePath}/${dirRel}` : dirRel;
		const content = await readFile(fullPath, "utf8");
		const tests = extractGoTests(content);
		const seenTitles = new Map();
		for (const test of tests) {
			const id = `go:${importPath}:${test.name}`;
			const count = (seenTitles.get(test.name) ?? 0) + 1;
			seenTitles.set(test.name, count);
			items.push({
				id,
				category: classifyGoTest(fileRel, test.name),
				source: "go",
				file: fileRel,
				name: test.name,
				title: describeGoTest(test, fileRel, id, descriptors, tests.length),
			});
		}
	}

	const webFiles = await walkFiles(
		path.join(root, "web", "src"),
		(name) => name.endsWith(".test.ts") || name.endsWith(".test.tsx"),
	);
	for (const fullPath of webFiles) {
		const fileRel = toPosix(path.relative(root, fullPath));
		const content = await readFile(fullPath, "utf8");
		const seenTitles = new Map();
		for (const title of extractJsTests(content)) {
			const count = (seenTitles.get(title) ?? 0) + 1;
			seenTitles.set(title, count);
			const suffix = count > 1 ? `#${count}` : "";
			items.push({
				id: `web:${fileRel}:${title}${suffix}`,
				category: classifyWebTest(fileRel, title),
				source: "web",
				file: fileRel,
				name: title,
				title,
			});
		}
	}

	const e2eFiles = await walkFiles(path.join(root, "web", "e2e"), (name) => name.endsWith(".spec.ts"));
	for (const fullPath of e2eFiles) {
		const fileRel = toPosix(path.relative(root, fullPath));
		const content = await readFile(fullPath, "utf8");
		const seenTitles = new Map();
		for (const title of extractJsTests(content)) {
			const count = (seenTitles.get(title) ?? 0) + 1;
			seenTitles.set(title, count);
			const suffix = count > 1 ? `#${count}` : "";
			items.push({
				id: `e2e:${fileRel}:${title}${suffix}`,
				category: classifyE2eTest(fileRel),
				source: "e2e",
				file: fileRel,
				name: title,
				title,
			});
		}
	}

	const seenIds = new Set();
	const unique = [];
	for (const item of items) {
		if (seenIds.has(item.id)) {
			throw new Error(`测试用例 id 重复: ${item.id}`);
		}
		seenIds.add(item.id);
		unique.push(item);
	}
	return unique.sort((a, b) => a.id.localeCompare(b.id));
}

async function main() {
	const args = process.argv.slice(2);
	const root = path.resolve(path.dirname(new URL(import.meta.url).pathname), "../..");
	const items = await discoverTestInventory(root);
	if (args.includes("--summary")) {
		const bySource = {};
		const byCategory = {};
		for (const item of items) {
			bySource[item.source] = (bySource[item.source] ?? 0) + 1;
			byCategory[item.category] = (byCategory[item.category] ?? 0) + 1;
		}
		console.log(JSON.stringify({ total: items.length, bySource, byCategory }, null, 2));
		return;
	}
	console.log(JSON.stringify(items));
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
	main().catch((error) => {
		console.error(`发现测试用例失败: ${error.message}`);
		process.exitCode = 1;
	});
}
