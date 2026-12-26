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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "个人资料" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-profile",
						parentId: null,
						name: "个人资料",
						path: "/settings/profile",
						icon: "user",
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
				roles: [{ id: "r1", name: "管理员" }],
				departments: [{ id: "d1", name: "总部" }],
				createdAt: null,
				updatedAt: null,
			}),
		),
	);
	await page.route(/\/api\/v1\/auth\/sessions(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "s1",
						ip: "127.0.0.1",
						userAgent: "Chrome/120",
						createdAt: null,
						expiresAt: null,
						current: true,
					},
				],
			}),
		),
	);
}

test("个人资料页展示账号信息与登录设备并打开修改密码弹窗", async ({ page }) => {
	await mockShell(page);

	await page.goto("/settings/profile");
	await expect(page.getByRole("heading", { name: "个人资料", exact: true })).toBeVisible();
	await expect(page.getByText("账号信息", { exact: true })).toBeVisible();
	await expect(page.getByText("登录设备", { exact: true })).toBeVisible();
	await expect(page.getByText("测试管理员", { exact: true }).first()).toBeVisible();
	await expect(page.getByText(/127\.0\.0\.1/)).toBeVisible();

	// 主操作：打开修改密码弹窗
	await page.getByRole("button", { name: "修改密码", exact: true }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "修改密码" })).toBeVisible();
});
