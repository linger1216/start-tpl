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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "导入导出" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-transfer",
						parentId: null,
						name: "导入导出",
						path: "/settings/transfer",
						icon: "arrow-down-to-line",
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

test("导入导出页展示模板下载与导出任务并打开新建导出弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/export-tasks(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "e1",
						name: "用户台账导出",
						resource: "users",
						filters: "{}",
						fileName: "users.xlsx",
						fileSize: 1024,
						taskStatus: "success",
						errorMessage: "",
						createdAt: null,
						updatedAt: null,
					},
				],
				total: 1,
			}),
		),
	);

	await page.goto("/settings/transfer");
	await expect(page.getByRole("heading", { name: "导入导出", exact: true })).toBeVisible();
	await expect(page.getByText("导入模板下载中心", { exact: true })).toBeVisible();
	await expect(page.getByText("导出任务中心", { exact: true })).toBeVisible();
	await expect(page.getByText("用户台账导出", { exact: true })).toBeVisible();
	await expect(page.getByText("已完成", { exact: true })).toBeVisible();

	// 主操作：打开新建导出任务弹窗
	await page.getByRole("button", { name: /新建导出/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新建导出任务" })).toBeVisible();
});
