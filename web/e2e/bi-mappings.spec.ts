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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "分组映射" })));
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

const MAPPING = {
	id: "gm1",
	name: "区域归并",
	config: [{ source: "浦东", target: "华东" }],
	share: 1,
	status: 1,
	createdBy: "u1",
	updatedBy: "u1",
	createdByName: "测试管理员",
	canManage: true,
	createdAt: "2026-01-01T10:00:00Z",
	updatedAt: "2026-01-02T10:00:00Z",
};

test("分组映射页可渲染并打开新增分组映射弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route("**/api/v1/bi/group-mappings**", (route) => {
		const request = route.request();
		const pathname = new URL(request.url()).pathname;
		if (pathname.endsWith("/group-mappings")) {
			if (request.method() === "POST") return route.fulfill(ok(MAPPING));
			return route.fulfill(ok({ rows: [MAPPING], total: 1 }));
		}
		return route.fulfill(ok(MAPPING));
	});

	await page.goto("/bi/mappings");
	await expect(page.getByRole("heading", { name: "分组映射", exact: true })).toBeVisible();
	await expect(page.getByText("分组映射清单", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("区域归并", { exact: true })).toBeVisible();

	await page.getByRole("button", { name: /新增分组映射/ }).click();
	const dialog = page.getByRole("dialog");
	await expect(dialog.getByRole("heading", { name: "新增分组映射", exact: true })).toBeVisible();
	await expect(dialog.getByPlaceholder("如 区域归并…")).toBeVisible();
	await expect(dialog.getByRole("button", { name: "新增规则", exact: true })).toBeVisible();
});
