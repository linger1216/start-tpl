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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "用户管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-users",
						parentId: null,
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

const USERS = [
	{
		id: "u1",
		name: "张三",
		email: "zhang@example.com",
		phone: null,
		status: 1,
		emailVerified: false,
		image: null,
		lockedUntil: null,
		departmentNames: ["总部"],
		departmentIds: ["d1"],
		roleNames: ["管理员"],
		roleIds: ["r1"],
		createdAt: null,
		updatedAt: null,
	},
	{
		id: "u2",
		name: "李四",
		email: "li@example.com",
		phone: null,
		status: 1,
		emailVerified: true,
		image: null,
		lockedUntil: null,
		departmentNames: [],
		departmentIds: [],
		roleNames: [],
		roleIds: [],
		createdAt: null,
		updatedAt: null,
	},
];

test("用户管理页可渲染并按姓名/邮箱搜索", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/users\/all(\?.*)?$/, (route) => route.fulfill(ok({ rows: USERS })));
	await page.route(/\/api\/v1\/users(\?.*)?$/, (route) => {
		const keyword = new URL(route.request().url()).searchParams.get("keyword") ?? "";
		const rows = keyword ? USERS.filter((u) => u.name.includes(keyword) || u.email.includes(keyword)) : USERS;
		return route.fulfill(ok({ rows, total: rows.length, page: 1, pageSize: 20, stats: { total: 2, assigned: 1 } }));
	});
	await page.route(/\/api\/v1\/departments(\?.*)?$/, (route) =>
		route.fulfill(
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
		),
	);
	await page.route(/\/api\/v1\/roles(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "r1",
						name: "管理员",
						sort: 1,
						status: 1,
						remark: null,
						createdAt: null,
						updatedAt: null,
						memberCount: 1,
					},
				],
			}),
		),
	);

	await page.goto("/settings/users");
	await expect(page.getByRole("heading", { name: "用户管理", exact: true })).toBeVisible();
	await expect(page.getByText("用户台账", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("张三", { exact: true })).toBeVisible();
	await expect(page.getByText("zhang@example.com", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增用户/ })).toBeVisible();

	// 主操作：搜索过滤
	const search = page.getByPlaceholder("搜索姓名 / 邮箱…");
	await search.fill("张三");
	await expect(page.getByText("张三", { exact: true })).toBeVisible();
	await expect(page.getByText("李四", { exact: true })).toHaveCount(0);
	await search.fill("");
	await expect(page.getByText("李四", { exact: true })).toBeVisible();
});
