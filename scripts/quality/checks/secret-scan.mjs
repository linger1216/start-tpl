// 仓库密钥扫描：只扫描 git 跟踪的文本文件，命中只报告位置与模式名，不打印密钥本身。

import { readFile, stat } from "node:fs/promises";
import path from "node:path";

const MAX_FILE_SIZE = 1_000_000;
const MAX_MATCHES = 50;

const SKIP_EXTENSIONS = new Set([
	".png",
	".jpg",
	".jpeg",
	".gif",
	".webp",
	".ico",
	".woff",
	".woff2",
	".ttf",
	".eot",
	".wasm",
	".pdf",
	".xlsx",
	".zip",
	".gz",
	".sqlite",
	".db",
	".mp4",
	".webm",
]);

const SKIP_BASENAMES = new Set(["pnpm-lock.yaml", "package-lock.json", "yarn.lock", "go.sum"]);

const PATTERNS = [
	{ name: "private-key", regex: /-----BEGIN (?:RSA |EC |DSA |OPENSSH |PGP )?PRIVATE KEY-----/ },
	{ name: "aws-access-key", regex: /\bAKIA[0-9A-Z]{16}\b/ },
	{ name: "github-token", regex: /\b(?:ghp_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{20,})\b/ },
	{ name: "openai-key", regex: /\bsk-[A-Za-z0-9]{20,}\b/ },
	{ name: "slack-token", regex: /\bxox[baprs]-[A-Za-z0-9-]{10,}/ },
	{ name: "google-api-key", regex: /\bAIza[0-9A-Za-z_-]{35}\b/ },
];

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
	const matches = [];
	let scanned = 0;
	let skipped = 0;

	for (const file of files) {
		const base = path.basename(file);
		if (SKIP_BASENAMES.has(base) || SKIP_EXTENSIONS.has(path.extname(file).toLowerCase())) {
			skipped += 1;
			continue;
		}
		const fullPath = path.join(root, file);
		let info;
		try {
			info = await stat(fullPath);
		} catch {
			continue;
		}
		if (!info.isFile() || info.size > MAX_FILE_SIZE) {
			skipped += 1;
			continue;
		}
		let content;
		try {
			content = await readFile(fullPath, "utf8");
		} catch {
			continue;
		}
		if (content.includes("\0")) {
			skipped += 1;
			continue;
		}
		scanned += 1;
		const lines = content.split(/\r?\n/);
		for (let index = 0; index < lines.length; index += 1) {
			const line = lines[index];
			for (const pattern of PATTERNS) {
				if (pattern.regex.test(line)) {
					matches.push({ file, line: index + 1, pattern: pattern.name });
					break;
				}
			}
		}
	}

	const evidenceLines = matches.slice(0, MAX_MATCHES).map((m) => `${m.file}:${m.line} (${m.pattern})`);
	const metrics = { filesScanned: scanned, filesSkipped: skipped, matches: matches.length };
	if (matches.length === 0) {
		return {
			status: "passed",
			reason: "疑似密钥命中数 = 0",
			evidence: `扫描 ${scanned} 个跟踪文件（跳过 ${skipped} 个大/二进制/锁文件）`,
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `疑似密钥命中数 = ${matches.length}`,
		evidence: evidenceLines.join("\n"),
		metrics,
	};
}
