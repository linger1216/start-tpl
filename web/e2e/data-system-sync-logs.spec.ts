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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据日志" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-sync-logs",
						parentId: null,
						name: "数据日志",
						path: "/data-system/sync-logs",
						icon: "scroll-text",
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

test("数据日志页展示同步记录并支持分页", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/data-sources(\?.*)?$/, (route) =>
		route.fulfill(
			ok({ rows: [{ id: "ds1", name: "Excel 数据源", sourceType: "excel", config: { fields: [] }, share: 0, status: 1 }], total: 1 }),
		),
	);
	const rows = [
		{
			id: "run1",
			sourceId: "ds1",
			triggerKind: "manual",
			runStatus: "success",
			fetchedRows: 12,
			processedRows: 12,
			dataChanged: true,
			updatedSubjects: 3,
			createdSubjects: 1,
			updatedFields: 5,
			durationMs: 230,
			error: "",
			startedAt: "2026-12-26T09:00:00.000Z",
			finishedAt: "2026-12-26T09:00:01.000Z",
			status: 1,
		},
	];
	let lastPage = "1";
	await page.route(/\/api\/v1\/data-source-syncs(\?.*)?$/, (route) => {
		lastPage = new URL(route.request().url()).searchParams.get("page") ?? "";
		return route.fulfill(ok({ rows, total: 30 }));
	});

	await page.goto("/data-system/sync-logs");
	await expect(page.getByRole("heading", { name: "数据日志", exact: true })).toBeVisible();
	await expect(page.getByText("同步记录", { exact: true })).toBeVisible();
	await expect(page.getByRole("link", { name: "Excel 数据源" })).toBeVisible();
	await expect(page.getByText(/取 12 行/)).toBeVisible();

	// 主操作：翻到下一页
	const pagination = page.getByRole("navigation", { name: "分页" });
	await expect(pagination.getByText("共 30 条", { exact: true })).toBeVisible();
	await pagination.getByRole("button", { name: "下一页" }).click();
	await expect.poll(() => lastPage).toBe("2");
});
