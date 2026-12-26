import assert from "node:assert/strict";
import test from "node:test";
import {
	buildReport,
	classifyCommandResult,
	countStatuses,
	filterCatalogs,
	parseArgs,
	parseKnowledge,
	renderMarkdown,
	validateCatalogs,
} from "./lib.mjs";

const sampleCatalogs = () => [
	{
		category: "security",
		name: "安全",
		standard: "高危漏洞为 0",
		cases: [
			{
				id: "sec-audit",
				title: "依赖审计",
				checks: "检查生产依赖漏洞",
				standard: "高危 = 0",
				verify: { kind: "check", script: "audit.mjs" },
			},
		],
	},
	{
		category: "functional",
		name: "功能",
		standard: "核心测试通过",
		cases: [
			{
				id: "fn-unit",
				title: "单测",
				checks: "跑单测",
				standard: "0 失败",
				verify: { kind: "command", cmd: "pnpm", args: ["test"] },
			},
			{
				id: "fn-manual",
				title: "人工场景",
				checks: "走一遍流程",
				standard: "流程可达",
				verify: { kind: "manual" },
			},
		],
	},
];

test("parseArgs 解析类别、用例与列表选项", () => {
	assert.deepEqual(parseArgs(["--category", "security,ux", "--case=cq-biome", "--list"]), {
		categories: ["security", "ux"],
		cases: ["cq-biome"],
		list: true,
		help: false,
		out: null,
		progress: false,
	});
	assert.deepEqual(parseArgs(["--out", "/tmp/q"]).out, "/tmp/q");
	assert.deepEqual(parseArgs(["--out=/tmp/q"]).out, "/tmp/q");
	assert.equal(parseArgs(["--progress"]).progress, true);
	assert.deepEqual(parseArgs(["--help"]), {
		categories: [],
		cases: [],
		list: false,
		help: true,
		out: null,
		progress: false,
	});
});

test("parseArgs 拒绝未知参数与空值", () => {
	assert.throws(() => parseArgs(["--unknown"]), /未知参数/);
	assert.throws(() => parseArgs(["--category"]), /缺少值/);
	assert.throws(() => parseArgs(["--case="]), /不能为空/);
	assert.throws(() => parseArgs(["--out"]), /缺少值/);
	assert.throws(() => parseArgs(["--out="]), /缺少值/);
});

test("validateCatalogs 按固定类别顺序排序并拒绝重复 id", () => {
	const catalogs = validateCatalogs(sampleCatalogs());
	assert.deepEqual(
		catalogs.map((item) => item.category),
		["functional", "security"],
	);

	const duplicated = sampleCatalogs();
	duplicated[1].cases.push({ ...duplicated[1].cases[0] });
	assert.throws(() => validateCatalogs(duplicated), /用例 id 重复/);
});

test("validateCatalogs 拒绝未知类别与非法检查脚本", () => {
	const badCategory = sampleCatalogs();
	badCategory[0].category = "unknown";
	assert.throws(() => validateCatalogs(badCategory), /未知类别/);

	const badScript = sampleCatalogs();
	badScript[0].cases[0].verify.script = "../escape.mjs";
	assert.throws(() => validateCatalogs(badScript), /check\.script/);
});

test("filterCatalogs 按类别和用例过滤，未知值报错", () => {
	const catalogs = validateCatalogs(sampleCatalogs());
	assert.deepEqual(
		filterCatalogs(catalogs, { categories: ["security"] }).map((item) => item.category),
		["security"],
	);
	assert.deepEqual(
		filterCatalogs(catalogs, { cases: ["fn-manual"] }).flatMap((item) => item.cases.map((c) => c.id)),
		["fn-manual"],
	);
	assert.throws(() => filterCatalogs(catalogs, { categories: ["nope"] }), /未知类别/);
	assert.throws(() => filterCatalogs(catalogs, { cases: ["nope"] }), /未知用例/);
});

test("classifyCommandResult 区分通过与失败", () => {
	assert.equal(classifyCommandResult({ exitCode: 0 }).status, "passed");
	assert.equal(classifyCommandResult({ exitCode: 1, stderr: "boom" }).status, "failed");
	assert.equal(classifyCommandResult({ exitCode: 0, timedOut: true }).status, "failed");
});

test("classifyCommandResult 识别跳过标记与缺少命令", () => {
	const skipped = classifyCommandResult({
		exitCode: 0,
		stdout: "--- SKIP: TestSomething\nPASS",
		skipMarker: "--- SKIP:",
	});
	assert.equal(skipped.status, "unverified");

	const missing = classifyCommandResult({ spawnError: { code: "ENOENT", message: "not found" } });
	assert.equal(missing.status, "unverified");

	const crashed = classifyCommandResult({ spawnError: { code: "EACCES", message: "denied" } });
	assert.equal(crashed.status, "failed");
});

