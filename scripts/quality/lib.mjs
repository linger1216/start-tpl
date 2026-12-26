// 质量运行器的纯函数部分：参数解析、目录校验、状态判定、报告生成。
// 不读写文件、不启动进程，便于单测。

export const CATEGORY_ORDER = ["functional", "permission", "security", "performance", "code-quality", "ux"];

export const STATUS_LABELS = {
	passed: "通过",
	failed: "失败",
	unverified: "未验证",
};

const VERIFY_KINDS = new Set(["command", "check", "manual"]);

export function parseArgs(argv) {
	const options = { categories: [], cases: [], list: false, help: false, out: null, progress: false };
	for (let i = 0; i < argv.length; i += 1) {
		const arg = argv[i];
		if (arg === "--list") {
			options.list = true;
			continue;
		}
		if (arg === "--help" || arg === "-h") {
			options.help = true;
			continue;
		}
		if (arg === "--progress") {
			options.progress = true;
			continue;
		}
		if (arg === "--out") {
			const value = argv[i + 1];
			if (!value || value.startsWith("--")) {
				throw new Error("参数 --out 缺少值");
			}
			i += 1;
			options.out = value;
			continue;
		}
		if (arg.startsWith("--out=")) {
			const value = arg.slice("--out=".length);
			if (!value) {
				throw new Error("参数 --out 缺少值");
			}
			options.out = value;
			continue;
		}
		if (arg === "--category" || arg === "--case") {
			const value = argv[i + 1];
			if (!value || value.startsWith("--")) {
				throw new Error(`参数 ${arg} 缺少值`);
			}
			i += 1;
			appendList(options, arg === "--category" ? "categories" : "cases", value);
			continue;
		}
		if (arg.startsWith("--category=")) {
			appendList(options, "categories", arg.slice("--category=".length));
			continue;
		}
		if (arg.startsWith("--case=")) {
			appendList(options, "cases", arg.slice("--case=".length));
			continue;
		}
		throw new Error(`未知参数: ${arg}`);
	}
	return options;
}

function appendList(options, key, value) {
	const parts = value
		.split(",")
		.map((item) => item.trim())
		.filter(Boolean);
	if (parts.length === 0) {
		throw new Error(`参数值不能为空: ${value}`);
	}
	options[key].push(...parts);
}

export function validateCatalogs(catalogs) {
	const seenIds = new Set();
	const seenCategories = new Set();
	for (const catalog of catalogs) {
		if (!catalog || typeof catalog !== "object") {
			throw new Error("用例文件必须是 JSON 对象");
		}
		const { category, name, standard, cases } = catalog;
		if (!category || !CATEGORY_ORDER.includes(category)) {
			throw new Error(`未知类别: ${String(category)}`);
		}
		if (seenCategories.has(category)) {
			throw new Error(`类别重复: ${category}`);
		}
		seenCategories.add(category);
		if (!name || !standard) {
			throw new Error(`类别 ${category} 缺少 name 或 standard`);
		}
		if (!Array.isArray(cases)) {
			throw new Error(`类别 ${category} 的 cases 必须是数组`);
		}
		for (const item of cases) {
			for (const field of ["id", "title", "checks", "standard"]) {
				if (!item?.[field] || typeof item[field] !== "string") {
					throw new Error(`类别 ${category} 的用例缺少字段 ${field}`);
				}
			}
			if (seenIds.has(item.id)) {
				throw new Error(`用例 id 重复: ${item.id}`);
			}
			seenIds.add(item.id);
			const verify = item.verify;
			if (!verify || !VERIFY_KINDS.has(verify.kind)) {
				throw new Error(`用例 ${item.id} 的 verify.kind 必须是 command/check/manual`);
			}
			if (verify.kind === "command" && typeof verify.cmd !== "string") {
				throw new Error(`用例 ${item.id} 的 command 缺少 cmd`);
			}
			if (verify.kind === "check" && !/^[a-z0-9-]+\.mjs$/.test(String(verify.script ?? ""))) {
				throw new Error(`用例 ${item.id} 的 check.script 只能是 scripts/quality/checks 下的 <name>.mjs`);
			}
		}
	}
	return catalogs.sort((a, b) => CATEGORY_ORDER.indexOf(a.category) - CATEGORY_ORDER.indexOf(b.category));
}

export function filterCatalogs(catalogs, { categories = [], cases = [] } = {}) {
	const knownCategories = new Set(catalogs.map((item) => item.category));
	for (const category of categories) {
		if (!knownCategories.has(category)) {
			throw new Error(`未知类别: ${category}`);
		}
	}
	const knownCaseIds = new Set(catalogs.flatMap((item) => item.cases.map((c) => c.id)));
	for (const id of cases) {
		if (!knownCaseIds.has(id)) {
			throw new Error(`未知用例: ${id}`);
		}
	}
	return catalogs
		.filter((item) => categories.length === 0 || categories.includes(item.category))
		.map((item) => ({
			...item,
			cases: item.cases.filter((c) => cases.length === 0 || cases.includes(c.id)),
		}))
		.filter((item) => item.cases.length > 0);
}

