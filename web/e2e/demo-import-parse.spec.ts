import { expect, type Page, test } from "@playwright/test";

const ok = (data: unknown) => ({
	status: 200,
	contentType: "application/json",
	body: JSON.stringify({ code: 0, message: "OK", data }),
});

async function mockShell(page: Page) {
	await page.route("**/api/v1/auth/session", (route) =>
		route.fulfill(ok({ id: "u1", name: "测试管理员", email: "admin@example.com" })),
	);
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "导入解析" })));
	await page.route("**/api/v1/menus/mine", (route) =>
		route.fulfill(ok({ rows: [], perms: null })),
	);
	await page.route("**/api/v1/params/**", (route) => route.fulfill(ok({ value: "20" })));
	await page.route("**/api/v1/notices**", (route) => route.fulfill(ok({ items: [], unread: 0 })));
	await page.route("**/api/v1/task-actions/badge", (route) =>
		route.fulfill(ok({ pending: 0, dueSoon: 0, overdue: 0 })),
	);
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

const PARSE_RESULT = {
	sessionId: "s1",
	fileName: "sample.xlsx",
	fileSize: 1024,
	sheets: [
		{
			index: 0,
			name: "明细",
			hidden: false,
			rowCount: 3,
			columnCount: 2,
			included: true,
			headerStartRow: 1,
			headerEndRow: 1,
			dataStartRow: 2,
			fillMerged: false,
			confidence: "high",
			reasons: [],
			headers: ["姓名", "金额"],
			summary: false,
		},
	],
};

const DATASET_VIEW = {
	datasetId: "d1",
	fileName: "sample.xlsx",
	fileSize: 1024,
	createdAt: "2026-01-01T10:00:00Z",
	report: {
		sheetTotal: 1,
		sheetIncluded: 1,
		rowTotal: 2,
		blankRows: 0,
		summaryRows: 0,
		warningCount: 0,
		durationMs: 12,
		warnings: [],
	},
	sheets: [
		{
			index: 0,
			name: "明细",
			rowCount: 3,
			columns: [
				{ key: "c0", label: "姓名" },
				{ key: "c1", label: "金额" },
			],
			profiles: [],
		},
	],
	activeSheetIndex: 0,
	confirmed: false,
	merged: false,
	rows: [
		{ excelRow: 2, cells: [{ text: "张三" }, { text: "100" }], flags: [] },
		{ excelRow: 3, cells: [{ text: "李四" }, { text: "200" }], flags: [] },
	],
	page: 1,
	pageSize: 20,
	totalRows: 2,
};

test("导入解析页可上传工作簿、生成预览并确认导入", async ({ page }) => {
	await mockShell(page);
	let confirmed = false;
	await page.route("**/api/v1/import-parse/**", (route) => {
		const request = route.request();
		const pathname = new URL(request.url()).pathname;
		if (request.method() === "POST" && pathname === "/api/v1/import-parse/sessions") {
			return route.fulfill(ok(PARSE_RESULT));
		}
		if (request.method() === "POST" && pathname.endsWith("/previews")) {
			return route.fulfill(ok(DATASET_VIEW));
		}
		if (request.method() === "POST" && pathname.endsWith("/confirms")) {
			confirmed = true;
			return route.fulfill(ok({ ...DATASET_VIEW, confirmed: true }));
		}
		if (request.method() === "POST" && pathname.endsWith("/exports")) {
			return route.fulfill(ok({ fileBase64: "", fileName: "sample.xlsx" }));
		}
		if (pathname.includes("/datasets/")) {
			return route.fulfill(ok(confirmed ? { ...DATASET_VIEW, confirmed: true } : DATASET_VIEW));
		}
		return route.fulfill(ok({}));
	});

	await page.goto("/demo/import-parse");
	await expect(page.getByRole("heading", { name: "导入解析", exact: true })).toBeVisible();
	await expect(page.getByRole("heading", { name: "上传 Excel 工作簿", exact: true })).toBeVisible();

	await page.locator('input[type="file"]').setInputFiles({
		name: "sample.xlsx",
		mimeType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		buffer: Buffer.from("fake-xlsx"),
	});

	await expect(page.getByText("sample.xlsx", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByRole("columnheader", { name: "金额" })).toBeVisible();
	await expect(page.getByText("张三", { exact: true })).toBeVisible();

	await page.getByRole("button", { name: /确认导入/ }).click();
	await expect(page.getByRole("main").getByText("已确认导入", { exact: true })).toBeVisible();
});
