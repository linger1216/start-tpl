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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "流程模板" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "task-close-workflows",
						parentId: null,
						name: "流程模板",
						path: "/task-close/workflows",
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

const WORKFLOW = {
	id: "wf1",
	name: "标准任务流程",
	payload: {
		name: "标准任务流程",
		statuses: [
			{ value: "todo", label: "待处理" },
			{ value: "doing", label: "处理中" },
			{ value: "done", label: "已完成", terminal: true },
		],
		initial: "todo",
		edges: [
			{ from: "todo", to: "doing", who: [], via: "direct" },
			{ from: "doing", to: "done", who: [], via: "direct" },
		],
	},
	builtin: false,
	createdAt: null,
	updatedAt: null,
};

test("流程模板页展示模板卡片并打开新增模板弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/task-workflows(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [WORKFLOW] })),
	);

	await page.goto("/task-close/workflows");
	await expect(page.getByRole("heading", { name: "流程模板", exact: true })).toBeVisible();
	await expect(page.getByText("标准任务流程", { exact: true })).toBeVisible();
	await expect(page.getByText("3 个状态 · 2 条转移边", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增模板/ })).toBeVisible();

	// 主操作：打开新增流程模板弹窗
	await page.getByRole("button", { name: /新增模板/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增流程模板" })).toBeVisible();
});
