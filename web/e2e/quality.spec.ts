import { expect, type Page, test } from "@playwright/test";

const ok = (data: unknown) => ({
	status: 200,
	contentType: "application/json",
	body: JSON.stringify({ code: 0, message: "OK", data }),
});

async function mockShell(page: Page, perms: string[] | null = null) {
	await page.route("**/api/v1/auth/session", (route) =>
		route.fulfill(ok({ id: "u1", name: "测试管理员", email: "admin@example.com" })),
	);
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "质量管理" })));
	await page.route("**/api/v1/menus/mine", (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "quality-menu",
						parentId: null,
						name: "质量管理",
						path: "/quality",
						icon: "shield-check",
						sort: 1,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
				],
				perms,
			}),
		),
	);
	await page.route("**/api/v1/params/**", (route) => route.fulfill(ok({ value: "rail" })));
	await page.route("**/api/v1/notices**", (route) => route.fulfill(ok({ items: [], unread: 0 })));
	await page.route("**/api/v1/task-actions/badge", (route) => route.fulfill(ok({ pending: 0, dueSoon: 0, overdue: 0 })));
	await page.route("**/api/v1/auth/profile", (route) =>
		route.fulfill(
			ok({
				id: "u1",
				name: "测试管理员",
				email: "admin@example.com",
				phone: null,
				image: null,
				emailVerified: true,
				isAdmin: true,
				roles: [],
				departments: [],
				createdAt: null,
				updatedAt: null,
			}),
		),
	);
}

const categories = [
	{
		category: "functional",
		name: "功能",
		standard: "核心场景符合预期",
		total: 2,
		passed: 1,
		failed: 0,
		inventoryTotal: 1,
		unverified: 1,
		cases: [
			{
				id: "fn-web-unit",
				title: "前端纯逻辑单测",
				checks: "web/src/lib 纯函数",
				standard: "0 失败",
				latestStatus: "passed",
				latestReason: "退出码 0",
			},
			{
				id: "fn-manual",
				title: "人工场景",
				checks: "按业务场景走查",
				standard: "流程可达",
				latestStatus: "unverified",
				latestReason: "人工用例",
			},
		],
	},
	{
		category: "security",
		name: "安全",
		standard: "新增高危漏洞为 0",
		total: 1,
		passed: 0,
		failed: 1,
		inventoryTotal: 0,
		unverified: 0,
		cases: [
			{
				id: "sec-audit",
				title: "依赖漏洞审计",
				checks: "pnpm audit --prod",
				standard: "新增高危 = 0",
				latestStatus: "failed",
				latestReason: "新增高危漏洞 = 1",
			},
		],
	},
	{
		category: "permission",
		name: "权限",
		standard: "越权为 0",
		total: 1,
		passed: 1,
		failed: 0,
		inventoryTotal: 1,
		unverified: 0,
		cases: [
			{
				id: "perm-unit",
				title: "权限模型单测",
				checks: "权限码匹配",
				standard: "全部通过",
				latestStatus: "passed",
				latestReason: "退出码 0",
			},
		],
	},
	{
		category: "performance",
		name: "性能",
		standard: "首屏 JS 受控",
		total: 1,
		passed: 1,
		failed: 0,
		inventoryTotal: 0,
		unverified: 0,
		cases: [
			{
				id: "perf-bundle",
				title: "首屏 JS 体积",
				checks: "构建产物统计",
				standard: "≤ 2 MB",
				latestStatus: "passed",
				latestReason: "492.7 KB",
			},
		],
	},
	{
		category: "code-quality",
		name: "代码质量",
		standard: "0 error",
		total: 1,
		passed: 1,
		failed: 0,
		inventoryTotal: 1,
		unverified: 0,
		cases: [
			{
				id: "cq-typecheck",
				title: "类型检查",
				checks: "tsc --noEmit",
				standard: "0 错误",
				latestStatus: "passed",
				latestReason: "退出码 0",
			},
		],
	},
	{
		category: "ux",
		name: "用户体验",
		standard: "关键页面可用",
		total: 1,
		passed: 1,
		failed: 0,
		inventoryTotal: 1,
		unverified: 0,
		cases: [
			{
				id: "ux-e2e-baseline",
				title: "基础体验",
				checks: "Playwright 检查",
				standard: "无横向滚动",
				latestStatus: "passed",
				latestReason: "通过",
			},
		],
	},
];

