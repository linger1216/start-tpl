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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "文件管理" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "settings-files",
						parentId: null,
						name: "文件管理",
						path: "/settings/files",
						icon: "files",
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

test("文件管理页可渲染并打开上传文件弹窗", async ({ page }) => {
	await mockShell(page);
	await page.route(/\/api\/v1\/params\/file\.allow_ext(\?.*)?$/, (route) =>
		route.fulfill(ok({ value: ".xlsx,.xls,.pdf,.png" })),
	);
	await page.route(/\/api\/v1\/params\/file\.max_size_mb(\?.*)?$/, (route) => route.fulfill(ok({ value: "20" })));
	await page.route(/\/api\/v1\/files(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				items: [
					{
						id: "f1",
						bucket: "private",
						objectKey: "files/2026/sample.pdf",
						originName: "sample.pdf",
						ext: ".pdf",
						contentType: "application/pdf",
						size: 2048,
						hash: "abc123",
						status: 1,
						thumbUrl: null,
						createTime: null,
						updateTime: null,
					},
				],
				total: 1,
				stats: { total: 1, ready: 1, size: 2048 },
			}),
		),
	);

	await page.goto("/settings/files");
	await expect(page.getByRole("heading", { name: "文件管理", exact: true })).toBeVisible();
	await expect(page.getByText("文件清单", { exact: true })).toBeVisible();
	await expect(page.getByText("sample.pdf", { exact: true })).toBeVisible();
	await expect(page.getByRole("button", { name: /上传文件/ })).toBeVisible();

	// 主操作：打开上传文件弹窗
	await page.getByRole("button", { name: /上传文件/ }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "上传文件" })).toBeVisible();
	await expect(page.getByRole("dialog").getByText("全部存到哪个桶", { exact: true })).toBeVisible();
});