export function classifyCommandResult({
	exitCode,
	stdout = "",
	stderr = "",
	timedOut = false,
	spawnError,
	skipMarker,
}) {
	if (timedOut) {
		return { status: "failed", reason: "执行超时" };
	}
	if (spawnError) {
		if (spawnError.code === "ENOENT") {
			return { status: "unverified", reason: `命令不存在: ${spawnError.message ?? ""}`.trim() };
		}
		return { status: "failed", reason: `启动失败: ${spawnError.message ?? ""}`.trim() };
	}
	if (exitCode === 0) {
		const output = `${stdout}\n${stderr}`;
		if (skipMarker && output.includes(skipMarker)) {
			return { status: "unverified", reason: "用例被跳过（缺少必要环境，如 DATABASE_URL）" };
		}
		return { status: "passed", reason: "退出码 0" };
	}
	return { status: "failed", reason: `退出码 ${exitCode}` };
}

export function parseKnowledge(text, file) {
	const match = /^---\r?\n([\s\S]*?)\r?\n---/.exec(text);
	if (!match) {
		throw new Error(`修复经验 ${file} 缺少 frontmatter`);
	}
	const meta = {};
	for (const line of match[1].split(/\r?\n/)) {
		const index = line.indexOf(":");
		if (index === -1) {
			continue;
		}
		const key = line.slice(0, index).trim();
		const value = line.slice(index + 1).trim();
		if (key) {
			meta[key] = value;
		}
	}
	if (!meta.case) {
		throw new Error(`修复经验 ${file} 缺少 case 字段`);
	}
	return { file, case: meta.case, title: meta.title || file.replace(/\.md$/, "") };
}

export function countStatuses(results) {
	const counts = { total: results.length, passed: 0, failed: 0, unverified: 0 };
	for (const result of results) {
		counts[result.status] += 1;
	}
	return counts;
}

export function buildReport({ catalogs, resultsByCase, knowledge = [], startedAt, durationMs }) {
	const byCaseKnowledge = new Map();
	for (const entry of knowledge) {
		const list = byCaseKnowledge.get(entry.case) ?? [];
		list.push({ file: entry.file, title: entry.title });
		byCaseKnowledge.set(entry.case, list);
	}

	const categories = catalogs.map((catalog) => {
		const cases = catalog.cases.map((item) => {
			const result = resultsByCase.get(item.id) ?? {
				status: "unverified",
				reason: "未执行",
				evidence: "",
				metrics: null,
				durationMs: 0,
				tests: [],
			};
			return {
				id: item.id,
				title: item.title,
				checks: item.checks,
				standard: item.standard,
				status: result.status,
				reason: result.reason,
				evidence: result.evidence ?? "",
				metrics: result.metrics ?? null,
				durationMs: result.durationMs ?? 0,
				tests: Array.isArray(result.tests) ? result.tests : [],
				knowledge: byCaseKnowledge.get(item.id) ?? [],
			};
		});
		return {
			category: catalog.category,
			name: catalog.name,
			standard: catalog.standard,
			...countStatuses(cases),
			cases,
		};
	});

	const allCases = categories.flatMap((item) => item.cases);
	const overall = countStatuses(allCases);
	const testDetail = { total: 0, passed: 0, failed: 0, unverified: 0 };
	for (const item of allCases) {
		for (const test of item.tests) {
			testDetail.total += 1;
			if (test.status in testDetail) {
				testDetail[test.status] += 1;
			}
		}
	}
	const byCategory = Object.fromEntries(
		categories.map((item) => [
			item.category,
			{
				name: item.name,
				total: item.total,
				passed: item.passed,
				failed: item.failed,
				unverified: item.unverified,
			},
		]),
	);

	return {
		generatedAt: startedAt,
		durationMs,
		summary: { ...overall, detail: testDetail, byCategory },
		knowledgeTotal: knowledge.length,
		categories,
	};
}

function truncateText(text, maxLength = 160) {
	const value = String(text ?? "");
	if (value.length <= maxLength) {
		return value;
	}
	return `${value.slice(0, maxLength)}…`;
}

function oneLine(text, maxLength = 160) {
	const compact = String(text ?? "")
		.replace(/\s+/g, " ")
		.trim();
	return truncateText(compact, maxLength);
}

function escapeCell(text) {
	return String(text ?? "").replace(/\|/g, "\\|");
}

function statusLabel(status) {
	return STATUS_LABELS[status] ?? status;
}

