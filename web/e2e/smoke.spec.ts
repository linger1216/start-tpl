import { expect, test } from "@playwright/test";

const ok = (data: unknown) => ({
	status: 200,
	contentType: "application/json",
	body: JSON.stringify({ code: 0, message: "OK", data }),
});

test("登录页可打开并跳转找回密码", async ({ page }) => {
	await page.route("**/api/v1/auth/session", (route) =>
		route.fulfill({
			status: 401,
			contentType: "application/json",
			body: JSON.stringify({ code: 40100, message: "请先登录", data: null }),
		}),
	);
	await page.route("**/api/v1/auth/captcha", (route) => route.fulfill(ok({ enabled: false })));
	await page.goto("/login");
	await expect(page.locator("#login-email")).toBeVisible();
	await expect(page.locator("#login-password")).toBeVisible();
	await page.getByRole("link", { name: /忘记密码/ }).click();
	await expect(page).toHaveURL(/forgot-password/);
	await expect(page.getByRole("button", { name: /发送|重置|提交/ }).first()).toBeVisible();
});

test("图表示例页可渲染并支持区间/悬停/锁定交互", async ({ page }) => {
	await page.route("**/api/v1/auth/session", (route) =>
		route.fulfill(ok({ id: "u1", name: "测试管理员", email: "admin@example.com" })),
	);
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "图表" })));
	await page.route("**/api/v1/menus/mine", (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "demo-charts",
						parentId: null,
						name: "图表",
						path: "/demo/charts",
						icon: "bar-chart-3",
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
	await page.route("**/api/v1/params/**", (route) => route.fulfill(ok({ value: "rail" })));
	await page.route("**/api/v1/notices**", (route) => route.fulfill(ok({ items: [], unread: 0 })));
	await page.route("**/api/v1/task-actions/badge", (route) => route.fulfill(ok({ pending: 0, dueSoon: 0, overdue: 0 })));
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

	await page.goto("/demo/charts");
	await expect(page.getByRole("heading", { name: "图表", exact: true })).toBeVisible();
	await expect(page.locator(".lf-chart")).toHaveCount(6);
	await page.getByRole("tab", { name: "近 60 天" }).click();
	await expect(page.getByText(/近 60 天事件量/)).toBeVisible();

	const ranking = page.locator(".lf-chart").first();
	const firstHotspot = ranking.locator('[role="button"]').first();
	await firstHotspot.hover();
	await expect(page.getByText("事件总量").first()).toBeVisible();
	await firstHotspot.click();
	await expect(page.getByText(/已锁定：/).first()).toBeVisible();

	await page.getByRole("button", { name: /重播动画/ }).first().click();
	await expect(page.locator(".lf-chart")).toHaveCount(6);

	await expect(page.locator(".rl-figure")).toBeVisible();
	await page.locator(".rl-plot").focus();
	await page.keyboard.press("ArrowDown");
	await expect(page.locator(".rl-tooltip")).toBeVisible();
});
