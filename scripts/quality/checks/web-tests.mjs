// 前端 node 单测：逐文件以 TAP 输出运行，解析每个 test 的结果。

import { discoverTestInventory } from "../discover.mjs";

function parseTapOutput(output) {
	const results = [];
	for (const line of output.split(/\r?\n/)) {
		const match = /^(ok|not ok) \d+ - (.+)$/.exec(line);
		if (!match) {
			continue;
		}
		let title = match[2].trim();
		let status = match[1] === "ok" ? "passed" : "failed";
		if (/#\s*(SKIP|TODO)/i.test(title)) {
			status = "unverified";
			title = title.replace(/\s*#\s*(SKIP|TODO).*$/i, "").trim();
		}
		results.push({ title, status });
	}
	return results;
}

export async function run({ root, runCommand, reportProgress }) {
	const inventory = await discoverTestInventory(root);
	const webItems = inventory.filter((item) => item.source === "web");
	if (webItems.length === 0) {
		return { status: "unverified", reason: "未发现前端单测文件", evidence: "", metrics: null, tests: [] };
	}

	const files = [...new Set(webItems.map((item) => item.file))].sort();
	const statusById = new Map();
	const failures = [];
	let exitFailed = false;
	let timedOut = false;

	for (const [fileIndex, file] of files.entries()) {
		reportProgress?.(`前端单测 ${fileIndex + 1}/${files.length} 个文件：${file}`);
		const fileItems = webItems.filter((item) => item.file === file);
		const idsByTitle = new Map();
		for (const item of fileItems) {
			const list = idsByTitle.get(item.title) ?? [];
			list.push(item.id);
			idsByTitle.set(item.title, list);
		}
		const result = await runCommand("node", ["--experimental-strip-types", "--test", "--test-reporter=tap", file], {
			cwd: root,
			timeoutMs: 120_000,
			maxOutput: 2_000_000,
		});
		if (result.spawnError?.code === "ENOENT") {
			return {
				status: "unverified",
				reason: "未找到 node",
				evidence: result.spawnError.message ?? "",
				metrics: null,
				tests: [],
			};
		}
		if (result.timedOut) {
			timedOut = true;
		}
		if (result.exitCode !== 0) {
			exitFailed = true;
		}
		const parsed = parseTapOutput(`${result.stdout}\n${result.stderr}`);
		const usedByTitle = new Map();
		for (const item of parsed) {
			const list = idsByTitle.get(item.title) ?? [];
			const index = usedByTitle.get(item.title) ?? 0;
			usedByTitle.set(item.title, index + 1);
			const id = list[index] ?? `web:${file}:${item.title}`;
			const previous = statusById.get(id);
			if (previous !== "failed") {
				statusById.set(id, item.status);
			}
			if (item.status === "failed") {
				failures.push(`${file} › ${item.title}`);
			}
		}
		if (result.exitCode !== 0 && parsed.length === 0) {
			const tail = `${result.stderr || result.stdout}`.trim().slice(-800);
			failures.push(`${file}: ${tail}`);
		}
		// TAP 输出未解析到的已发现用例按未验证记录，避免静默丢失。
		for (const item of fileItems) {
			if (!statusById.has(item.id)) {
				statusById.set(item.id, "unverified");
			}
		}
	}

	const tests = [...statusById.entries()]
		.sort(([left], [right]) => left.localeCompare(right))
		.map(([id, status]) => ({ id, status }));
	const counts = { passed: 0, failed: 0, unverified: 0 };
	for (const item of tests) {
		counts[item.status] += 1;
	}
	const evidenceLines = [
		`$ node --experimental-strip-types --test --test-reporter=tap <${files.length} 个测试文件>`,
		`测试明细: 通过 ${counts.passed} / 失败 ${counts.failed} / 未验证 ${counts.unverified}（共 ${tests.length}）`,
		...(failures.length > 0 ? ["失败测试:", ...failures.slice(0, 20).map((line) => `- ${line}`)] : []),
	];
	const metrics = {
		files: files.length,
		testsTotal: tests.length,
		testsPassed: counts.passed,
		testsFailed: counts.failed,
		testsUnverified: counts.unverified,
	};

	if (!exitFailed && !timedOut && counts.failed === 0) {
		return {
			status: "passed",
			reason: `前端单测通过 ${counts.passed}（共 ${tests.length}）`,
			evidence: evidenceLines.join("\n"),
			metrics,
			tests,
		};
	}
	return {
		status: "failed",
		reason: timedOut ? "前端单测执行超时" : `前端单测未通过：失败 ${counts.failed}（共 ${tests.length}）`,
		evidence: evidenceLines.join("\n"),
		metrics,
		tests,
	};
}
