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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据流程" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-flow",
						parentId: null,
						name: "数据流程",
						path: "/data-system/flow",
						icon: "workflow",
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

const SOURCE = {
	id: "ds1",
	name: "Excel 数据源",
	sourceType: "excel",
	config: { fields: [{ key: "name", label: "姓名" }], excel: { sheet: "Sheet1", headerRow: 1, dataStartRow: 2 } },
	share: 0,
	status: 1,
	canManage: true,
	updatedAt: null,
};

const PIPELINE = {
	id: "pl1",
	name: "人员治理",
	sourceId: "ds1",
	steps: [],
	fields: [{ key: "name", label: "姓名", type: "text" }],
	share: 0,
	status: 1,
	canManage: true,
	updatedAt: null,
};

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

test("数据流程页展示输送带链路并支持按主体类型过滤", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-sources(\?.*)?$/, (route) => route.fulfill(ok({ rows: [SOURCE], total: 1 })));
	await page.route(/\/api\/v1\/data-pipelines(\?.*)?$/, (route) => route.fulfill(ok({ rows: [PIPELINE], total: 1 })));
	await page.route(/\/api\/v1\/data-mappings(\?.*)?$/, (route) => route.fulfill(ok({ rows: [MAPPING], total: 1 })));
	await page.route(/\/api\/v1\/data-subjects\/counts(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [{ type: "person", total: 2, firstId: "s1" }] })),
	);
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
	await page.route(/\/api\/v1\/data-raw-records(\?.*)?$/, (route) => route.fulfill(ok({ rows: [], total: 1 })));

	await page.goto("/data-system/flow");
	await expect(page.getByRole("heading", { name: "数据流程", exact: true })).toBeVisible();
	await expect(page.getByText("数据源", { exact: true }).first()).toBeVisible();
	await expect(page.getByText("原始数据", { exact: true }).first()).toBeVisible();
	await expect(page.getByText("数据治理", { exact: true }).first()).toBeVisible();
	await expect(page.getByText("数据映射", { exact: true }).first()).toBeVisible();
	await expect(page.getByText("主体档案", { exact: true }).first()).toBeVisible();

	// 主操作：按主体类型过滤
	await page.getByRole("combobox", { name: "按主体类型过滤" }).click();
	await page.getByRole("option", { name: /人员 · 2 条档案/ }).click();
	await expect(page).toHaveURL(/subjectType=person/);
	await expect(page.getByText(/只看「人员」/)).toBeVisible();
});