const inventory = [
	{
		id: "go:stacktpl/server/internal/library/perm:TestMatches",
		category: "permission",
		source: "go",
		file: "server/internal/library/perm/perm_test.go",
		name: "TestMatches",
		title: "校验权限码通配匹配规则",
		latestStatus: "passed",
		runCount: 3,
		failCount: 1,
	},
	{
		id: "web:web/src/lib/time.test.ts:本地日期转 ISO 上下界",
		category: "functional",
		source: "web",
		file: "web/src/lib/time.test.ts",
		name: "本地日期转 ISO 上下界",
		title: "本地日期转 ISO 上下界",
		latestStatus: "passed",
		runCount: 2,
		failCount: 0,
	},
	{
		id: "go:stacktpl/server/internal/library/schema:TestUnifiedSchema",
		category: "code-quality",
		source: "go",
		file: "server/internal/library/schema/schema_test.go",
		name: "TestUnifiedSchema",
		title: "数据库结构统一守卫",
		latestStatus: "unverified",
		runCount: 1,
		failCount: 0,
	},
	{
		id: "e2e:web/e2e/quality.spec.ts:质量管理页展示用例、报告、经验并支持手动运行",
		category: "ux",
		source: "e2e",
		file: "web/e2e/quality.spec.ts",
		name: "质量管理页展示用例、报告、经验并支持手动运行",
		title: "质量管理页展示用例、报告、经验并支持手动运行",
		latestStatus: "passed",
		runCount: 1,
		failCount: 0,
	},
];

const report = {
	generatedAt: "2026-12-25T08:00:00.000Z",
	durationMs: 45000,
	summary: {
		total: 7,
		passed: 5,
		failed: 1,
		unverified: 1,
		detail: { total: 6, passed: 5, failed: 0, unverified: 1 },
		byCategory: {},
	},
	knowledgeTotal: 1,
	categories: categories.map((category) => ({
		category: category.category,
		name: category.name,
		standard: category.standard,
		total: category.total,
		passed: category.passed,
		failed: category.failed,
		unverified: category.unverified,
		cases: category.cases.map((item) => ({
			id: item.id,
			title: item.title,
			checks: item.checks,
			standard: item.standard,
			status: item.latestStatus,
			reason: item.latestReason,
			evidence: item.id === "sec-audit" ? "[high] demo-pkg@1.0.0: demo advisory (#1)" : "",
			durationMs: 100,
			knowledge: item.id === "sec-audit" ? [{ file: "sec-audit-baseline.md", title: "存量基线" }] : [],
			tests:
				item.id === "fn-web-unit"
					? [{ id: "web:web/src/lib/time.test.ts:本地日期转 ISO 上下界", status: "passed" }]
					: [],
		})),
	})),
};

const latestRun = {
	id: "run-1",
	triggerScope: "all",
	runStatus: "failed",
	totalCount: 7,
	passedCount: 5,
	failedCount: 1,
	unverifiedCount: 1,
	testTotalCount: 6,
	testPassedCount: 5,
	testFailedCount: 0,
	testUnverifiedCount: 1,
	durationMs: 45000,
	errorMessage: "",
	startedAt: "2026-12-25T08:00:00.000Z",
	finishedAt: "2026-12-25T08:00:45.000Z",
	status: 1,
	progressTotal: 32,
	progressDone: 32,
	currentCaseId: "",
	currentCaseCategory: "",
	currentCaseTitle: "",
	progressDetail: "",
	createdAt: null,
	updatedAt: null,
};

