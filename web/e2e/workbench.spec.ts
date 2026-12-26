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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "工作台" })));
	await page.route("**/api/v1/menus/mine", (route) =>
		route.fulfill(ok({ rows: [], perms: null })),
	);
	await page.route("**/api/v1/params/**", (route) => route.fulfill(ok({ value: "20" })));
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

const TASK = {
	id: "t1",
	name: "年度考核填报",
	description: "填写年度考核数据",
	status: 1,
	statusLabel: "进行中",
	creatorId: "u2",
	creatorName: "李四",
	executorName: "测试管理员",
	dueAt: "2026-02-01T10:00:00Z",
	createdAt: "2026-01-01T10:00:00Z",
	priority: 1,
	terminal: false,
	childCount: 0,
	hasMyAction: true,
	canRemove: true,
};

const NOTICE = {
	id: "n1",
	title: "系统升级通知",
	body: "今晚进行系统升级，请提前保存数据。",
	path: null,
	level: "info",
	read: false,
	createTime: "2026-01-01T10:00:00Z",
};

test("工作台展示待办、任务、通知并可将未读通知标为已读", async ({ page }) => {
	await mockShell(page);
	let read = false;
	await page.route("**/api/v1/notices**", (route) => {
		const request = route.request();
		const pathname = new URL(request.url()).pathname;
		if (request.method() === "POST" && pathname === "/api/v1/notices/read") {
			read = true;
			return route.fulfill(ok({ success: true }));
		}
		if (request.method() === "GET" && pathname === "/api/v1/notices") {
			return route.fulfill(ok({ items: [{ ...NOTICE, read }], unread: read ? 0 : 1 }));
		}
		return route.fulfill(ok({}));
	});
	await page.route("**/api/v1/tasks**", (route) => {
		const pathname = new URL(route.request().url()).pathname;
		if (route.request().method() === "GET" && pathname === "/api/v1/tasks") {
			return route.fulfill(
				ok({
					items: [TASK],
					total: 1,
					stats: { dueSoon: 1, overdue: 0, pendingMine: 2 },
				}),
			);
		}
		return route.fulfill(ok({}));
	});

	await page.goto("/");
	await expect(page.getByRole("heading", { name: "工作台", exact: true })).toBeVisible();
	await expect(page.getByText("最近任务", { exact: true })).toBeVisible();
	await expect(page.getByText("最新通知", { exact: true })).toBeVisible();
	await expect(page.getByText("快捷入口", { exact: true })).toBeVisible();
	await expect(page.getByText(/待我处理/)).toBeVisible();
	await expect(page.getByText("年度考核填报", { exact: true })).toBeVisible();
	await expect(page.getByText("系统升级通知", { exact: true }).first()).toBeVisible();

	await page.getByRole("button", { name: "标为已读", exact: true }).click();
	await expect(page.getByRole("button", { name: "标为已读", exact: true })).toHaveCount(0);
	await expect(page.getByText("系统升级通知", { exact: true })).toBeVisible();
});
