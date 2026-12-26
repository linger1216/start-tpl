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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "报表" })));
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

const SHEET = {
	id: "s1",
	name: "经营分析报表",
	description: "月度经营数据",
	config: {
		columns: [
			{
				id: "c1",
				label: "销售额",
				mode: "metric",
				data: { id: "m1", variant: "current" },
				appearance: {},
			},
		],
		total: { enabled: true, strategies: {} },
		appearance: {},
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
	},
	share: 0,
	status: 1,
	createdBy: "u1",
	updatedBy: "u1",
	createdByName: "测试管理员",
	canManage: true,
	createdAt: "2026-01-01T10:00:00Z",
	updatedAt: "2026-01-02T10:00:00Z",
};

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

const PREVIEW = {
	rows: {
		c1: [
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
	},
	totals: {
		c1: {
			group: "合计",
			current: 1200,
			ly: 1000,
			lp: 1100,
			yoy: 0.2,
			mom: 0.09,
			share: 1,
		},
	},
};

async function mockBi(page: Page) {
	await page.route("**/api/v1/bi/**", (route) => {
		const request = route.request();
		const pathname = new URL(request.url()).pathname;
		if (pathname.endsWith("/sheets/preview")) return route.fulfill(ok(PREVIEW));
		if (pathname.endsWith("/compat")) return route.fulfill(ok({ ok: true, warnings: [] }));
		if (pathname.endsWith("/sheets/s1")) {
			if (request.method() === "POST") return route.fulfill(ok({ ...SHEET, id: "s2" }));
			return route.fulfill(ok(SHEET));
		}
		if (pathname.endsWith("/sheets")) {
			if (request.method() === "POST") return route.fulfill(ok({ ...SHEET, id: "s2" }));
			return route.fulfill(ok({ rows: [SHEET], total: 1 }));
		}
		if (pathname.endsWith("/metrics")) return route.fulfill(ok({ rows: [METRIC], total: 1 }));
		if (pathname.endsWith("/data-sources")) return route.fulfill(ok({ rows: [DATA_SOURCE], total: 1 }));
		if (pathname.endsWith("/schema")) return route.fulfill(ok({ tables: [] }));
		if (pathname.endsWith("/group-mappings")) return route.fulfill(ok({ rows: [], total: 0 }));
		return route.fulfill(ok({ rows: [], total: 0 }));
	});
}

test("报表列表可渲染并新建报表", async ({ page }) => {
	await mockShell(page);
	await mockBi(page);

	await page.goto("/bi/sheets");
	await expect(page.getByRole("heading", { name: "报表", exact: true })).toBeVisible();
	await expect(page.getByText("报表清单", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("经营分析报表", { exact: true })).toBeVisible();

	await page.getByRole("button", { name: /新增报表/ }).click();
	await expect(page).toHaveURL(/\/bi\/sheets\/new$/);
	await expect(page.getByRole("heading", { name: /指标库/ })).toBeVisible();
	await expect(page.getByRole("textbox", { name: "报表名称" })).toBeVisible();
	await expect(page.getByText("共 1 列", { exact: true }).first()).toBeVisible();

	await page.getByRole("button", { name: "添加列", exact: true }).click();
	await expect(page.getByText("共 2 列", { exact: true }).first()).toBeVisible();
});

test("已有报表可编辑并切换预览", async ({ page }) => {
	await mockShell(page);
	await mockBi(page);
	await page.setViewportSize({ width: 1440, height: 900 });

	await page.goto("/bi/sheets/s1?mode=edit");
	await expect(page.getByRole("textbox", { name: "报表名称" })).toHaveValue("经营分析报表");
	await expect(page.getByRole("heading", { name: /指标库/ })).toBeVisible();
	await expect(page.getByText("共 1 列", { exact: true }).first()).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("华东", { exact: true })).toBeVisible();

	await page.getByRole("tab", { name: "预览", exact: true }).click();
	await expect(page).toHaveURL(/\/bi\/sheets\/s1$/);
	await expect(page.getByRole("button", { name: "导出 Excel", exact: true })).toBeVisible();
	await expect(page.getByText("华东", { exact: true })).toBeVisible();
});
