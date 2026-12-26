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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "角色管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-roles",
						parentId: null,
						name: "角色管理",
						path: "/settings/roles",
						icon: "key-round",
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

test("角色管理页可渲染并打开新增角色弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/roles(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "r1",
						name: "管理员",
						sort: 1,
						status: 1,
						remark: "内置角色",
						createdAt: null,
						updatedAt: null,
						memberCount: 1,
					},
				],
			}),
		),
	);
	await page.route(/\/api\/v1\/menus(\?.*)?$/, (route) => route.fulfill(ok({ rows: [] })));
	await page.route(/\/api\/v1\/users\/all(\?.*)?$/, (route) => route.fulfill(ok({ rows: [] })));

	await page.goto("/settings/roles");
	await expect(page.getByRole("heading", { name: "角色管理", exact: true })).toBeVisible();
	await expect(page.getByText("角色清单", { exact: true })).toBeVisible();
	await expect(page.getByText("管理员", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增角色/ })).toBeVisible();

	// 主操作：打开新增角色弹窗
	await page.getByRole("button", { name: /新增角色/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增角色" })).toBeVisible();
	await expect(page.getByRole("dialog").getByRole("button", { name: "取消" })).toBeVisible();
});
