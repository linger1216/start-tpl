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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "主体档案" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-subjects",
						parentId: null,
						name: "主体档案",
						path: "/data-system/subjects",
						icon: "folder-open",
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

test("主体档案详情页展示档案字段、来源与关系构成", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-subject-types(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						type: "person",
						label: "人员",
						id: "st1",
						fields: [
							{ key: "name", label: "姓名", type: "text", fixed: true },
							{ key: "phone", label: "电话", type: "text", fixed: true },
						],
					},
				],
			}),
		),
	);
	await page.route(/\/api\/v1\/data-subjects\/s1\/profile(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				subject: {
					id: "s1",
					subjectType: "person",
					subjectName: "张三",
					attrs: {
						name: { type: "text", label: "姓名", value: "张三" },
						phone: { type: "text", label: "电话", value: "13800000000" },
					},
					status: 1,
					canManage: true,
					updatedAt: null,
				},
				updatedAt: null,
				common: [
					{ key: "name", label: "姓名", type: "text", value: "张三" },
					{ key: "phone", label: "电话", type: "text", value: "13800000000" },
				],
				sources: [
					{
						sourceId: "ds1",
						sourceName: "Excel 数据源",
						fields: [{ key: "address", label: "住址", type: "text", value: "上海市" }],
					},
				],
			}),
		),
	);
	await page.route(/\/api\/v1\/data-subjects\/s1\/geometry(\?.*)?$/, (route) =>
		route.fulfill(ok({ subjectId: "s1", subjectType: "person", name: "张三", layers: [] })),
	);
	await page.route(/\/api\/v1\/data-subjects\/s1\/records(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [], total: 0 })),
	);
	await page.route(/\/api\/v1\/data-subjects\/s1\/relations(\?.*)?$/, (route) =>
		route.fulfill(ok({ origins: [], related: [] })),
	);
	await page.route(/\/api\/v1\/data-system\/delete-impacts(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				target: "data_subject",
				targets: [],
				blockers: [],
				effects: [],
				choices: [],
				forceAllowed: false,
			}),
		),
	);

	await page.goto("/data-system/subjects/s1");
	await expect(page.getByText("张三", { exact: true }).first()).toBeVisible();
	await expect(page.getByRole("tab", { name: /公共字段/ })).toBeVisible();
	await expect(page.getByRole("tab", { name: /Excel 数据源/ })).toBeVisible();
	await expect(page.getByText("13800000000", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /返回清单/ })).toBeVisible();

	// 主操作：打开关系构成弹窗
	await page.getByRole("button", { name: /关系构成/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: /关系构成 · 张三/ })).toBeVisible();
});