test("质量管理页展示用例、报告、经验并支持手动运行", async ({ page }) => {
	const errors: string[] = [];
	page.on("pageerror", (error) => errors.push(error.message));
	await mockShell(page);

	let runBody: { categories?: string[]; cases?: string[] } | null = null;
	let newRunStarted = false;
	let runNewPolls = 0;
	await page.route("**/api/v1/quality/**", async (route) => {
		const request = route.request();
		const url = new URL(request.url());
		const path = url.pathname;
		if (path === "/api/v1/quality/catalog") {
			return route.fulfill(ok({ categories, inventory, inventoryTotal: inventory.length, knowledgeTotal: 1, latestRun }));
		}
		if (path === "/api/v1/quality/knowledge") {
			return route.fulfill(
				ok({
					rows: [
						{
							file: "sec-audit-baseline.md",
							case: "sec-audit",
							title: "依赖漏洞存量用 baseline",
							content: "---\ncase: sec-audit\ntitle: 依赖漏洞存量用 baseline\n---\n\n## 现象\n\n演示内容",
						},
					],
				}),
			);
		}
		if (path === "/api/v1/quality/runs" && request.method() === "POST") {
			runBody = request.postDataJSON() as { categories?: string[]; cases?: string[] };
			newRunStarted = true;
			return route.fulfill(
				ok({
					...latestRun,
					id: "run-new",
					triggerScope: `categories:${(runBody.categories ?? []).join(",")}`,
					runStatus: "running",
					finishedAt: null,
					report: undefined,
				}),
			);
		}
		if (path === "/api/v1/quality/runs") {
			const rows = newRunStarted
				? [
						{
							...latestRun,
							id: "run-new",
							runStatus: "running",
							progressTotal: 32,
							progressDone: 5,
							currentCaseId: "fn-go-test",
							currentCaseCategory: "功能",
							currentCaseTitle: "Go 测试套件",
							progressDetail: "Go 测试已执行 120/495 个",
							finishedAt: null,
						},
					]
				: [latestRun];
			return route.fulfill(ok({ rows, total: rows.length }));
		}
		if (path === "/api/v1/quality/runs/run-1") {
			return route.fulfill(ok({ ...latestRun, report }));
		}
		if (path === "/api/v1/quality/runs/run-new") {
			if (!newRunStarted) {
				return route.fulfill(ok({ ...latestRun, id: "run-new", runStatus: "running" }));
			}
			runNewPolls += 1;
			if (runNewPolls === 1) {
				return route.fulfill(
					ok({
						...latestRun,
						id: "run-new",
						runStatus: "running",
						progressTotal: 32,
						progressDone: 5,
						triggerScope: "categories:functional,security",
						currentCaseId: "fn-go-test",
						currentCaseCategory: "功能",
						currentCaseTitle: "Go 测试套件",
						progressDetail: "Go 测试已执行 120/495 个",
						finishedAt: null,
					}),
				);
			}
			return route.fulfill(
				ok({
					...latestRun,
					id: "run-new",
					runStatus: "success",
					triggerScope: "categories:functional,security",
					report: {
						...report,
						summary: {
							total: 2,
							passed: 2,
							failed: 0,
							unverified: 0,
							detail: { total: 2, passed: 2, failed: 0, unverified: 0 },
							byCategory: {},
						},
					},
				}),
			);
		}
		return route.fulfill({ status: 404, contentType: "application/json", body: "{}" });
	});

	await page.goto("/quality");
	await expect(page.getByRole("heading", { name: "质量管理", exact: true })).toBeVisible();
	await expect(page.getByRole("tab", { name: /测试用例/ })).toBeVisible();
	await expect(page.getByText("校验权限码通配匹配规则", { exact: true })).toBeVisible();
	await expect(page.getByText("本地日期转 ISO 上下界", { exact: true })).toBeVisible();
	await expect(page.getByRole("columnheader", { name: "运行次数" })).toBeVisible();
	await expect(page.getByRole("columnheader", { name: "失败次数" })).toBeVisible();
	const matchedRow = page.getByRole("row", { name: /校验权限码通配匹配规则/ });
	await expect(matchedRow.getByText("3", { exact: true })).toBeVisible();
	await expect(matchedRow.getByText("1", { exact: true })).toBeVisible();
	await expect(page.getByText("前端纯逻辑单测")).toHaveCount(0);
	await expect(page.getByText("依赖漏洞审计")).toHaveCount(0);
	const pagination = page.getByRole("navigation", { name: "分页" });
	await expect(pagination.getByText("共 4 条", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: "查看全部类别" })).toHaveCount(0);

	await page.getByRole("button", { name: "筛选类别：功能" }).click();
	await expect(page.getByText("校验权限码通配匹配规则", { exact: true })).toHaveCount(0);
	await expect(page.getByText("本地日期转 ISO 上下界", { exact: true })).toBeVisible();
	await expect(pagination.getByText("共 1 条", { exact: true })).toBeVisible();
	await page.getByRole("button", { name: "筛选类别：功能" }).click();
	await expect(pagination.getByText("共 4 条", { exact: true })).toBeVisible();

	const inventorySearch = page.getByPlaceholder("搜索测试目的、文件、用例 ID 或原始名称");
	await inventorySearch.fill("TestMatches");
	await expect(page.getByText("校验权限码通配匹配规则", { exact: true })).toBeVisible();
	await expect(pagination.getByText("共 1 条", { exact: true })).toBeVisible();
	await inventorySearch.fill("");
	await expect(pagination.getByText("共 4 条", { exact: true })).toBeVisible();

	await page.getByRole("tab", { name: /质量检查项/ }).click();
	await expect(page.getByText("前端纯逻辑单测")).toBeVisible();
	await expect(page.getByText("依赖漏洞审计")).toBeVisible();
	await expect(page.getByText("校验权限码通配匹配规则", { exact: true })).toHaveCount(0);
	await expect(pagination.getByText("共 7 条", { exact: true })).toBeVisible();
	await page.getByRole("button", { name: "筛选类别：功能" }).click();
	await expect(page.getByText("依赖漏洞审计")).toHaveCount(0);
	await expect(pagination.getByText("共 2 条", { exact: true })).toBeVisible();
	await page.getByRole("button", { name: "筛选类别：功能" }).click();
	await expect(pagination.getByText("共 7 条", { exact: true })).toBeVisible();

	await page.getByRole("tab", { name: "运行记录" }).click();
	await expect(page.getByText("有失败")).toBeVisible();
	await page.getByRole("button", { name: "报告" }).first().click();
	await expect(page.getByRole("heading", { name: "测试报告" })).toBeVisible();
	const reportDialog = page.getByRole("dialog");
	await expect(reportDialog.getByText("测试用例", { exact: true })).toBeVisible();
	await expect(reportDialog.getByText("质量检查项", { exact: true })).toBeVisible();
	await expect(reportDialog.getByText(/未验证 = 人工确认项或环境跳过项/)).toBeVisible();
	await expect(page.getByText("新增高危漏洞 = 1").first()).toBeVisible();
	await expect(page.getByText("[high] demo-pkg@1.0.0").first()).toBeVisible();
	await expect(page.getByText(/测试明细：通过 1/).first()).toBeVisible();
	await page.getByRole("button", { name: "关闭" }).last().click();

	await page.getByRole("tab", { name: /修复经验/ }).click();
	await expect(page.getByText("依赖漏洞存量用 baseline")).toBeVisible();
	await page.getByRole("button", { name: "查看" }).first().click();
	await expect(page.getByText("## 现象")).toBeVisible();
	await page.getByRole("button", { name: "关闭" }).last().click();

	await page.getByRole("button", { name: /运行测试/ }).click();
	await expect(page.getByRole("heading", { name: "运行测试" })).toBeVisible();
	await expect(page.getByText("功能（1 条测试用例）")).toBeVisible();
	await expect(page.getByText(/标准：核心场景符合预期 · 含 2 项质量检查项/)).toBeVisible();
	await page.getByRole("button", { name: "开始运行" }).click();
	await expect.poll(() => runBody?.categories?.length ?? 0).toBe(6);
	await expect(page.getByRole("heading", { name: "测试报告" })).toBeVisible();
	await expect(page.getByText("类别：功能、安全 · 45.0 s")).toBeVisible();
	await expect(page.getByText("正在运行：Go 测试套件")).toBeVisible();
	const progressBanner = page.locator('[data-slot="quality-progress-banner"]');
	await expect(progressBanner).toBeVisible();
	await expect(progressBanner.getByText("正在运行测试")).toBeVisible();
	await expect(progressBanner.getByText("5/32 · 16%")).toBeVisible();
	await expect(progressBanner.getByRole("progressbar", { name: "测试进度" })).toBeVisible();
	await expect(page.getByText("5/32", { exact: true })).toBeVisible();
	await expect(page.getByRole("dialog").getByText("Go 测试已执行 120/495 个")).toBeVisible();
	await expect(page.getByRole("dialog").getByRole("progressbar", { name: "测试进度" })).toBeVisible();
	await expect(page.getByText("共 2 条").first()).toBeVisible({ timeout: 10_000 });
	expect(errors).toEqual([]);
});

