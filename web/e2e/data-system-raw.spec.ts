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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "原始数据" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-raw",
						parentId: null,
						name: "原始数据",
						path: "/data-system/raw",
						icon: "table-2",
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
	config: {
		fields: [
			{ key: "name", label: "姓名" },
			{ key: "phone", label: "电话" },
		],
		excel: { sheet: "Sheet1", headerRow: 1, dataStartRow: 2 },
	},
	share: 0,
	status: 1,
	canManage: true,
	updatedAt: null,
};

test("原始数据页按数据源分页签并可新增行", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-sources(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [SOURCE], total: 1 })),
	);
	await page.route(/\/api\/v1\/data-raw-records(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "raw1",
						sourceId: "ds1",
						cells: { name: "张三", phone: "13800000000" },
						status: 1,
						canManage: true,
						updatedAt: null,
					},
				],
				total: 1,
			}),
		),
	);
	await page.route(/\/api\/v1\/data-sources\/ds1\/field-samples(\?.*)?$/, (route) =>
		route.fulfill(ok({ samples: {} })),
	);

	await page.goto("/data-system/raw");
	await expect(page.getByRole("heading", { name: "原始数据", exact: true })).toBeVisible();
	await expect(page.getByRole("tab", { name: "Excel 数据源" })).toBeVisible();
	await expect(page.getByRole("columnheader", { name: "姓名" })).toBeVisible();
	await expect(page.getByText("张三", { exact: true })).toBeVisible();
	await expect(page.getByText("13800000000", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /导入数据/ })).toBeVisible();

	// 主操作：打开新增原始数据弹窗
	await page.getByRole("button", { name: /新增行/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增原始数据" })).toBeVisible();
});
