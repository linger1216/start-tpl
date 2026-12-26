#!/usr/bin/env node
// 质量运行器：加载 quality/cases，执行用例，生成报告到 quality/reports。

import { mkdir, readdir, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { runCommand, stripAnsi } from "./command.mjs";
import {
	buildReport,
	classifyCommandResult,
	filterCatalogs,
	parseArgs,
	parseKnowledge,
	renderMarkdown,
	validateCatalogs,
} from "./lib.mjs";

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");
const CHECKS_DIR = path.join(ROOT, "scripts", "quality", "checks");
const REPORTS_DIR = path.join(ROOT, "quality", "reports");

const HELP_TEXT = `用法: pnpm quality [选项]

选项:
  --category <a,b>   只运行指定类别（functional, permission, security, performance, code-quality, ux）
  --case <id,id>     只运行指定用例 id
  --out <dir>        把 report.json 与 summary.md 写到指定目录
  --progress         输出机器可读的进度行（供服务端实时读取）
  --list             列出全部用例与标准，不执行
  --help             显示帮助

报告输出到 quality/reports/<时间戳>/ 与 quality/reports/latest/。
存在失败项时退出码为 1；仅未验证时不视为失败。`;

const STATUS_SYMBOLS = { passed: "✓", failed: "✗", unverified: "-" };
const PROGRESS_PREFIX = "@@QUALITY_PROGRESS@@ ";

async function loadCatalogs() {
	const casesDir = path.join(ROOT, "quality", "cases");
	const entries = await readdir(casesDir);
	const catalogs = [];
	for (const name of entries.filter((item) => item.endsWith(".json")).sort()) {
		const filePath = path.join(casesDir, name);
		const content = await readFile(filePath, "utf8");
		try {
			catalogs.push(JSON.parse(content));
		} catch (error) {
			throw new Error(`解析 ${name} 失败: ${error.message}`);
		}
	}
	return validateCatalogs(catalogs);
}

async function loadKnowledge(knownCaseIds) {
	const knowledgeDir = path.join(ROOT, "quality", "knowledge");
	let entries;
	try {
		entries = await readdir(knowledgeDir);
	} catch {
		return [];
	}
	const knowledge = [];
	for (const name of entries.filter((item) => item.endsWith(".md")).sort()) {
		if (name === "README.md" || name.startsWith("_")) {
			continue;
		}
		const content = await readFile(path.join(knowledgeDir, name), "utf8");
		const entry = parseKnowledge(content, name);
		if (!knownCaseIds.has(entry.case)) {
			console.error(`警告: 修复经验 ${name} 关联了不存在的用例 ${entry.case}`);
			continue;
		}
		knowledge.push(entry);
	}
	return knowledge;
}

function createManualOutcome(item) {
	return {
		status: "unverified",
		reason: "人工用例：需按标准人工确认",
		evidence: item.checks,
		metrics: null,
	};
}

async function runCommandCase(item) {
	const verify = item.verify;
	const args = verify.args ?? [];
	const timeoutMs = (verify.timeoutSec ?? 300) * 1000;
	const result = await runCommand(verify.cmd, args, { cwd: ROOT, timeoutMs, maxOutput: 16_000 });
	const classified = classifyCommandResult({ ...result, skipMarker: verify.skipMarker });
	const output = stripAnsi(`${result.stdout}\n${result.stderr}`).trim();
	const header = [`$ ${[verify.cmd, ...args].join(" ")}`, `退出码: ${result.exitCode ?? "-"}`];
	if (result.timedOut) {
		header.push("状态: 超时");
	}
	const evidence = [...header, ...(output ? [output] : [])].join("\n").slice(-6000);
	return {
		...classified,
		evidence,
		metrics: { exitCode: result.exitCode, timedOut: Boolean(result.timedOut) },
	};
}

async function runCheckCase(item, hooks = {}) {
	const scriptPath = path.join(CHECKS_DIR, item.verify.script);
	try {
		const mod = await import(pathToFileURL(scriptPath).href);
		if (typeof mod.run !== "function") {
			throw new Error(`检查脚本 ${item.verify.script} 未导出 run 函数`);
		}
		const result = await mod.run({ root: ROOT, runCommand, item, reportProgress: hooks.onProgress });
		if (!["passed", "failed", "unverified"].includes(result?.status)) {
			throw new Error(`检查脚本 ${item.verify.script} 返回了非法状态: ${result?.status}`);
		}
		return {
			status: result.status,
			reason: result.reason ?? "",
			evidence: result.evidence ?? "",
			metrics: result.metrics ?? null,
			tests: Array.isArray(result.tests) ? result.tests : [],
		};
	} catch (error) {
		return {
			status: "failed",
			reason: `检查脚本异常: ${error.message}`,
			evidence: String(error.stack ?? ""),
			metrics: null,
		};
	}
}

async function executeCase(item, hooks = {}) {
	const startedAt = Date.now();
	let outcome;
	if (item.verify.kind === "manual") {
		outcome = createManualOutcome(item);
	} else if (item.verify.kind === "command") {
		outcome = await runCommandCase(item);
	} else {
		outcome = await runCheckCase(item, hooks);
	}
	return { ...outcome, durationMs: Date.now() - startedAt };
}

function printList(catalogs) {
	for (const catalog of catalogs) {
		console.log(`\n## ${catalog.name}（${catalog.category}）`);
		console.log(`标准: ${catalog.standard}`);
		for (const item of catalog.cases) {
			console.log(`- [${item.verify.kind}] ${item.id} ${item.title}`);
			console.log(`  检查: ${item.checks}`);
			console.log(`  标准: ${item.standard}`);
		}
	}
}

async function writeReports(report, customOutDir) {
	const json = JSON.stringify(report, null, "\t");
	const markdown = renderMarkdown(report);
	if (customOutDir) {
		const outDir = path.resolve(process.cwd(), customOutDir);
		await mkdir(outDir, { recursive: true });
		await writeFile(path.join(outDir, "report.json"), json);
		await writeFile(path.join(outDir, "summary.md"), markdown);
		return outDir;
	}
	const dirName = `${report.generatedAt.replace(/[:.]/g, "-")}-${process.pid}`;
	const reportDir = path.join(REPORTS_DIR, dirName);
	const latestDir = path.join(REPORTS_DIR, "latest");
	for (const dir of [reportDir, latestDir]) {
		await mkdir(dir, { recursive: true });
		await writeFile(path.join(dir, "report.json"), json);
		await writeFile(path.join(dir, "summary.md"), markdown);
	}
	return reportDir;
}

async function main() {
	const options = parseArgs(process.argv.slice(2));
	if (options.help) {
		console.log(HELP_TEXT);
		return;
	}

	const allCatalogs = await loadCatalogs();
	if (options.list) {
		printList(allCatalogs);
		return;
	}

	const catalogs = filterCatalogs(allCatalogs, options);
	if (catalogs.length === 0) {
		throw new Error("没有匹配的用例");
	}
	const knownCaseIds = new Set(allCatalogs.flatMap((catalog) => catalog.cases.map((item) => item.id)));
	const knowledge = await loadKnowledge(knownCaseIds);

	const planned = catalogs.flatMap((catalog) => catalog.cases.map((item) => ({ item, category: catalog })));
	const total = planned.length;
	const emitProgress = (event) => {
		if (!options.progress) {
			return;
		}
		process.stdout.write(`${PROGRESS_PREFIX}${JSON.stringify(event)}\n`);
	};
	console.log(`运行 ${total} 个用例...`);
	emitProgress({ phase: "start", total, done: 0, caseId: "", caseTitle: "", category: "", detail: "" });
	const startedAt = new Date().toISOString();
	const startMs = Date.now();
	const resultsByCase = new Map();
	let index = 0;
	for (const { item, category } of planned) {
		index += 1;
		const baseProgress = {
			total,
			done: index - 1,
			caseId: item.id,
			caseTitle: item.title,
			category: category.name,
		};
		emitProgress({ phase: "case_start", ...baseProgress, detail: "" });
		const result = await executeCase(item, {
			onProgress: (detail) => emitProgress({ phase: "case_progress", ...baseProgress, detail: String(detail ?? "") }),
		});
		resultsByCase.set(item.id, result);
		emitProgress({ phase: "case_done", ...baseProgress, done: index, detail: "" });
		const seconds = (result.durationMs / 1000).toFixed(1);
		console.log(
			`[${index}/${total}] ${STATUS_SYMBOLS[result.status]} ${category.name}/${item.title} (${item.id}) ${seconds}s — ${result.reason}`,
		);
	}
	emitProgress({ phase: "finish", total, done: total, caseId: "", caseTitle: "", category: "", detail: "" });

	const report = buildReport({
		catalogs,
		resultsByCase,
		knowledge,
		startedAt,
		durationMs: Date.now() - startMs,
	});
	const reportDir = await writeReports(report, options.out);
	const summary = report.summary;

	const failedCases = report.categories.flatMap((category) =>
		category.cases.filter((item) => item.status === "failed").map((item) => ({ ...item, categoryName: category.name })),
	);
	if (failedCases.length > 0) {
		console.log("\n失败项:");
		for (const item of failedCases) {
			console.log(`✗ [${item.categoryName}] ${item.title}（${item.id}）: ${item.reason}`);
			const evidenceTail = item.evidence.split(/\r?\n/).slice(-6).join("\n");
			if (evidenceTail) {
				console.log(evidenceTail);
			}
		}
		const missingKnowledge = failedCases.filter((item) => item.knowledge.length === 0);
		if (missingKnowledge.length > 0) {
			console.log(
				`\n提示: ${missingKnowledge.length} 个失败项还没有修复经验；修复代码时请在 quality/knowledge/ 新增或更新一条（模板见 quality/knowledge/README.md）。`,
			);
		}
	}

	console.log(
		`\n结果: 通过 ${summary.passed} / 失败 ${summary.failed} / 未验证 ${summary.unverified}（共 ${summary.total}），耗时 ${(report.durationMs / 1000).toFixed(1)}s`,
	);
	console.log(`报告: ${path.relative(ROOT, path.join(reportDir, "summary.md")) || path.join(reportDir, "summary.md")}`);
	if (summary.failed > 0) {
		process.exitCode = 1;
	}
}

main().catch((error) => {
	console.error(`质量运行失败: ${error.message}`);
	process.exitCode = 1;
});
