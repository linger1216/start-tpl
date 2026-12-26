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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "任务详情" })));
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

const DETAIL = {
	task: {
		id: "task1",
		name: "3 号机组巡检",
		description: "检查设备运行状态",
		status: "todo",
		statusLabel: "待处理",
		creatorId: "u1",
		creatorName: "测试管理员",
		executorId: "u2",
		executorName: "李四",
		dueAt: "2026-12-31T00:00:00.000Z",
		createdAt: "2026-12-26T09:00:00.000Z",
		priority: 2,
		terminal: false,
		updatedAt: null,
		parentId: null,
		workflow: {
			name: "标准任务流程",
			statuses: [
				{ value: "todo", label: "待处理" },
				{ value: "in_progress", label: "进行中" },
				{ value: "done", label: "已完成", terminal: true },
			],
			initial: "todo",
			edges: [
				{ from: "todo", to: "in_progress", who: [], via: "direct" },
				{ from: "in_progress", to: "done", who: [], via: "direct" },
			],
		},
		reminderConfig: {
			executor: { cadence: "off", time: "09:00", daysBefore: 3, channels: [] },
			node: { afterMinutes: 60, channels: ["in_app"] },
		},
	},
	links: [{ kind: "link", url: "https://example.com/checklist" }],
	attachments: [],
	own: { links: [], attachments: [], attachmentIds: [] },
	children: [],
	childrenCount: 0,
	members: [],
	actions: [],
	reached: [{ status: "todo", at: "2026-12-26T09:00:00.000Z" }],
	permissions: {
		isAdmin: true,
		locked: false,
		transitions: ["in_progress", "done"],
		actionTargets: [],
		isParticipant: true,
		canInitiateConsult: false,
		canDispatch: false,
		canManage: true,
		canRemoveChildren: false,
		canTransfer: false,
	},
	meId: "u1",
};

test("任务详情页展示任务信息、流程并可打开更改状态弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/tasks\/task1\/report(\?.*)?$/, (route) => route.fulfill(ok(null)));
	await page.route(/\/api\/v1\/tasks\/task1\/logs(\?.*)?$/, (route) =>
		route.fulfill(ok({ items: [], total: 0 })),
	);
	await page.route(/\/api\/v1\/tasks\/task1(\?.*)?$/, (route) => route.fulfill(ok(DETAIL)));

	await page.goto("/task-close/task1");
	await expect(page.getByRole("heading", { name: "3 号机组巡检", exact: true })).toBeVisible();
	await expect(page.getByRole("link", { name: /返回我的任务/ })).toBeVisible();
	await expect(page.getByText("检查设备运行状态", { exact: true })).toBeVisible();
	await expect(page.getByRole("heading", { name: "事项流程", exact: true })).toBeVisible();
	await expect(page.getByText("此任务没有配置填报。", { exact: true })).toBeVisible();

	// 主操作：打开更改状态弹窗
	await page.getByRole("button", { name: "更改状态", exact: true }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "更改状态" })).toBeVisible();
	await expect(page.getByRole("dialog").getByRole("button", { name: "保存" })).toBeVisible();
});