test("parseKnowledge 解析 frontmatter 并校验必填字段", () => {
	const entry = parseKnowledge("---\ncase: cq-biome\ntitle: 基线告警\n---\n\n正文", "cq-biome-a.md");
	assert.deepEqual(entry, { file: "cq-biome-a.md", case: "cq-biome", title: "基线告警" });

	assert.throws(() => parseKnowledge("没有 frontmatter", "x.md"), /缺少 frontmatter/);
	assert.throws(() => parseKnowledge("---\ntitle: 缺 case\n---\n", "x.md"), /缺少 case/);
});

test("buildReport 汇总分类计数并关联修复经验", () => {
	const catalogs = validateCatalogs(sampleCatalogs());
	const startedAt = "2026-01-01T00:00:00.000Z";
	const report = buildReport({
		catalogs,
		resultsByCase: new Map([
			[
				"fn-unit",
				{
					status: "passed",
					reason: "退出码 0",
					evidence: "ok",
					durationMs: 10,
					tests: [
						{ id: "go:x:TestA", status: "passed" },
						{ id: "go:x:TestB", status: "unverified" },
					],
				},
			],
			["fn-manual", { status: "unverified", reason: "人工用例", evidence: "", durationMs: 0 }],
			["sec-audit", { status: "failed", reason: "高危 2", evidence: "advisory", durationMs: 20 }],
		]),
		knowledge: [{ file: "sec-audit-fix.md", case: "sec-audit", title: "升级依赖" }],
		startedAt,
		durationMs: 1234,
	});
	assert.deepEqual(report.summary.byCategory.functional, {
		name: "功能",
		total: 2,
		passed: 1,
		failed: 0,
		unverified: 1,
	});
	assert.equal(report.summary.failed, 1);
	assert.deepEqual(report.summary.detail, { total: 2, passed: 1, failed: 0, unverified: 1 });
	assert.equal(report.knowledgeTotal, 1);
	const functionalCase = report.categories.find((item) => item.category === "functional").cases[0];
	assert.equal(functionalCase.tests.length, 2);
	assert.equal(functionalCase.tests[0].id, "go:x:TestA");
	const secCase = report.categories.find((item) => item.category === "security").cases[0];
	assert.deepEqual(secCase.knowledge, [{ file: "sec-audit-fix.md", title: "升级依赖" }]);

	const markdown = renderMarkdown(report);
	assert.match(markdown, /检查项结果：通过 1 \/ 失败 1 \/ 未验证 1/);
	assert.match(markdown, /测试用例：通过 1 \/ 失败 0 \/ 未验证 1（共 2 条）/);
	assert.match(markdown, /\[安全\] 依赖审计/);
	assert.match(markdown, /quality\/knowledge\/sec-audit-fix\.md/);
	assert.match(markdown, /人工用例/);
});

test("renderMarkdown 对没有经验的失败项给出补充提示", () => {
	const catalogs = validateCatalogs(sampleCatalogs());
	const report = buildReport({
		catalogs,
		resultsByCase: new Map([
			["fn-unit", { status: "passed", reason: "退出码 0", evidence: "", durationMs: 0 }],
			["fn-manual", { status: "passed", reason: "人工确认", evidence: "", durationMs: 0 }],
			["sec-audit", { status: "failed", reason: "高危 1", evidence: "advisory", durationMs: 0 }],
		]),
		startedAt: "2026-01-01T00:00:00.000Z",
		durationMs: 10,
	});
	const markdown = renderMarkdown(report);
	assert.match(markdown, /修复经验：暂无/);
	assert.match(markdown, /quality\/knowledge\/README\.md/);
});