export function renderMarkdown(report) {
	const lines = [];
	const s = report.summary;
	lines.push("# 质量报告");
	lines.push("");
	lines.push(`- 生成时间：${report.generatedAt}`);
	lines.push(`- 耗时：${(report.durationMs / 1000).toFixed(1)} s`);
	lines.push(`- 检查项结果：通过 ${s.passed} / 失败 ${s.failed} / 未验证 ${s.unverified}（共 ${s.total}）`);
	if (s.detail?.total > 0) {
		lines.push(
			`- 测试用例：通过 ${s.detail.passed} / 失败 ${s.detail.failed} / 未验证 ${s.detail.unverified}（共 ${s.detail.total} 条）`,
		);
	}
	lines.push("");

	lines.push("## 分类总览");
	lines.push("");
	lines.push("| 类别 | 用例 | 通过 | 失败 | 未验证 |");
	lines.push("| --- | --- | --- | --- | --- |");
	for (const item of report.categories) {
		lines.push(`| ${item.name} | ${item.total} | ${item.passed} | ${item.failed} | ${item.unverified} |`);
	}
	lines.push("");

	const failedCases = report.categories.flatMap((item) =>
		item.cases.filter((c) => c.status === "failed").map((c) => ({ ...c, categoryName: item.name })),
	);
	const unverifiedCases = report.categories.flatMap((item) =>
		item.cases.filter((c) => c.status === "unverified").map((c) => ({ ...c, categoryName: item.name })),
	);

	lines.push("## 失败项（需处理）");
	lines.push("");
	if (failedCases.length === 0) {
		lines.push("无");
	} else {
		for (const item of failedCases) {
			lines.push(`### [${item.categoryName}] ${item.title}（${item.id}）`);
			lines.push("");
			lines.push(`- 标准：${item.standard}`);
			lines.push(`- 结果：${item.reason}`);
			if (item.tests?.length > 0) {
				const failedTests = item.tests.filter((test) => test.status === "failed");
				lines.push(
					`- 测试明细：通过 ${item.tests.filter((t) => t.status === "passed").length} / 失败 ${failedTests.length} / 未验证 ${item.tests.filter((t) => t.status === "unverified").length}`,
				);
				if (failedTests.length > 0) {
					lines.push(
						`- 失败测试：${failedTests
							.slice(0, 20)
							.map((t) => t.id)
							.join("、")}`,
					);
				}
			}
			if (item.evidence) {
				lines.push("- 证据：");
				lines.push("");
				lines.push("```");
				lines.push(truncateText(item.evidence.trim(), 1200));
				lines.push("```");
			}
			if (item.knowledge.length > 0) {
				lines.push(`- 相关修复经验：${item.knowledge.map((k) => `quality/knowledge/${k.file}`).join("、")}`);
			} else {
				lines.push(
					"- 修复经验：暂无（修复代码时请在 quality/knowledge/ 新增或更新一条，模板见 quality/knowledge/README.md）",
				);
			}
			lines.push("");
		}
	}
	lines.push("");

	lines.push("## 未验证项（人工确认或补环境）");
	lines.push("");
	if (unverifiedCases.length === 0) {
		lines.push("无");
	} else {
		lines.push("| 类别 | 用例 | 原因 | 标准 |");
		lines.push("| --- | --- | --- | --- |");
		for (const item of unverifiedCases) {
			lines.push(
				`| ${item.categoryName} | ${item.title}（${item.id}） | ${escapeCell(item.reason)} | ${escapeCell(item.standard)} |`,
			);
		}
	}
	lines.push("");

	lines.push("## 各类别明细");
	for (const category of report.categories) {
		lines.push("");
		lines.push(`### ${category.name}`);
		lines.push("");
		lines.push(`标准：${category.standard}`);
		lines.push("");
		lines.push("| 状态 | 用例 | 检查内容 | 达标标准 | 结果 |");
		lines.push("| --- | --- | --- | --- | --- |");
		for (const item of category.cases) {
			lines.push(
				`| ${statusLabel(item.status)} | ${escapeCell(item.title)}（${item.id}） | ${escapeCell(item.checks)} | ${escapeCell(item.standard)} | ${escapeCell(oneLine(item.reason, 80))} |`,
			);
		}
	}
	lines.push("");

	lines.push("## 修复经验沉淀");
	lines.push("");
	if (report.knowledgeTotal === 0) {
		lines.push("暂无经验记录。修复失败项后，按 `quality/knowledge/README.md` 追加一条。");
	} else {
		lines.push(`共 ${report.knowledgeTotal} 条，位于 \`quality/knowledge/\`：`);
		lines.push("");
		for (const category of report.categories) {
			for (const item of category.cases) {
				for (const entry of item.knowledge) {
					lines.push(`- ${entry.title}（\`${item.id}\`，\`quality/knowledge/${entry.file}\`）`);
				}
			}
		}
	}
	lines.push("");

	return lines.join("\n");
}
