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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "字典管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-dictionary",
						parentId: null,
						name: "字典管理",
						path: "/settings/dictionary",
						icon: "library",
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

test("字典管理页可渲染并打开新增字典弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/dicts(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "dict-1",
						code: "entity_category",
						name: "档案类型",
						items: [
							{ label: "房屋", value: "house" },
							{ label: "人员", value: "person" },
						],
						remark: "主体档案类型",
						status: 1,
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		),
	);

	await page.goto("/settings/dictionary");
	await expect(page.getByRole("heading", { name: "字典管理", exact: true })).toBeVisible();
	await expect(page.getByText("字典清单", { exact: true })).toBeVisible();
	await expect(page.getByText("档案类型", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增字典/ })).toBeVisible();

	// 主操作：打开新增字典弹窗
	await page.getByRole("button", { name: /新增字典/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增字典" })).toBeVisible();
	await expect(page.getByRole("dialog").getByRole("button", { name: "创建" })).toBeVisible();
});
