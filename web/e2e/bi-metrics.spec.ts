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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "指标库" })));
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

const DATA_SOURCE = {
	id: "ds1",
	name: "订单业务库",
	sourceType: "mysql",
	refId: "",
	refName: "",
	connection: {
		host: "db.example.com",
		port: 3306,
		database: "orders",
		username: "readonly",
		password: "",
	},
	share: 1,
	status: 1,
	createdBy: "u1",
	updatedBy: "u1",
	createdByName: "测试管理员",
	canManage: true,
	createdAt: "2026-01-01T10:00:00Z",
	updatedAt: "2026-01-02T10:00:00Z",
};

const METRIC = {
	id: "m1",
	name: "销售额",
	description: "已支付订单金额合计",
	config: {
		dataSourceId: "ds1",
		mainTableName: "orders",
		searchTimeField: "created_at",
		groups: [],
		aggregation: [{ type: "SUM", field: "amount" }],
		filter: { joins: [], conditions: { logic: "AND", items: [] } },
		total: [],
		defaultTimeRange: { startTime: "2026-01-01", endTime: "2026-01-31" },
	},
	share: 1,
	status: 1,
	createdBy: "u1",
	updatedBy: "u1",
	createdByName: "测试管理员",
	canManage: true,
	createdAt: "2026-01-01T10:00:00Z",
	updatedAt: "2026-01-02T10:00:00Z",
};

const PREVIEW = {
	rows: [
		{
			group: "华东",
			current: 1200,
			ly: 1000,
			lp: 1100,
			yoy: 0.2,
			mom: 0.09,
			share: 0.6,
		},
	],
	total: {
		group: "合计",
		current: 1200,
		ly: 1000,
		lp: 1100,
		yoy: 0.2,
		mom: 0.09,
		share: 1,
	},
	columns: ["group", "current", "ly", "lp", "yoy", "mom", "share"],
	meta: { startTime: "2026-01-01", endTime: "2026-01-31" },
};

test("指标库页可渲染并预览指标查询结果", async ({ page }) => {
	await mockShell(page);
	await page.route("**/api/v1/bi/metrics**", (route) => {
		const request = route.request();
		const pathname = new URL(request.url()).pathname;
		if (pathname.endsWith("/query") || pathname.endsWith("/preview")) {
			return route.fulfill(ok(PREVIEW));
		}
		if (pathname.endsWith("/metrics")) {
			if (request.method() === "POST") return route.fulfill(ok(METRIC));
			return route.fulfill(ok({ rows: [METRIC], total: 1 }));
		}
		return route.fulfill(ok(METRIC));
	});
	await page.route("**/api/v1/bi/data-sources**", (route) => {
		const pathname = new URL(route.request().url()).pathname;
		if (pathname.endsWith("/schema")) return route.fulfill(ok({ tables: [] }));
		return route.fulfill(ok({ rows: [DATA_SOURCE], total: 1 }));
	});

	await page.goto("/bi/metrics");
	await expect(page.getByRole("heading", { name: "指标库", exact: true })).toBeVisible();
	await expect(page.getByText("指标清单", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("销售额", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增指标/ })).toBeVisible();

	await page.locator("tbody tr").filter({ hasText: "销售额" }).getByRole("button", { name: "预览" }).click();
	const dialog = page.getByRole("dialog");
	await expect(dialog.getByRole("heading", { name: "预览指标 · 销售额", exact: true })).toBeVisible();
	await expect(dialog.getByRole("columnheader", { name: "同比" })).toBeVisible();
	await dialog.getByRole("button", { name: "查询", exact: true }).click();
	await expect(dialog.getByText("华东", { exact: true })).toBeVisible();
});
