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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "报告" })));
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

const REPORT = {
	id: "r1",
	name: "销售分析报告",
	description: "月度销售分析",
	config: {
		components: [
			{
				id: "c1",
				name: "标题",
				type: "title",
				x: 0,
				y: 0,
				w: 8,
				h: 4,
				data: { title: "销售分析", appearance: {} },
			},
		],
		canvas: "grid",
		width: 794,
		height: 1123,
	},
	share: 1,
	status: 1,
	createdBy: "u1",
	updatedBy: "u1",
	createdByName: "测试管理员",
	canManage: true,
	createdAt: "2026-01-01T10:00:00Z",
	updatedAt: "2026-01-02T10:00:00Z",
};

async function mockBi(page: Page) {
	await page.route("**/api/v1/bi/**", (route) => {
		const request = route.request();
		const url = new URL(request.url());
		const pathname = url.pathname;
		if (pathname.endsWith("/reports/r1")) {
			if (request.method() === "PUT") {
				return route.fulfill(ok({ ...REPORT, updatedAt: "2026-01-03T10:00:00Z" }));
			}
			return route.fulfill(ok(REPORT));
		}
		if (pathname.endsWith("/reports")) {
			if (request.method() === "POST") return route.fulfill(ok({ ...REPORT, id: "r2", name: "新报告" }));
			return route.fulfill(ok({ rows: [REPORT], total: 1 }));
		}
		if (pathname.endsWith("/metrics") || pathname.endsWith("/sheets")) {
			return route.fulfill(ok({ rows: [], total: 0 }));
		}
		return route.fulfill(ok({ rows: [], total: 0 }));
	});
}

test("报告列表可渲染并编辑已有报告", async ({ page }) => {
	await mockShell(page);
	await mockBi(page);
	await page.setViewportSize({ width: 1440, height: 900 });

	await page.goto("/bi/reports");
	await expect(page.getByRole("heading", { name: "报告", exact: true })).toBeVisible();
	await expect(page.getByText("报告清单", { exact: true })).toBeVisible();
	await expect(page.getByRole("table")).toBeVisible();
	await expect(page.getByText("销售分析报告", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /新增报告/ })).toBeVisible();

	await page.locator("tbody tr").filter({ hasText: "销售分析报告" }).getByRole("button", { name: "编辑" }).click();
	await expect(page).toHaveURL(/\/bi\/reports\/r1\?mode=edit/);
	await expect(page.getByPlaceholder("输入报告名称")).toHaveValue("销售分析报告");
	await expect(page.getByRole("heading", { name: "组件库", exact: true })).toBeVisible();
	await expect(page.getByText("1 个组件", { exact: true })).toBeVisible();

	await page.getByRole("button", { name: "添加标题", exact: true }).click();
	await expect(page.getByText("2 个组件", { exact: true })).toBeVisible();
	await page.getByRole("button", { name: "保存", exact: true }).click();
	await expect(page.getByText("已保存报告", { exact: true })).toBeVisible();
});

test("新建报告页可渲染空画布并切换预览模式", async ({ page }) => {
	await mockShell(page);
	await mockBi(page);

	await page.goto("/bi/reports/new?mode=edit");
	await expect(page.getByPlaceholder("输入报告名称")).toHaveValue("");
	await expect(page.getByRole("heading", { name: "组件库", exact: true })).toBeVisible();
	await expect(page.getByText("0 个组件", { exact: true })).toBeVisible();
	await expect(page.getByText("从左侧组件库添加组件", { exact: true })).toBeVisible();

	await page.getByRole("tab", { name: "预览", exact: true }).click();
	await expect(page).toHaveURL(/\/bi\/reports\/new\?mode=preview/);
	await expect(page.getByText("这份报告还没有配置组件", { exact: true })).toBeVisible();
});
