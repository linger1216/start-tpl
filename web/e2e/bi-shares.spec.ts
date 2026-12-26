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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "分享协作" })));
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

const SHARE = {
	id: "s1",
	targetType: "METRIC",
	targetId: "m1",
	targetName: "销售额",
	toUser: { id: "u2", name: "李四", email: "li@example.com" },
	fromUser: { id: "u1", name: "测试管理员", email: "admin@example.com" },
	permission: "ALLOW",
	parentShareId: null,
	childCount: 0,
	createdAt: "2026-01-01T10:00:00Z",
};

const METRIC = {
	id: "m1",
	name: "销售额",
	description: "已支付订单金额合计",
	config: {
		dataSourceId: "ds1",
		mainTableName: "orders",
		searchTimeField: "created_at",
		groups: [],
		aggregation: [{ type: "SUM", field: "amount" }],
		filter: { joins: [], conditions: { logic: "AND", items: [] } },
		total: [],
	},
	share: 0,
	status: 1,
	createdBy: "u1",
	updatedBy: "u1",
	createdByName: "测试管理员",
	canManage: true,
	createdAt: "2026-01-01T10:00:00Z",
	updatedAt: "2026-01-02T10:00:00Z",
};

test("分享协作页可渲染并打开发起分享弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route("**/api/v1/users/all", (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "u2",
						name: "李四",
						email: "li@example.com",
						phone: null,
						status: 1,
						emailVerified: true,
						image: null,
						lockedUntil: null,
						createdAt: null,
						updatedAt: null,
						departmentIds: [],
						departmentNames: [],
						roleIds: [],
						roleNames: [],
					},
				],
			}),
		),
	);
	await page.route("**/api/v1/bi/**", (route) => {
		const request = route.request();
		const pathname = new URL(request.url()).pathname;
		const direction = new URL(request.url()).searchParams.get("direction");
		if (pathname === "/api/v1/bi/shares" && request.method() === "GET") {
			return route.fulfill(ok(direction === "to" ? [] : [SHARE]));
		}
		if (pathname === "/api/v1/bi/shares/grantees") return route.fulfill(ok([]));
		if (pathname === "/api/v1/bi/comments") return route.fulfill(ok([]));
		if (pathname === "/api/v1/bi/metrics") return route.fulfill(ok({ rows: [METRIC], total: 1 }));
		if (pathname.endsWith("/metrics/preview")) return route.fulfill(ok({}));
		if (pathname.endsWith("/sheets") || pathname.endsWith("/reports")) {
			return route.fulfill(ok({ rows: [], total: 0 }));
		}
		return route.fulfill(ok({ rows: [], total: 0 }));
	});

	await page.goto("/bi/shares");
	await expect(page.getByRole("heading", { name: "分享协作", exact: true })).toBeVisible();
	await expect(page.getByText("我发出的分享", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("销售额", { exact: true })).toBeVisible();
	await expect(page.getByRole("tab", { name: /我收到的/ })).toBeVisible();

	await page.getByRole("button", { name: /发起分享/ }).click();
	const dialog = page.getByRole("dialog");
	await expect(dialog.getByRole("heading", { name: "发起分享", exact: true })).toBeVisible();
	await expect(dialog.getByText("目标类型", { exact: true })).toBeVisible();
	await expect(dialog.getByPlaceholder("搜索姓名 / 邮箱…")).toBeVisible();
	await expect(dialog.getByRole("button", { name: "发起分享", exact: true })).toBeVisible();
});
