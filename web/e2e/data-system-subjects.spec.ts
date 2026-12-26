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

const TYPES = {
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
};

const SUBJECTS = [
	{
		id: "s1",
		subjectType: "person",
		subjectName: "张三",
		attrs: { name: { type: "text", label: "姓名", value: "张三" } },
		status: 1,
		canManage: true,
		updatedAt: null,
	},
];

test("主体档案首页展示类型卡片并可新建类型", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-subjects(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: SUBJECTS, total: 2 })),
	);
	await page.route(/\/api\/v1\/data-subject-types(\?.*)?$/, (route) => route.fulfill(ok(TYPES)));

	await page.goto("/data-system/subjects");
	await expect(page.getByRole("heading", { name: "主体档案", exact: true })).toBeVisible();
	await expect(page.getByRole("heading", { name: "人员", exact: true })).toBeVisible();
	await expect(page.getByText("2 份档案", { exact: true }).first()).toBeVisible();
	await expect(page.getByRole("button", { name: /新建类型/ })).toBeVisible();

	// 主操作：打开新建主体类型弹窗
	await page.getByRole("button", { name: /新建类型/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新建主体类型" })).toBeVisible();
});

test("主体档案清单按类型展示并可新建档案", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-subject-types(\?.*)?$/, (route) => route.fulfill(ok(TYPES)));
	await page.route(/\/api\/v1\/data-subjects(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: SUBJECTS, total: SUBJECTS.length })),
	);
	await page.route(/\/api\/v1\/data-subjects\/filter-options(\?.*)?$/, (route) =>
		route.fulfill(ok({ fields: [] })),
	);

	await page.goto("/data-system/subjects?subjectType=person");
	await expect(page.getByRole("heading", { name: "人员档案", exact: true })).toBeVisible();
	await expect(page.getByText("张三", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: "新建", exact: true })).toBeVisible();

	// 主操作：打开新建主体档案弹窗
	await page.getByRole("button", { name: "新建", exact: true }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新建主体档案" })).toBeVisible();
});
