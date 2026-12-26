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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "系统设置" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings",
						parentId: null,
						name: "系统设置",
						path: "/settings",
						icon: "settings",
						sort: 1,
						visible: 1,
						status: 1,
						type: 1,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "g-org",
						parentId: "settings",
						name: "组织与权限",
						path: "",
						icon: "users",
						sort: 1,
						visible: 1,
						status: 1,
						type: 1,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "users",
						parentId: "g-org",
						name: "用户管理",
						path: "/settings/users",
						icon: "users",
						sort: 1,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "profile",
						parentId: "settings",
						name: "个人资料",
						path: "/settings/profile",
						icon: "user",
						sort: 9,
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

test("系统设置模块首页按菜单树渲染分组与页面入口", async ({ page }) => {
	await mockShell(page);

	await page.goto("/settings");
	const main = page.getByRole("main");
	await expect(page.getByRole("heading", { name: "系统设置", exact: true })).toBeVisible();
	await expect(main.getByRole("heading", { name: "组织与权限", exact: true })).toBeVisible();
	await expect(main.getByRole("link", { name: "用户管理", exact: true })).toBeVisible();
	await expect(main.getByRole("link", { name: "个人资料", exact: true })).toBeVisible();

	// 主操作：点击页面入口跳转到用户管理
	await main.getByRole("link", { name: "用户管理", exact: true }).click();
	await expect(page).toHaveURL(/\/settings\/users/);
});
