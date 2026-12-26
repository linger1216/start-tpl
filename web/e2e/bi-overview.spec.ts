import { expect, type Page, test } from "@playwright/test";

const ok = (data: unknown) => ({
	status: 200,
	contentType: "application/json",
	body: JSON.stringify({ code: 0, message: "OK", data }),
});

async function mockShell(page: Page) {
	await page.route("**/api/v1/auth/session", (route) =>
		route.fulfill(ok({ id: "u1", name: "测试管理员", email: "admin@example.com" })),
	);
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "报表报告" })));
	await page.route("**/api/v1/menus/mine", (route) =>
		route.fulfill(ok({ rows: [], perms: null })),
	);
	await page.route("**/api/v1/params/**", (route) => route.fulfill(ok({ value: "20" })));
	await page.route("**/api/v1/notices**", (route) => route.fulfill(ok({ items: [], unread: 0 })));
	await page.route("**/api/v1/task-actions/badge", (route) =>
		route.fulfill(ok({ pending: 0, dueSoon: 0, overdue: 0 })),
	);
	await page.route("**/api/v1/auth/profile", (route) =>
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

test("报表报告首页展示子模块入口并可进入数据源", async ({ page }) => {
	await mockShell(page);
	const totals: Record<string, number> = {
		"data-sources": 3,
		"group-mappings": 2,
		filters: 4,
		metrics: 5,
		sheets: 1,
		reports: 2,
	};
	await page.route("**/api/v1/bi/**", (route) => {
		const pathname = new URL(route.request().url()).pathname;
		const match = pathname.match(/\/api\/v1\/bi\/([^/]+)$/);
		const resource = match?.[1] ?? "";
		return route.fulfill(ok({ rows: [], total: totals[resource] ?? 0 }));
	});

	await page.goto("/bi");
	await expect(page.getByRole("heading", { name: "报表报告", exact: true })).toBeVisible();
	await expect(page.getByRole("heading", { name: "数据源", exact: true })).toBeVisible();
	await expect(page.getByRole("heading", { name: "指标库", exact: true })).toBeVisible();
	await expect(page.getByText("3 个数据源", { exact: true })).toBeVisible();
	await expect(page.getByText("5 个指标", { exact: true })).toBeVisible();

	await page.getByRole("link", { name: /进入数据源/ }).click();
	await expect(page).toHaveURL(/\/bi\/sources$/);
	await expect(page.getByRole("heading", { name: "数据源", exact: true })).toBeVisible();
	await expect(page.getByText("数据源清单", { exact: true })).toBeVisible();
});
