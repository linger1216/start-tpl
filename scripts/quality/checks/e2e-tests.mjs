// Playwright e2e：用 JSON reporter 运行全部 spec，解析每个 test 的结果。

import { discoverTestInventory } from "../discover.mjs";

function normalizeE2eFile(file) {
	if (!file) {
		return "";
	}
	const normalized = file.split("\\").join("/");
	if (normalized.startsWith("web/e2e/")) {
		return normalized;
	}
	return `web/e2e/${normalized.replace(/^\.?\//, "")}`;
}

function collectSpecs(suites, inheritedFile, result) {
	for (const suite of suites ?? []) {
		const file = normalizeE2eFile(suite.file ?? inheritedFile);
		for (const spec of suite.specs ?? []) {
			const results = (spec.tests ?? []).flatMap((test) => test.results ?? []);
			const last = results.at(-1);
			let status = "failed";
			if (last?.status === "passed") {
				status = "passed";
			} else if (last?.status === "skipped") {
				status = "unverified";
			}
			const errorMessage = results
				.map((item) => item.error?.message ?? "")
				.filter(Boolean)
				.at(-1);
			result.push({ file, title: spec.title, status, errorMessage });
		}
		collectSpecs(suite.suites, file, result);
	}
}

export async function run({ root, runCommand, reportProgress }) {
	const inventory = await discoverTestInventory(root);
	const e2eItems = inventory.filter((item) => item.source === "e2e");
	reportProgress?.(`Playwright e2e 共 ${e2eItems.length} 个用例，正在执行…`);
	const result = await runCommand("pnpm", ["exec", "playwright", "test", "--reporter=json"], {
		cwd: root,
		timeoutMs: 600_000,
		maxOutput: 40_000_000,
	});
	if (result.spawnError?.code === "ENOENT") {
		return {
			status: "unverified",
			reason: "未找到 pnpm",
			evidence: result.spawnError.message ?? "",
			metrics: null,
			tests: [],
		};
	}
	if (result.timedOut) {
		return { status: "failed", reason: "Playwright 执行超时", evidence: "", metrics: null, tests: [] };
	}

	const raw = result.stdout;
	const jsonStart = raw.indexOf("{");
	let data;
	try {
		data = JSON.parse(raw.slice(jsonStart));
	} catch (error) {
		const detail = `${result.stderr}\n${raw}`.trim().slice(-1500);
		if (result.exitCode === 0) {
			return {
				status: "unverified",
				reason: `无法解析 Playwright JSON 报告: ${error.message}`,
				evidence: detail,
				metrics: null,
				tests: [],
			};
		}
		return {
			status: "failed",
			reason: `Playwright 执行失败（退出码 ${result.exitCode}）`,
			evidence: detail,
			metrics: { exitCode: result.exitCode },
			tests: [],
		};
	}

	const idsByFileTitle = new Map();
	for (const item of e2eItems) {
		const key = `${item.file}\0${item.title}`;
		const list = idsByFileTitle.get(key) ?? [];
		list.push(item.id);
		idsByFileTitle.set(key, list);
	}

	const parsedSpecs = [];
	collectSpecs(data.suites, "", parsedSpecs);
	const statusById = new Map();
	const failures = [];
	for (const spec of parsedSpecs) {
		const key = `${normalizeE2eFile(spec.file)}\0${spec.title}`;
		const list = idsByFileTitle.get(key) ?? [];
		const id =
			list.find((candidate) => !statusById.has(candidate)) ?? `e2e:${normalizeE2eFile(spec.file)}:${spec.title}`;
		const previous = statusById.get(id);
		if (previous !== "failed") {
			statusById.set(id, spec.status);
		}
		if (spec.status === "failed") {
			const message = (spec.errorMessage ?? "").split(/\r?\n/)[0]?.slice(0, 200) ?? "";
			failures.push(`${normalizeE2eFile(spec.file)} › ${spec.title}${message ? ` — ${message}` : ""}`);
		}
	}
	for (const item of e2eItems) {
		if (!statusById.has(item.id)) {
			statusById.set(item.id, "unverified");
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
		"$ pnpm exec playwright test --reporter=json",
		`退出码: ${result.exitCode ?? "-"}`,
		`测试明细: 通过 ${counts.passed} / 失败 ${counts.failed} / 未验证 ${counts.unverified}（共 ${tests.length}）`,
		...(failures.length > 0 ? ["失败测试:", ...failures.slice(0, 15).map((line) => `- ${line}`)] : []),
	];
	const metrics = {
		exitCode: result.exitCode,
		testsTotal: tests.length,
		testsPassed: counts.passed,
		testsFailed: counts.failed,
		testsUnverified: counts.unverified,
	};

	if (result.exitCode === 0 && counts.failed === 0) {
		return {
			status: "passed",
			reason: `e2e 通过 ${counts.passed}（共 ${tests.length}）`,
			evidence: evidenceLines.join("\n"),
			metrics,
			tests,
		};
	}
	return {
		status: "failed",
		reason: `e2e 未通过：失败 ${counts.failed}（共 ${tests.length}）`,
		evidence: evidenceLines.join("\n"),
		metrics,
		tests,
	};
}