test("renderMarkdown 在全部通过时给出明确的无失败说明", () => {
	const catalogs = validateCatalogs(sampleCatalogs());
	const report = buildReport({
		catalogs,
		resultsByCase: new Map([
			["fn-unit", { status: "passed", reason: "退出码 0", evidence: "", durationMs: 0 }],
			["fn-manual", { status: "passed", reason: "人工确认", evidence: "", durationMs: 0 }],
			["sec-audit", { status: "passed", reason: "高危 0", evidence: "", durationMs: 0 }],
		]),
		startedAt: "2026-01-01T00:00:00.000Z",
		durationMs: 10,
	});
	const markdown = renderMarkdown(report);
	assert.match(markdown, /## 失败项（需处理）\n\n无/);
	assert.match(markdown, /暂无经验记录/);
});

test("buildReport 对缺少执行结果的用例补未验证默认值", () => {
	const catalogs = validateCatalogs(sampleCatalogs());
	const report = buildReport({
		catalogs,
		resultsByCase: new Map([
			["fn-unit", { status: "passed", reason: "退出码 0", evidence: "", durationMs: 5, tests: [] }],
		]),
		startedAt: "2026-01-01T00:00:00.000Z",
		durationMs: 5,
	});
	const manual = report.categories
		.find((item) => item.category === "functional")
		.cases.find((c) => c.id === "fn-manual");
	assert.deepEqual(
		{
			status: manual.status,
			reason: manual.reason,
			evidence: manual.evidence,
			metrics: manual.metrics,
			durationMs: manual.durationMs,
			tests: manual.tests,
			knowledge: manual.knowledge,
		},
		{
			status: "unverified",
			reason: "未执行",
			evidence: "",
			metrics: null,
			durationMs: 0,
			tests: [],
			knowledge: [],
		},
	);
	assert.deepEqual(report.summary, {
		total: 3,
		passed: 1,
		failed: 0,
		unverified: 2,
		detail: { total: 0, passed: 0, failed: 0, unverified: 0 },
		byCategory: {
			functional: { name: "功能", total: 2, passed: 1, failed: 0, unverified: 1 },
			security: { name: "安全", total: 1, passed: 0, failed: 0, unverified: 1 },
		},
	});
});

test("parseKnowledge 支持 CRLF 与缺省标题", () => {
	assert.deepEqual(parseKnowledge("---\r\ncase: cq-biome\r\n---\r\n正文", "fix-a.md"), {
		file: "fix-a.md",
		case: "cq-biome",
		title: "fix-a",
	});
	assert.throws(() => parseKnowledge("---\ncase: x\n正文", "x.md"), /缺少 frontmatter/);
});

test("validateCatalogs 校验用例字段、类别重复与 verify 配置", () => {
	const missingField = sampleCatalogs();
	delete missingField[0].cases[0].checks;
	assert.throws(() => validateCatalogs(missingField), /缺少字段 checks/);

	const duplicateCategory = [
		...sampleCatalogs(),
		{
			category: "security",
			name: "安全二",
			standard: "标准",
			cases: [{ id: "sec-b", title: "用例", checks: "检查", standard: "标准", verify: { kind: "manual" } }],
		},
	];
	assert.throws(() => validateCatalogs(duplicateCategory), /类别重复/);

	const badKind = sampleCatalogs();
	badKind[0].cases[0].verify = { kind: "run" };
	assert.throws(() => validateCatalogs(badKind), /verify\.kind/);

	const missingCmd = sampleCatalogs();
	missingCmd[1].cases[0].verify = { kind: "command" };
	assert.throws(() => validateCatalogs(missingCmd), /缺少 cmd/);

	const invalidScript = sampleCatalogs();
	invalidScript[0].cases[0].verify = { kind: "check", script: "Audit.MJS" };
	assert.throws(() => validateCatalogs(invalidScript), /check\.script/);
});

test("parseArgs 支持重复类别与等号形式并拒绝空列表", () => {
	const options = parseArgs([
		"--category=functional,security",
		"--category",
		"ux",
		"--case=fn-unit",
		"--case",
		"sec-audit",
	]);
	assert.deepEqual(options.categories, ["functional", "security", "ux"]);
	assert.deepEqual(options.cases, ["fn-unit", "sec-audit"]);
	assert.throws(() => parseArgs(["--category="]), /不能为空/);
	assert.throws(() => parseArgs(["--case= , "]), /不能为空/);
});

test("countStatuses 统计三种状态与总数", () => {
	assert.deepEqual(
		countStatuses([{ status: "passed" }, { status: "failed" }, { status: "passed" }, { status: "unverified" }]),
		{ total: 4, passed: 2, failed: 1, unverified: 1 },
	);
	assert.deepEqual(countStatuses([]), { total: 0, passed: 0, failed: 0, unverified: 0 });
});

test("renderMarkdown 截断长证据并转义表格竖线", () => {
	const catalogs = validateCatalogs(sampleCatalogs());
	const longEvidence = "x".repeat(1500);
	const report = buildReport({
		catalogs,
		resultsByCase: new Map([
			["fn-unit", { status: "passed", reason: "退出码 0", evidence: "", durationMs: 0, tests: [] }],
			["fn-manual", { status: "unverified", reason: "含|竖线", evidence: "", durationMs: 0, tests: [] }],
			[
				"sec-audit",
				{
					status: "failed",
					reason: "高危 1",
					evidence: longEvidence,
					durationMs: 0,
					tests: [
						{ id: "go:x:TestA", status: "passed" },
						{ id: "go:x:TestB", status: "failed" },
					],
				},
			],
		]),
		startedAt: "2026-01-01T00:00:00.000Z",
		durationMs: 0,
	});
	const markdown = renderMarkdown(report);
	assert.match(markdown, new RegExp(`${"x".repeat(1200)}…`));
	assert.equal(markdown.includes("x".repeat(1201)), false);
	assert.match(markdown, /含\\\|竖线/);
	assert.match(markdown, /测试明细：通过 1 \/ 失败 1 \/ 未验证 0/);
	assert.match(markdown, /失败测试：go:x:TestB/);
});
