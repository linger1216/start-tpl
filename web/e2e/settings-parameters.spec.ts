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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "参数管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-parameters",
						parentId: null,
						name: "参数管理",
						path: "/settings/parameters",
						icon: "sliders-horizontal",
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
	await page.route("**/api/v1/params**", (route) => route.fulfill(ok({ rows: [], value: "20" })));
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

test("参数管理页可渲染并打开新增参数弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/params(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						key: "page.size",
						value: "20",
						type: 2,
						group: "page",
						remark: "每页条数",
						editable: true,
						status: 1,
						options: null,
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		),
	);

	await page.goto("/settings/parameters");
	await expect(page.getByRole("heading", { name: "参数管理", exact: true })).toBeVisible();
	await expect(page.getByText("参数清单", { exact: true })).toBeVisible();
	await expect(page.getByText("page.size", { exact: true }).first()).toBeVisible();
	await expect(page.getByRole("button", { name: /新增参数/ })).toBeVisible();

	// 主操作：打开新增参数弹窗
	await page.getByRole("button", { name: /新增参数/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增参数" })).toBeVisible();
});
