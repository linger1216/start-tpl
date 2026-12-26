// 代码规范：biome ci，要求 0 error 且 warning ≤ 存量基线（1）。

import { stripAnsi } from "../command.mjs";

const MAX_WARNINGS = 1;

export async function run({ root, runCommand }) {
	const result = await runCommand("pnpm", ["exec", "biome", "ci", "."], {
		cwd: root,
		timeoutMs: 120_000,
		maxOutput: 60_000,
	});
	if (result.spawnError?.code === "ENOENT") {
		return { status: "unverified", reason: "未找到 pnpm", evidence: result.spawnError.message ?? "", metrics: null };
	}
	if (result.timedOut) {
		return { status: "failed", reason: "biome 执行超时", evidence: "", metrics: null };
	}

	const raw = stripAnsi(`${result.stdout}\n${result.stderr}`);
	let errors = 0;
	let warnings = 0;
	for (const match of raw.matchAll(/Found\s+(\d+)\s+(error|warning)/g)) {
		const count = Number(match[1]);
		if (match[2] === "error") {
			errors += count;
		} else {
			warnings += count;
		}
	}

	const summaryLines = raw
		.split(/\r?\n/)
		.filter((line) => /Checked|Found|No fixes|Checked \d+/.test(line))
		.slice(-4)
		.join("\n");
	const metrics = { errors, warnings, exitCode: result.exitCode };

	if (result.exitCode !== 0 && errors === 0) {
		return {
			status: "failed",
			reason: `biome 退出码 ${result.exitCode}（未能解析错误数）`,
			evidence: summaryLines || raw.slice(-1200),
			metrics,
		};
	}
	if (errors === 0 && warnings <= MAX_WARNINGS) {
		return {
			status: "passed",
			reason: `error = 0，warning = ${warnings}（基线 ≤ ${MAX_WARNINGS}）`,
			evidence: summaryLines,
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `error = ${errors}，warning = ${warnings}（标准：error = 0 且 warning ≤ ${MAX_WARNINGS}）`,
		evidence: raw.slice(-2000),
		metrics,
	};
}
