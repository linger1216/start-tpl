// 依赖漏洞审计：解析 pnpm audit --prod --json，新增高危/严重数必须为 0。
// 存量漏洞按 quality/baseline/audit.json 登记放行，只允许减少不允许新增。

import { readFile } from "node:fs/promises";
import path from "node:path";
import { stripAnsi } from "../command.mjs";

const FAIL_SEVERITIES = new Set(["high", "critical"]);

async function loadAuditBaseline(root) {
	const filePath = path.join(root, "quality", "baseline", "audit.json");
	let data;
	try {
		data = JSON.parse(await readFile(filePath, "utf8"));
	} catch (error) {
		return { ids: new Set(), warnings: [`读取基线失败: ${error.message}`] };
	}
	const accepted = Array.isArray(data.accepted) ? data.accepted : [];
	const ids = new Set();
	const warnings = [];
	for (const entry of accepted) {
		const id = typeof entry === "string" ? entry : String(entry?.id ?? "");
		if (!id) {
			warnings.push("基线存在缺少 id 的条目");
			continue;
		}
		ids.add(id);
	}
	return { ids, warnings };
}

export async function run({ root, runCommand }) {
	const result = await runCommand("pnpm", ["audit", "--prod", "--json"], {
		cwd: root,
		timeoutMs: 120_000,
		maxOutput: 400_000,
	});
	if (result.spawnError?.code === "ENOENT") {
		return { status: "unverified", reason: "未找到 pnpm", evidence: result.spawnError.message ?? "", metrics: null };
	}
	if (result.timedOut) {
		return { status: "failed", reason: "pnpm audit 执行超时", evidence: "", metrics: null };
	}

	const raw = stripAnsi(result.stdout.trim() ? result.stdout : result.stderr);
	const jsonStart = raw.indexOf("{");
	if (jsonStart === -1) {
		return {
			status: "unverified",
			reason: "无法解析审计结果（可能离线或 registry 不可用）",
			evidence: raw.slice(-800),
			metrics: null,
		};
	}

	let data;
	try {
		data = JSON.parse(raw.slice(jsonStart));
	} catch (error) {
		return {
			status: "unverified",
			reason: `审计结果不是合法 JSON: ${error.message}`,
			evidence: raw.slice(-800),
			metrics: null,
		};
	}

	const baseline = await loadAuditBaseline(root);
	const advisories = data.advisories ? Object.entries(data.advisories) : [];
	const allAdvisoryIds = new Set(advisories.map(([id]) => id));
	const derived = { critical: 0, high: 0, moderate: 0, low: 0, info: 0 };
	const blocking = [];
	for (const [id, advisory] of advisories) {
		const severity = String(advisory.severity ?? "low").toLowerCase();
		if (severity in derived) {
			derived[severity] += 1;
		}
		if (FAIL_SEVERITIES.has(severity)) {
			const versions = (advisory.findings ?? [])
				.map((finding) => finding.version)
				.filter(Boolean)
				.slice(0, 3)
				.join(",");
			blocking.push({
				id,
				severity,
				line: `[${severity}] ${advisory.module_name ?? "unknown"}${versions ? `@${versions}` : ""}: ${advisory.title ?? ""} (#${id})`,
			});
		}
	}

	const metadata = data.metadata?.vulnerabilities;
	const counts = metadata
		? {
				critical: Number(metadata.critical ?? 0),
				high: Number(metadata.high ?? 0),
				moderate: Number(metadata.moderate ?? 0),
				low: Number(metadata.low ?? 0),
				info: Number(metadata.info ?? 0),
			}
		: derived;

	const freshBlocking = blocking.filter((item) => !baseline.ids.has(item.id));
	const acceptedBlocking = blocking.filter((item) => baseline.ids.has(item.id));
	const staleIds = [...baseline.ids].filter((id) => !allAdvisoryIds.has(id));
	const evidenceLines = [
		...baseline.warnings,
		...(staleIds.length > 0 ? [`基线中已不存在的漏洞 id（可清理）: ${staleIds.join(",")}`] : []),
		...(freshBlocking.length > 0 ? freshBlocking.map((item) => item.line) : []),
		`存量基线已接受: ${acceptedBlocking.length} 条；总高危+严重: ${counts.critical + counts.high} 条`,
	];
	const metrics = {
		...counts,
		advisories: advisories.length,
		blocking: blocking.length,
		accepted: acceptedBlocking.length,
		freshBlocking: freshBlocking.length,
		staleBaselineIds: staleIds.length,
	};

	if (freshBlocking.length === 0 && result.exitCode !== 0 && advisories.length === 0) {
		return {
			status: "failed",
			reason: `pnpm audit 退出码 ${result.exitCode} 且未解析到漏洞条目`,
			evidence: evidenceLines.join("\n"),
			metrics,
		};
	}

	if (freshBlocking.length === 0) {
		return {
			status: "passed",
			reason: `新增高危+严重 = 0（存量基线接受 ${acceptedBlocking.length} 条，总计 ${counts.critical + counts.high} 条）`,
			evidence: evidenceLines.join("\n"),
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `新增高危+严重漏洞 = ${freshBlocking.length}（critical=${counts.critical}, high=${counts.high}）`,
		evidence: evidenceLines.join("\n"),
		metrics,
	};
}
