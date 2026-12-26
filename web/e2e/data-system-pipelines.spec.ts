import { expect, type Page, test } from "@playwright/test";

const ok = (data: unknown) => ({
	status: 200,
	contentType: "application/json",
	body: JSON.stringify({ code: 0, message: "OK", data }),
});

async function mockShell(page: Page) {
	await page.route(/\/api\/v1\/auth\/session(\?.*)?$/, (route) =>
		route.fulfill(ok({ id: "u1", name: "测试管理员", email: "admin@example.com" })),
	);
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据治理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-pipelines",
						parentId: null,
						name: "数据治理",
						path: "/data-system/pipelines",
						icon: "workflow",
						sort: 1,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
				],
				perms: null,
			}),
		),
	);
	await page.route("**/api/v1/params/**", (route) => route.fulfill(ok({ value: "20" })));
	await page.route("**/api/v1/notices**", (route) => route.fulfill(ok({ items: [], unread: 0 })));
	await page.route(/\/api\/v1\/task-actions\/badge(\?.*)?$/, (route) =>
		route.fulfill(ok({ pending: 0, dueSoon: 0, overdue: 0 })),
	);
	await page.route(/\/api\/v1\/auth\/profile(\?.*)?$/, (route) =>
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

const SOURCE = {
	id: "ds1",
	name: "Excel 数据源",
	sourceType: "excel",
	config: { fields: [{ key: "name", label: "姓名" }], excel: { sheet: "Sheet1", headerRow: 1, dataStartRow: 2 } },
	share: 0,
	status: 1,
	canManage: true,
	updatedAt: null,
};

const PIPELINE = {
	id: "pl1",
	name: "人员治理",
	sourceId: "ds1",
	steps: [{ op: "trim", in: {}, out: {} }],
	fields: [{ key: "name", label: "姓名", type: "text" }],
	share: 0,
	status: 1,
	canManage: true,
	updatedAt: null,
};

test("数据治理页展示治理卡片并打开导出配置弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-pipelines(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [PIPELINE], total: 1 })),
	);
	await page.route(/\/api\/v1\/data-sources(\?.*)?$/, (route) => route.fulfill(ok({ rows: [SOURCE], total: 1 })));
	await page.route(/\/api\/v1\/data-mappings(\?.*)?$/, (route) => route.fulfill(ok({ rows: [], total: 0 })));
	await page.route(/\/api\/v1\/data-operators(\?.*)?$/, (route) => route.fulfill(ok({ rows: [], total: 0 })));

	await page.goto("/data-system/pipelines");
	await expect(page.getByRole("heading", { name: "数据治理", exact: true })).toBeVisible();
	await expect(page.getByText("人员治理", { exact: true })).toBeVisible();
	await expect(page.getByText("数据源：Excel 数据源 · 输出：姓名")).toBeVisible();
	await expect(page.getByText("1 步", { exact: true })).toBeVisible();
	await expect(page.getByText("1 个", { exact: true })).toBeVisible();

	// 主操作：打开导出治理配置弹窗
	await page.getByRole("button", { name: /导出配置/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "导出治理配置" })).toBeVisible();
	await expect(page.getByRole("dialog").getByRole("button", { name: /下载 JSON/ })).toBeVisible();
});
