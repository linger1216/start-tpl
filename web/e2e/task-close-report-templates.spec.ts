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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "填报模板" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "task-close-report-templates",
						parentId: null,
						name: "填报模板",
						path: "/task-close/report-templates",
						icon: "file-text",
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

const TEMPLATE = {
	id: "rt1",
	name: "巡检填报表",
	payload: {
		id: "report_schema",
		kind: "OBJECT",
		fields: [
			{ id: "result", label: "检查结果", type: "text", required: true },
			{ id: "note", label: "备注", type: "text", required: false },
		],
		rules: [],
	},
	shared: true,
	creatorId: "u1",
	canManage: true,
	createdAt: null,
	updatedAt: null,
};

test("填报模板页展示模板卡片并打开新增模板弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/task-report-templates(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [TEMPLATE] })),
	);
	await page.route(/\/api\/v1\/dicts\/report-options(\?.*)?$/, (route) => route.fulfill(ok([])));

	await page.goto("/task-close/report-templates");
	await expect(page.getByRole("heading", { name: "填报模板", exact: true })).toBeVisible();
	await expect(page.getByText("巡检填报表", { exact: true })).toBeVisible();
	await expect(page.getByText("表单填报 · 2 个字段", { exact: true })).toBeVisible();
	await expect(page.getByText("分享", { exact: true })).toBeVisible();

	// 主操作：打开新增填报模板弹窗
	await page.getByRole("button", { name: /新增模板/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增填报模板" })).toBeVisible();
});
