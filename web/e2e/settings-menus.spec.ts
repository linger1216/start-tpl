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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "菜单管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-menus",
						parentId: null,
						name: "菜单管理",
						path: "/settings/menus",
						icon: "list-tree",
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

test("菜单管理页渲染菜单树并可新增一级菜单", async ({ page }) => {
	await mockShell(page);
	let created = false;
	await page.route(/\/api\/v1\/menus(\?.*)?$/, (route) => {
		if (route.request().method() === "POST") {
			created = true;
			return route.fulfill(
				ok({
					id: "m-new",
					parentId: null,
					name: "新菜单",
					path: "/new-menu-abc123",
					icon: "file-text",
					sort: 2,
					visible: 1,
					status: 1,
					type: 2,
					perm: null,
					createdAt: null,
					updatedAt: null,
				}),
			);
		}
		return route.fulfill(
			ok({
				rows: [
					{
						id: "m-root",
						parentId: null,
						name: "系统设置",
						path: "/settings",
						icon: "settings",
						sort: 1,
						visible: 1,
						status: 1,
						type: 1,
						perm: null,
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		);
	});

	await page.goto("/settings/menus");
	await expect(page.getByRole("heading", { name: "菜单管理", exact: true })).toBeVisible();
	await expect(page.getByText("菜单树", { exact: true })).toBeVisible();
	await expect(page.getByText("系统设置", { exact: true })).toBeVisible();
	await expect(page.getByText("菜单详情", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增一级菜单/ })).toBeVisible();

	// 主操作：新增一级菜单
	await page.getByRole("button", { name: /新增一级菜单/ }).click();
	await expect.poll(() => created).toBe(true);
	await expect(page.getByText(/已新增「新菜单」/)).toBeVisible();
});
