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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "GIS管理" })));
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

const GEOMETRY = "POLYGON ((121.38 31.10, 121.40 31.10, 121.40 31.12, 121.38 31.12, 121.38 31.10))";

const GRID = {
	id: 101,
	kind: "片区网格",
	level: 1,
	code: "G001",
	name: "第一网格",
	parentCode: null,
	jiedao: "浦锦街道",
	ztype: null,
	areaMeters: 100000,
	centerLng: 121.39,
	centerLat: 31.11,
	geometry: GEOMETRY,
	attrs: null,
	hasGeometry: true,
};

const SUMMARY = {
	grids: 5,
	areaGrids: 1,
	fireGrids: 2,
	dutyGrids: 2,
	communities: 3,
	buildings: 7,
	pois: 9,
	villages: 4,
};

test("GIS 管理页可加载网格树、勾选上图并展示详情", async ({ page }) => {
	await mockShell(page);
	await page.route("**/appmaptile**", (route) =>
		route.fulfill({
			status: 200,
			contentType: "image/png",
			body: Buffer.from(
				"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
				"base64",
			),
		}),
	);
	await page.route("**/api/v1/gis/**", (route) => {
		const pathname = new URL(route.request().url()).pathname;
		if (pathname === "/api/v1/gis/summary") return route.fulfill(ok(SUMMARY));
		if (pathname === "/api/v1/gis/grids/101") return route.fulfill(ok(GRID));
		if (pathname === "/api/v1/gis/grids") return route.fulfill(ok({ rows: [GRID] }));
		if (pathname === "/api/v1/gis/geometries") {
			return route.fulfill(
				ok({
					rows: [
						{
							id: GRID.id,
							kind: "grid",
							name: GRID.name,
							geometry: GEOMETRY,
							centerLng: GRID.centerLng,
							centerLat: GRID.centerLat,
						},
					],
				}),
			);
		}
		return route.fulfill(ok({ rows: [] }));
	});

	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/gis");
	await expect(page.getByRole("heading", { name: "GIS管理", exact: true })).toBeVisible();
	await expect(page.getByRole("tree", { name: "GIS 空间数据树" })).toBeVisible();
	await expect(page.locator(".leaflet-container")).toBeVisible();

	await expect(page.getByText("浦锦街道", { exact: true })).toBeVisible();
	await page.getByPlaceholder("按名称 / 编码 / 地址 / 分类过滤…").fill("第一网格");
	await expect(page.getByRole("checkbox", { name: "勾选 第一网格" })).toBeVisible();
	await page.getByRole("checkbox", { name: "勾选 第一网格" }).click();

	await expect(page.getByText("已选节点 1", { exact: true })).toBeVisible();
	await expect(page.getByText("已上图 1", { exact: true })).toBeVisible();
	await expect(page.getByText("#101", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: "关闭详情", exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: "定位", exact: true })).toBeVisible();
});
