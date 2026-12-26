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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "我的任务" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "task-close",
						parentId: null,
						name: "我的任务",
						path: "/task-close",
						icon: "clipboard-list",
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

const WORKFLOW = {
	id: "wf1",
	name: "标准任务流程",
	payload: {
		name: "标准任务流程",
		statuses: [
			{ value: "todo", label: "待处理" },
			{ value: "done", label: "已完成", terminal: true },
		],
		initial: "todo",
		edges: [{ from: "todo", to: "done", who: [], via: "direct" }],
	},
	builtin: false,
	createdAt: null,
	updatedAt: null,
};

const TASK = {
	id: "task1",
	name: "3 号机组巡检",
	description: "检查设备运行状态",
	status: "todo",
	statusLabel: "待处理",
	creatorId: "u1",
	creatorName: "测试管理员",
	executorName: "李四",
	dueAt: null,
	createdAt: "2026-12-26T09:00:00.000Z",
	priority: 2,
	terminal: false,
	childCount: 0,
	hasMyAction: false,
	canRemove: true,
};

test("我的任务页展示任务卡片、统计并打开新增任务弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/tasks\/defaults(\?.*)?$/, (route) =>
		route.fulfill(ok({ dueAt: null, priority: 2 })),
	);
	await page.route(/\/api\/v1\/tasks(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				items: [TASK],
				total: 1,
				stats: { dueSoon: 0, overdue: 0, pendingMine: 0 },
			}),
		),
	);
	await page.route(/\/api\/v1\/task-workflows(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [WORKFLOW] })),
	);
	await page.route(/\/api\/v1\/task-report-templates(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [] })),
	);
	await page.route(/\/api\/v1\/users\/all(\?.*)?$/, (route) => route.fulfill(ok({ rows: [] })));

	await page.goto("/task-close");
	await expect(page.getByRole("heading", { name: "我的任务", exact: true })).toBeVisible();
	await expect(page.getByText("3 号机组巡检", { exact: true })).toBeVisible();
	await expect(page.getByText("待处理", { exact: true })).toBeVisible();
	await expect(page.getByText("快速筛选", { exact: true })).toBeVisible();

	// 主操作：打开新增任务弹窗
	await page.getByRole("button", { name: /新增任务/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增任务" })).toBeVisible();
});
