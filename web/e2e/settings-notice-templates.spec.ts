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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "通知模板" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-notice-templates",
						parentId: null,
						name: "通知模板",
						path: "/settings/notice-templates",
						icon: "bell-ring",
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

test("通知模板页展示模版清单并打开新增模板弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/notice-templates(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "nt1",
						code: "task_due_reminder",
						name: "任务到期提醒",
						title: "任务即将到期",
						body: "请尽快处理",
						path: "/task-close",
						level: "info",
						remark: "",
						status: 1,
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		),
	);

	await page.goto("/settings/notice-templates");
	await expect(page.getByRole("heading", { name: "通知模板", exact: true })).toBeVisible();
	await expect(page.getByText("模板清单", { exact: true })).toBeVisible();
	await expect(page.getByText("任务到期提醒", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增模板/ })).toBeVisible();

	// 主操作：打开新增通知模板弹窗
	await page.getByRole("button", { name: /新增模板/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增通知模板" })).toBeVisible();
});
