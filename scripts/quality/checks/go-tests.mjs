// Go 测试套件：跑 go test -json -p 1 ./server/...，汇总每个 Test 函数的结果并上报进度。

import { discoverTestInventory } from "../discover.mjs";

export async function run({ root, runCommand, reportProgress }) {
	const inventory = await discoverTestInventory(root);
	const expectedTotal = inventory.filter((item) => item.source === "go").length;
	let pendingLine = "";
	let finishedTests = 0;
	let lastReportAt = 0;
	const handleStdout = (chunk) => {
		pendingLine += chunk;
		const lines = pendingLine.split("\n");
		pendingLine = lines.pop() ?? "";
		for (const line of lines) {
			if (!line.startsWith("{")) {
				continue;
			}
			let event;
			try {
				event = JSON.parse(line);
			} catch {
				continue;
			}
			if (!event.Test || event.Test.includes("/")) {
				continue;
			}
			if (event.Action !== "pass" && event.Action !== "fail" && event.Action !== "skip") {
				continue;
			}
			finishedTests += 1;
			const now = Date.now();
			if (now - lastReportAt >= 500 || finishedTests === expectedTotal) {
				lastReportAt = now;
				reportProgress?.(`Go 测试已执行 ${finishedTests}/${expectedTotal} 个`);
			}
		}
	};
	reportProgress?.(`Go 测试准备执行 ${expectedTotal} 个`);
	const result = await runCommand("go", ["test", "-json", "-p", "1", "./server/..."], {
		cwd: root,
		timeoutMs: 600_000,
		maxOutput: 40_000_000,
		onStdout: handleStdout,
	});
	if (result.spawnError?.code === "ENOENT") {
		return { status: "unverified", reason: "未找到 go", evidence: result.spawnError.message ?? "", metrics: null };
	}
	if (result.timedOut) {
		return { status: "failed", reason: "go test 执行超时", evidence: "", metrics: null };
	}

	const statusById = new Map();
	const nonJsonLines = [];
	for (const line of result.stdout.split(/\r?\n/)) {
		if (!line.trim()) {
			continue;
		}
		if (!line.startsWith("{")) {
			nonJsonLines.push(line);
			continue;
		}
		let event;
		try {
			event = JSON.parse(line);
		} catch {
			continue;
		}
		if (!event.Test || event.Test.includes("/")) {
			continue;
		}
		if (event.Action !== "pass" && event.Action !== "fail" && event.Action !== "skip") {
			continue;
		}
		const id = `go:${event.Package}:${event.Test}`;
		const status = event.Action === "pass" ? "passed" : event.Action === "fail" ? "failed" : "unverified";
		if (statusById.get(id) !== "failed") {
			statusById.set(id, status);
		}
	}

	const tests = [...statusById.entries()]
		.sort(([left], [right]) => left.localeCompare(right))
		.map(([id, status]) => ({ id, status }));
	const counts = { passed: 0, failed: 0, unverified: 0 };
	for (const item of tests) {
		counts[item.status] += 1;
	}
	const failedIds = tests.filter((item) => item.status === "failed").map((item) => item.id);
	const stderrTail = `${result.stderr}`.trim().slice(-1500);
	const evidenceLines = [
		"$ go test -json -p 1 ./server/...",
		`退出码: ${result.exitCode ?? "-"}`,
		`测试明细: 通过 ${counts.passed} / 失败 ${counts.failed} / 未验证 ${counts.unverified}（共 ${tests.length}）`,
		...(failedIds.length > 0 ? ["失败测试:", ...failedIds.slice(0, 30).map((id) => `- ${id}`)] : []),
		...(nonJsonLines.length > 0 ? ["其他输出:", nonJsonLines.slice(-10).join("\n")] : []),
		...(stderrTail ? ["stderr:", stderrTail] : []),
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
			reason: `Go 测试通过 ${counts.passed} / 未验证 ${counts.unverified}（共 ${tests.length}）`,
			evidence: evidenceLines.join("\n"),
			metrics,
			tests,
		};
	}
	return {
		status: "failed",
		reason: `Go 测试未通过：失败 ${counts.failed} / 通过 ${counts.passed}（共 ${tests.length}）`,
		evidence: evidenceLines.join("\n"),
		metrics,
		tests,
	};
}
