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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "审计日志" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-logs",
						parentId: null,
						name: "审计日志",
						path: "/settings/logs",
						icon: "scroll-text",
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

test("审计日志页可渲染并打开详情弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/logs(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "l1",
						traceId: "trace-1",
						path: "/api/v1/users",
						label: "新增用户",
						type: "api",
						operatorId: "u1",
						operatorName: "测试管理员",
						ip: "127.0.0.1",
						target: "u2",
						status: 1,
						errorCode: null,
						errorMessage: null,
						input: "{}",
						durationMs: 12,
						createTime: null,
						beforeData: null,
						afterData: null,
					},
				],
				total: 1,
			}),
		),
	);

	await page.goto("/settings/logs");
	await expect(page.getByRole("heading", { name: "审计日志", exact: true })).toBeVisible();
	await expect(page.getByText("操作记录", { exact: true })).toBeVisible();
	await expect(page.getByText("新增用户", { exact: true })).toBeVisible();
	await expect(page.getByText("成功", { exact: true })).toBeVisible();

	// 主操作：打开审计详情
	await page.locator("tbody").getByRole("button", { name: "详情" }).first().click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增用户" })).toBeVisible();
});
