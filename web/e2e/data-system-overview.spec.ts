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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据系统" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system",
						parentId: null,
						name: "数据系统",
						path: "/data-system",
						icon: "database",
						sort: 1,
						visible: 1,
						status: 1,
						type: 1,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "g-ingest",
						parentId: "data-system",
						name: "数据接入",
						path: "",
						icon: "database",
						sort: 1,
						visible: 1,
						status: 1,
						type: 1,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "sources",
						parentId: "g-ingest",
						name: "数据源",
						path: "/data-system/sources",
						icon: "database",
						sort: 1,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "flow",
						parentId: "data-system",
						name: "数据流程",
						path: "/data-system/flow",
						icon: "workflow",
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

test("数据系统模块首页按菜单树渲染分组与页面入口", async ({ page }) => {
	await mockShell(page);

	await page.goto("/data-system");
	const main = page.getByRole("main");
	await expect(page.getByRole("heading", { name: "数据系统", exact: true })).toBeVisible();
	await expect(main.getByRole("heading", { name: "数据接入", exact: true })).toBeVisible();
	await expect(main.getByRole("link", { name: "数据源", exact: true })).toBeVisible();
	await expect(main.getByRole("link", { name: "数据流程", exact: true })).toBeVisible();

	// 主操作：点击页面入口跳转到数据源
	await main.getByRole("link", { name: "数据源", exact: true }).click();
	await expect(page).toHaveURL(/\/data-system\/sources/);
});
