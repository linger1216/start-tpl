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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据映射" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-mappings",
						parentId: null,
						name: "数据映射",
						path: "/data-system/mappings",
						icon: "list-checks",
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

const MAPPING = {
	id: "mp1",
	name: "人员建档映射",
	pipelineId: "pl1",
	targetSubjectType: "person",
	mapping: {
		mode: "copy",
		matchStrategies: [{ key: "idcard", match: { idcard: "idcard" } }],
		fieldMap: { name: { from: ["name"] } },
		onMissing: "create",
	},
	status: 1,
	canManage: true,
	updatedAt: null,
};

test("数据映射页展示映射卡片并打开新建映射弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-mappings(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [MAPPING], total: 1 })),
	);
	await page.route(/\/api\/v1\/data-pipelines(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "pl1",
						name: "人员治理",
						sourceId: "ds1",
						steps: [],
						fields: [],
						share: 0,
						status: 1,
						canManage: true,
						updatedAt: null,
					},
				],
				total: 1,
			}),
		),
	);
	await page.route(/\/api\/v1\/data-operators(\?.*)?$/, (route) => route.fulfill(ok({ rows: [], total: 0 })));
	await page.route(/\/api\/v1\/data-subject-types(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						type: "person",
						label: "人员",
						id: "st1",
						fields: [{ key: "name", label: "姓名", type: "text", fixed: true }],
					},
				],
			}),
		),
	);

	await page.goto("/data-system/mappings");
	await expect(page.getByRole("heading", { name: "数据映射", exact: true })).toBeVisible();
	await expect(page.getByText("人员建档映射", { exact: true })).toBeVisible();
	await expect(page.getByText(/人员/).first()).toBeVisible();
	await expect(page.getByText("1 条", { exact: true })).toBeVisible();
	await expect(page.getByText("1 个", { exact: true })).toBeVisible();

	// 主操作：打开新建数据映射弹窗
	await page.getByRole("button", { name: /新建/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新建数据映射" })).toBeVisible();
});
