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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "标签管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-tags",
						parentId: null,
						name: "标签管理",
						path: "/settings/tags",
						icon: "tags",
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

test("标签管理页展示标签树并可新增维度", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/tags(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "t1",
						parentId: null,
						label: "场所风险等级",
						value: null,
						desc: null,
						sort: 1,
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "t2",
						parentId: "t1",
						label: "红色",
						value: "red",
						desc: "高风险",
						sort: 1,
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		),
	);

	await page.goto("/settings/tags");
	await expect(page.getByRole("heading", { name: "标签管理", exact: true })).toBeVisible();
	await expect(page.getByText("标签树", { exact: true })).toBeVisible();
	await expect(page.getByText("节点详情", { exact: true })).toBeVisible();
	await expect(page.getByText("场所风险等级", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增维度/ })).toBeVisible();

	// 主操作：打开新增标签节点弹窗
	await page.getByRole("button", { name: /新增维度/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新增标签节点" })).toBeVisible();
});
