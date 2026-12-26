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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据范围" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-data-scope",
						parentId: null,
						name: "数据范围",
						path: "/settings/data-scope",
						icon: "shield-alert",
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

test("数据范围页展示规则清单并支持搜索", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-scope\/policies(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "p1",
						status: 2,
						subject: "role:r1",
						subjectLabel: "管理员",
						resource: "data_subject",
						resourceLabel: "主体档案",
						column: "belong_area",
						columnLabel: "所属区域",
						valueKey: "my_dept",
						pluginKey: "my_dept",
						pluginLabel: "我的部门",
						remark: "只看本部门",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "p2",
						status: 0,
						subject: "user:u1",
						subjectLabel: "张三",
						resource: "data_subject",
						resourceLabel: "主体档案",
						column: "owner",
						columnLabel: "负责人",
						valueKey: "self",
						pluginKey: "self",
						pluginLabel: "本人",
						remark: "只看自己",
						createdAt: null,
						updatedAt: null,
					},
				],
			}),
		),
	);
	await page.route(/\/api\/v1\/data-scope\/resources(\?.*)?$/, (route) => route.fulfill(ok({ rows: [] })));
	await page.route(/\/api\/v1\/data-scope\/plugins(\?.*)?$/, (route) => route.fulfill(ok({ rows: [] })));

	await page.goto("/settings/data-scope");
	await expect(page.getByRole("heading", { name: "数据范围", exact: true })).toBeVisible();
	await expect(page.getByText("规则清单", { exact: true })).toBeVisible();
	await expect(page.getByText("只看本部门", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增规则/ })).toBeVisible();

	// 主操作：搜索过滤
	await page.getByPlaceholder("搜索主体 / 资源表 / 说明…").fill("只看自己");
	await expect(page.getByText("只看自己", { exact: true })).toBeVisible();
	await expect(page.getByText("只看本部门", { exact: true })).toHaveCount(0);
});