test("质量管理页展示运行进度、异常状态与运行弹窗勾选", async ({ page }) => {
	const errors: string[] = [];
	page.on("pageerror", (error) => errors.push(error.message));
	await mockShell(page);

	const runningRow = {
		...latestRun,
		id: "run-running",
		runStatus: "running",
		triggerScope: "all",
		totalCount: 0,
		passedCount: 0,
		failedCount: 0,
		unverifiedCount: 0,
		testTotalCount: 0,
		testPassedCount: 0,
		testFailedCount: 0,
		testUnverifiedCount: 0,
		durationMs: 0,
		errorMessage: "",
		progressTotal: 4,
		progressDone: 2,
		currentCaseId: "",
		currentCaseCategory: "",
		currentCaseTitle: "",
		progressDetail: "",
		finishedAt: null,
	};
	const errorRow = {
		...latestRun,
		id: "run-error",
		runStatus: "error",
		triggerScope: "cases:fn-web-unit,fn-manual,perm-unit,cq-typecheck",
		totalCount: 0,
		passedCount: 0,
		failedCount: 0,
		unverifiedCount: 0,
		testTotalCount: 0,
		testPassedCount: 0,
		testFailedCount: 0,
		testUnverifiedCount: 0,
		durationMs: 0,
		errorMessage: "node 不存在",
		progressTotal: 0,
		progressDone: 0,
		currentCaseId: "",
		currentCaseCategory: "",
		currentCaseTitle: "",
		progressDetail: "",
		finishedAt: null,
	};
	const noReportRow = {
		...latestRun,
		id: "run-empty",
		runStatus: "success",
		triggerScope: "categories:functional,security",
		totalCount: 0,
		passedCount: 0,
		failedCount: 0,
		unverifiedCount: 0,
		testTotalCount: 2,
		testPassedCount: 1,
		testFailedCount: 1,
		testUnverifiedCount: 0,
		durationMs: 1200,
		errorMessage: "",
		progressTotal: 0,
		progressDone: 0,
		currentCaseId: "",
		currentCaseCategory: "",
		currentCaseTitle: "",
		progressDetail: "",
		finishedAt: "2026-12-25T08:00:01.000Z",
	};
	const rows = [runningRow, errorRow, noReportRow];

	await page.route("**/api/v1/quality/**", (route) => {
		const path = new URL(route.request().url()).pathname;
		if (path === "/api/v1/quality/catalog") {
			return route.fulfill(ok({ categories, inventory, inventoryTotal: inventory.length, knowledgeTotal: 0, latestRun }));
		}
		if (path === "/api/v1/quality/knowledge") {
			return route.fulfill(ok({ rows: [] }));
		}
		if (path === "/api/v1/quality/runs") {
			return route.fulfill(ok({ rows, total: rows.length }));
		}
		if (path === "/api/v1/quality/runs/run-error") {
			return route.fulfill(ok({ ...errorRow, report: undefined }));
		}
		if (path === "/api/v1/quality/runs/run-empty") {
			return route.fulfill(ok({ ...noReportRow, report: undefined }));
		}
		return route.fulfill({ status: 404, contentType: "application/json", body: "{}" });
	});

	await page.goto("/quality");
	await expect(page.getByRole("heading", { name: "质量管理", exact: true })).toBeVisible();
	const banner = page.locator('[data-slot="quality-progress-banner"]');
	await expect(banner).toBeVisible();
	await expect(banner.getByText("正在运行测试")).toBeVisible();
	await expect(banner.getByText("2/4 · 50%")).toBeVisible();
	await expect(banner.getByText("准备中…")).toBeVisible();
	await expect(banner.getByRole("progressbar", { name: "测试进度" })).toBeVisible();

	await page.getByRole("tab", { name: "运行记录" }).click();
	await expect(page.getByText("运行中", { exact: true })).toBeVisible();
	await expect(page.getByText("执行异常", { exact: true })).toBeVisible();
	await expect(page.getByText("用例：fn-web-unit、fn-manual、perm-unit…", { exact: true })).toBeVisible();
	await expect(page.getByText("2/4 · 准备中")).toBeVisible();
	await expect(page.getByText(/测试用例（共 2 条）.*检查项 0\/0\/0/)).toBeVisible();

	await page.getByRole("row", { name: /执行异常/ }).getByRole("button", { name: "报告" }).click();
	const errorDialog = page.getByRole("dialog");
	await expect(errorDialog.getByRole("heading", { name: "测试报告" })).toBeVisible();
	await expect(errorDialog.getByText("执行异常：node 不存在")).toBeVisible();
	await expect(errorDialog.getByText("用例：fn-web-unit、fn-manual、perm-unit… · -")).toBeVisible();
	await page.getByRole("button", { name: "关闭" }).last().click();
	await expect(page.getByRole("dialog")).toBeHidden();

	await page.getByRole("row", { name: /类别：功能、安全/ }).getByRole("button", { name: "报告" }).click();
	const emptyDialog = page.getByRole("dialog");
	await expect(emptyDialog.getByRole("heading", { name: "测试报告" })).toBeVisible();
	await expect(emptyDialog.getByText("类别：功能、安全 · 1.2 s")).toBeVisible();
	await expect(emptyDialog.getByText("本次运行没有报告数据。")).toBeVisible();
	await page.getByRole("button", { name: "关闭" }).last().click();
	await expect(page.getByRole("dialog")).toBeHidden();

	await page.getByRole("tab", { name: /修复经验/ }).click();
	await expect(page.getByText("暂无修复经验；修复失败项后按 quality/knowledge/README.md 追加一条")).toBeVisible();

	await page.getByRole("button", { name: /运行测试/ }).click();
	await expect(page.getByRole("heading", { name: "运行测试" })).toBeVisible();
	const allCheckbox = page.locator("#quality-run-all");
	await expect(allCheckbox).toBeChecked();
	await page.locator('label[for="quality-run-functional"]').click();
	await expect(allCheckbox).not.toBeChecked();
	await expect(page.getByRole("button", { name: "开始运行" })).toBeEnabled();
	for (const key of ["permission", "security", "performance", "code-quality", "ux"]) {
		await page.locator(`label[for="quality-run-${key}"]`).click();
	}
	await expect(page.getByRole("button", { name: "开始运行" })).toBeDisabled();
	await page.locator('label[for="quality-run-all"]').click();
	await expect(allCheckbox).toBeChecked();
	await expect(page.getByRole("button", { name: "开始运行" })).toBeEnabled();
	await page.getByRole("button", { name: "取消" }).click();
	await expect(page.getByRole("heading", { name: "运行测试" })).toBeHidden();
	expect(errors).toEqual([]);
});

