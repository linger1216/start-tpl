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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "筛选条件" })));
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

const FILTER = {
	id: "f1",
	name: "华东有效订单",
	description: "只统计已支付订单",
	config: {
		dataSourceId: "ds1",
		mainTableName: "orders",
		joins: [],
		conditions: {
			logic: "AND",
			items: [{ field: "status", operator: "=", value: "paid" }],
		},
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

test("筛选条件页可渲染并打开新增筛选条件弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route("**/api/v1/bi/filters**", (route) => {
		const request = route.request();
		const pathname = new URL(request.url()).pathname;
		if (pathname.endsWith("/filters")) {
			if (request.method() === "POST") return route.fulfill(ok(FILTER));
			return route.fulfill(ok({ rows: [FILTER], total: 1 }));
		}
		return route.fulfill(ok(FILTER));
	});
	await page.route("**/api/v1/bi/data-sources**", (route) => {
		const pathname = new URL(route.request().url()).pathname;
		if (pathname.endsWith("/schema")) return route.fulfill(ok({ tables: [] }));
		return route.fulfill(ok({ rows: [DATA_SOURCE], total: 1 }));
	});

	await page.goto("/bi/filters");
	await expect(page.getByRole("heading", { name: "筛选条件", exact: true })).toBeVisible();
	await expect(page.getByText("筛选条件清单", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("华东有效订单", { exact: true })).toBeVisible();

	await page.getByRole("button", { name: /新增筛选条件/ }).click();
	const dialog = page.getByRole("dialog");
	await expect(dialog.getByRole("heading", { name: "新增筛选条件", exact: true })).toBeVisible();
	await expect(dialog.getByPlaceholder("如 华东有效订单…")).toBeVisible();
	await expect(dialog.getByRole("button", { name: "添加条件", exact: true })).toBeVisible();
});
