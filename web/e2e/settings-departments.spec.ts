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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "部门管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-departments",
						parentId: null,
						name: "部门管理",
						path: "/settings/departments",
						icon: "building-2",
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

test("部门管理页渲染部门树并可新增部门", async ({ page }) => {
	await mockShell(page);
	let created = false;
	await page.route(/\/api\/v1\/departments(\?.*)?$/, (route) => {
		if (route.request().method() === "POST") {
			created = true;
			return route.fulfill(
				ok({
					id: "d2",
					parentId: null,
					name: "新部门",
					sort: 2,
					status: 1,
					remark: null,
					createdAt: null,
					updatedAt: null,
				}),
			);
		}
		return route.fulfill(
			ok({
				rows: [
					{
						id: "d1",
						parentId: null,
						name: "总部",
						sort: 1,
						status: 1,
						remark: null,
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		);
	});
	await page.route(/\/api\/v1\/users\/all(\?.*)?$/, (route) => route.fulfill(ok([])));
	await page.route(/\/api\/v1\/departments\/d1\/members(\?.*)?$/, (route) => route.fulfill(ok({ rows: [] })));

	await page.goto("/settings/departments");
	await expect(page.getByRole("heading", { name: "部门管理", exact: true })).toBeVisible();
	await expect(page.getByText("部门树", { exact: true })).toBeVisible();
	await expect(page.getByText("总部", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增部门/ })).toBeVisible();

	// 主操作：新增部门
	await page.getByRole("button", { name: /新增部门/ }).click();
	await expect.poll(() => created).toBe(true);
	await expect(page.getByText("已新增「新部门」")).toBeVisible();
});
