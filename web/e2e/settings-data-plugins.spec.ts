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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "值域插件" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-data-plugins",
						parentId: null,
						name: "值域插件",
						path: "/settings/data-plugins",
						icon: "cable",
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

test("值域插件页展示内置与自定义插件并打开新增弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-plugins(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				builtin: [
					{
						key: "self",
						label: "本人",
						valueKeys: ["userId"],
						builtin: true,
						impl: "builtin",
						remark: "当前登录用户",
					},
				],
				custom: [
					{
						id: "cp1",
						pluginKey: "my_street",
						label: "我的街道",
						outputValues: [{ key: "street", value: "示例街道" }],
						status: 1,
						remark: "",
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		),
	);

	await page.goto("/settings/data-plugins");
	await expect(page.getByRole("heading", { name: "值域插件", exact: true })).toBeVisible();
	await expect(page.getByText("插件清单", { exact: true })).toBeVisible();
	await expect(page.getByText("本人", { exact: true })).toBeVisible();
	await expect(page.getByText("我的街道", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增插件/ })).toBeVisible();

	// 主操作：打开新增值域插件弹窗
	await page.getByRole("button", { name: /新增插件/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增值域插件" })).toBeVisible();
});
