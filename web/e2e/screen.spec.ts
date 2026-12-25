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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "大屏" })));
	await page.route("**/api/v1/menus/mine", (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "demo-screen",
						parentId: null,
						name: "大屏",
						path: "#group/demo-screen",
						icon: "video",
						sort: 1,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "demo-screen-1920",
						parentId: "demo-screen",
						name: "1920×1080",
						path: "/demo/screen/1920",
						icon: "layout-panel-top",
						sort: 1,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "demo-screen-3840",
						parentId: "demo-screen",
						name: "3840×1080",
						path: "/demo/screen/3840",
						icon: "layout-dashboard",
						sort: 2,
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

test("1920×1080 大屏渲染 3+3 面板与 GIS 地图", async ({ page }) => {
	const errors: string[] = [];
	page.on("pageerror", (error) => errors.push(error.message));
	await mockShell(page);
	await page.setViewportSize({ width: 1600, height: 1000 });
	await page.goto("/demo/screen/1920");
	await expect(page.getByRole("heading", { name: /城市运行大屏 · 1920 × 1080/ })).toBeVisible();
	await expect(page.locator(".dv-screen")).toHaveCount(1);
	await expect(page.locator(".dv-screen-side").first().locator(".dv-screen-panel-frame")).toHaveCount(3);
	await expect(page.locator(".dv-screen-side").last().locator(".dv-screen-panel-frame")).toHaveCount(3);
	const map = page.locator(".dv-screen-map .leaflet-container");
	await expect(map).toBeVisible();
	await expect(map).toHaveAttribute("data-scatter-zoom", "13");
	await expect(page.locator(".dv-screen-map-chip")).toHaveCount(4);
	await expect(page.locator(".dv-screen-scatter-cluster").first()).toBeVisible();

	await page.getByRole("button", { name: /小区/ }).click();
	await expect(page.locator(".dv-screen-scatter-cluster").first()).toBeVisible();
	const zoomBefore = Number(await map.getAttribute("data-scatter-zoom"));
	await page.locator(".dv-screen-scatter-cluster").first().click();
	await expect
		.poll(async () => Number(await map.getAttribute("data-scatter-zoom")), { timeout: 8_000 })
		.toBeGreaterThan(zoomBefore);

	await page.getByRole("button", { name: /消防网格/ }).click();
	const point = page.locator(".dv-screen-scatter-point").first();
	await expect(point).toBeVisible();
	await point.click();
	const mapDialog = page.locator(".dv-screen-map-dialog");
	await expect(mapDialog).toBeVisible();
	await expect(mapDialog).toContainText("消防网格");
	await mapDialog.getByRole("button", { name: "关闭详情弹窗" }).click();
	await expect(mapDialog).toHaveCount(0);
	expect(errors).toEqual([]);
});

test("3840×1080 大屏每侧渲染 6 个面板（两列三行）", async ({ page }) => {
	const errors: string[] = [];
	page.on("pageerror", (error) => errors.push(error.message));
	await mockShell(page);
	await page.setViewportSize({ width: 1600, height: 1000 });
	await page.goto("/demo/screen/3840");
	await expect(page.getByRole("heading", { name: /城市运行大屏 · 3840 × 1080/ })).toBeVisible();
	await expect(page.locator(".dv-screen-side").first().locator(".dv-screen-panel-frame")).toHaveCount(6);
	await expect(page.locator(".dv-screen-side").last().locator(".dv-screen-panel-frame")).toHaveCount(6);
	await expect(page.locator(".dv-screen-side").first()).toHaveClass(/dv-screen-side/);
	await expect(page.locator(".dv-screen-map .leaflet-container")).toBeVisible();
	expect(errors).toEqual([]);
});
