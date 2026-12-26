// 仓库环境/密钥文件：git 跟踪列表里不允许出现真实 .env 或证书私钥文件。

export async function run({ root, runCommand }) {
	const listed = await runCommand("git", ["ls-files", "-z"], { cwd: root, timeoutMs: 60_000, maxOutput: 2_000_000 });
	if (listed.spawnError?.code === "ENOENT") {
		return { status: "unverified", reason: "未找到 git", evidence: "", metrics: null };
	}
	if (listed.exitCode !== 0) {
		return {
			status: "unverified",
			reason: "无法列出仓库文件（可能不是 git 仓库）",
			evidence: `${listed.stderr}`.slice(-500),
			metrics: null,
		};
	}
	const files = listed.stdout.split("\0").filter(Boolean);
	const forbidden = files.filter((file) => {
		const base = file.split("/").pop() ?? file;
		if (base === ".env.example") {
			return false;
		}
		if (base === ".env" || base.startsWith(".env.")) {
			return true;
		}
		return /\.(pem|key|p12|pfx)$/i.test(base);
	});
	const metrics = { filesScanned: files.length, forbidden: forbidden.length };
	if (forbidden.length === 0) {
		return {
			status: "passed",
			reason: "git 跟踪文件中无真实 .env / 私钥证书文件",
			evidence: `检查 ${files.length} 个跟踪文件，仅保留 .env.example`,
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `发现 ${forbidden.length} 个不应入库的环境/密钥文件`,
		evidence: forbidden
			.slice(0, 30)
			.map((file) => `- ${file}`)
			.join("\n"),
		metrics,
	};
}
