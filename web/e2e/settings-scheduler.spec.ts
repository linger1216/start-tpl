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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "调度管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-scheduler",
						parentId: null,
						name: "调度管理",
						path: "/settings/scheduler",
						icon: "clock",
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

test("调度管理页展示任务并查看执行记录", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/scheduler\/jobs(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "job1",
						name: "通知投递",
						handler: "notice.delivery",
						enabled: true,
						intervalSeconds: 60,
						cronExpression: null,
						timezone: "Asia/Shanghai",
						timeoutSeconds: 60,
						nextRunAt: null,
						lockedUntil: null,
					},
				],
			}),
		),
	);
	await page.route(/\/api\/v1\/scheduler\/jobs\/job1\/executions(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "ex1",
						status: "success",
						error: null,
						durationMs: 120,
						startedAt: "2026-12-26T09:00:00.000Z",
						finishedAt: "2026-12-26T09:00:01.000Z",
					},
				],
			}),
		),
	);

	await page.goto("/settings/scheduler");
	await expect(page.getByRole("heading", { name: "调度管理", exact: true })).toBeVisible();
	await expect(page.getByText("调度任务", { exact: true })).toBeVisible();
	await expect(page.getByText("通知投递", { exact: true })).toBeVisible();
	await expect(page.getByText("notice.delivery", { exact: true })).toBeVisible();

	// 主操作：打开执行记录
	await page.locator("tbody").getByRole("button", { name: "执行记录" }).first().click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: /执行记录 · 通知投递/ })).toBeVisible();
	await expect(page.getByRole("dialog").getByText(/成功/)).toBeVisible();
});