test("质量管理页无运行权限时隐藏运行测试入口", async ({ page }) => {
	const errors: string[] = [];
	page.on("pageerror", (error) => errors.push(error.message));
	await mockShell(page, []);

	await page.route("**/api/v1/quality/**", (route) => {
		const path = new URL(route.request().url()).pathname;
		if (path === "/api/v1/quality/catalog") {
			return route.fulfill(
				ok({ categories, inventory, inventoryTotal: inventory.length, knowledgeTotal: 0, latestRun: null }),
			);
		}
		if (path === "/api/v1/quality/runs") {
			return route.fulfill(ok({ rows: [], total: 0 }));
		}
		if (path === "/api/v1/quality/knowledge") {
			return route.fulfill(ok({ rows: [] }));
		}
		return route.fulfill({ status: 404, contentType: "application/json", body: "{}" });
	});

	await page.goto("/quality");
	await expect(page.getByRole("heading", { name: "质量管理", exact: true })).toBeVisible();
	await expect(page.getByText("校验权限码通配匹配规则", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /运行测试/ })).toHaveCount(0);
	await expect(page.getByText("6 类标准 · 7 项检查")).toBeVisible();
	await expect(page.getByText("尚未运行").first()).toBeVisible();
	await page.getByRole("tab", { name: "运行记录" }).click();
	await expect(page.getByText("还没有运行记录，点击右上角「运行测试」")).toBeVisible();
	expect(errors).toEqual([]);
});
