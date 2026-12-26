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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据源" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-sources",
						parentId: null,
						name: "数据源",
						path: "/data-system/sources",
						icon: "database",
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
	name: "接口数据源",
	sourceType: "http",
	config: {
		fields: [
			{ key: "name", label: "姓名" },
			{ key: "phone", label: "电话" },
		],
		http: { method: "GET", url: "https://example.com/rows", rowsPath: "data.rows" },
		schedule: { mode: "manual" },
	},
	share: 0,
	status: 1,
	canManage: true,
	updatedAt: null,
	nextSyncAt: null,
	lastSyncedAt: null,
	lastSyncStatus: "",
	healthStatus: "healthy",
	healthCheckedAt: null,
	healthError: "",
};

test("数据源页展示数据源卡片并触发立即同步", async ({ page }) => {
	await mockShell(page);
	let synced = false;
	await page.route(/\/api\/v1\/data-sources\/ds1\/syncs(\?.*)?$/, (route) => {
		synced = true;
		return route.fulfill(ok({ id: "run1", runStatus: "pending" }));
	});
	await page.route(/\/api\/v1\/data-sources(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [SOURCE], total: 1 })),
	);

	await page.goto("/data-system/sources");
	await expect(page.getByRole("heading", { name: "数据源", exact: true })).toBeVisible();
	await expect(page.getByText("接口数据源", { exact: true })).toBeVisible();
	await expect(page.getByText("接口", { exact: true })).toBeVisible();
	await expect(page.getByText("健康", { exact: true })).toBeVisible();
	await expect(page.getByText("2 列", { exact: true })).toBeVisible();

	// 主操作：立即同步
	await page.getByRole("button", { name: "同步数据" }).click();
	await expect.poll(() => synced).toBe(true);
	await expect(page.getByText("已加入同步队列")).toBeVisible();

	// 打开新建数据源弹窗
	await page.getByRole("button", { name: /新建/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "新建数据源" })).toBeVisible();
});
