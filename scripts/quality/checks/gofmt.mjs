// Go 代码格式：gofmt -l 必须无输出。

export async function run({ root, runCommand }) {
	const result = await runCommand("gofmt", ["-l", "server"], { cwd: root, timeoutMs: 60_000, maxOutput: 100_000 });
	if (result.spawnError?.code === "ENOENT") {
		return { status: "unverified", reason: "未找到 gofmt", evidence: result.spawnError.message ?? "", metrics: null };
	}
	if (result.timedOut) {
		return { status: "failed", reason: "gofmt 执行超时", evidence: "", metrics: null };
	}
	if (result.exitCode !== 0) {
		return {
			status: "failed",
			reason: `gofmt 执行失败（退出码 ${result.exitCode}）`,
			evidence: `${result.stderr}`.trim().slice(-1000),
			metrics: { exitCode: result.exitCode },
		};
	}
	const files = result.stdout
		.split(/\r?\n/)
		.map((line) => line.trim())
		.filter(Boolean);
	const metrics = { unformatted: files.length };
	if (files.length === 0) {
		return { status: "passed", reason: "Go 文件均已 gofmt 格式化", evidence: "gofmt -l server: 无输出", metrics };
	}
	return {
		status: "failed",
		reason: `${files.length} 个 Go 文件未格式化`,
		evidence: [`gofmt -l server:`, ...files.slice(0, 30).map((file) => `- ${file}`), "修复：gofmt -w <文件>"].join(
			"\n",
		),
		metrics,
	};
}
