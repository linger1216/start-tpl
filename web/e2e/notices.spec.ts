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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "我的通知" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "notices",
						parentId: null,
						name: "我的通知",
						path: "/notices",
						icon: "bell",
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

const NOTICES = {
	items: [
		{
			id: "n1",
			title: "任务即将到期",
			body: "请尽快处理",
			path: "/task-close",
			level: "info",
			read: false,
			createTime: "2026-12-26T09:00:00.000Z",
		},
	],
	unread: 1,
};

test("我的通知页展示通知清单并打开发通知弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/users\/all(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "u2",
						name: "李四",
						email: "li@example.com",
						phone: null,
						status: 1,
						emailVerified: true,
						image: null,
						lockedUntil: null,
						departmentNames: [],
						departmentIds: [],
						roleNames: [],
						roleIds: [],
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		),
	);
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
	await page.route(/\/api\/v1\/notices\/read-all(\?.*)?$/, (route) => route.fulfill(ok({ updated: 1 })));
	await page.route(/\/api\/v1\/notices(\?.*)?$/, (route) => route.fulfill(ok(NOTICES)));

	await page.goto("/notices");
	await expect(page.getByRole("heading", { name: "我的通知", exact: true })).toBeVisible();
	await expect(page.getByText("通知清单", { exact: true })).toBeVisible();
	await expect(page.getByText("任务即将到期", { exact: true })).toBeVisible();
	await expect(page.getByText("未读", { exact: true }).first()).toBeVisible();
	await expect(page.getByRole("button", { name: /全部已读/ })).toBeVisible();
	await expect(page.getByRole("button", { name: /发通知/ })).toBeVisible();

	// 主操作：打开发通知弹窗
	await page.getByRole("button", { name: /发通知/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "发通知" })).toBeVisible();
});
