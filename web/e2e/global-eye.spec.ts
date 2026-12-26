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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "全球眼视频" })));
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

const CHANNEL = {
	id: "ch1",
	parentId: "dev1",
	name: "测试通道",
	sort: 0,
	kind: "channel",
	online: true,
	raw: {
		channelId: "ch1",
		channelName: "测试通道",
		isOnline: true,
		deviceName: "测试设备",
	},
	depth: 2,
	children: [],
};

const DEVICE = {
	id: "dev1",
	parentId: "org1",
	name: "测试设备",
	sort: 0,
	kind: "device",
	online: null,
	raw: { deviceId: "dev1", deviceName: "测试设备" },
	depth: 1,
	children: [CHANNEL],
};

const ORG = {
	id: "org1",
	parentId: null,
	name: "测试组织",
	sort: 0,
	kind: "org",
	online: null,
	raw: { orgCode: "ORG001", orgName: "测试组织" },
	depth: 0,
	children: [DEVICE],
};

test("全球眼视频页可展开通道树、选择通道并播放", async ({ page }) => {
	await mockShell(page);
	await page.route("**/api/v1/global-eye/accounts", (route) => route.fulfill(ok({ rows: [{ username: "acct1" }] })));
	await page.route("**/api/v1/global-eye/tree**", (route) => route.fulfill(ok({ rows: [ORG] })));
	await page.route("**/api/v1/global-eye/stream-url**", (route) =>
		route.fulfill(
			ok({
				url: "http://127.0.0.1:4180/__mock__/live.m3u8",
				httpPlayerUrl: null,
			}),
		),
	);
	await page.route("**/__mock__/live.m3u8**", (route) =>
		route.fulfill({
			status: 200,
			contentType: "application/vnd.apple.mpegurl",
			body: "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:10\n#EXT-X-MEDIA-SEQUENCE:0\n#EXTINF:10,\nsegment.ts\n#EXT-X-ENDLIST\n",
		}),
	);
	await page.route("**/__mock__/segment.ts**", (route) =>
		route.fulfill({ status: 200, contentType: "video/mp2t", body: "" }),
	);

	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto("/global-eye");
	await expect(page.getByRole("heading", { name: "全球眼视频", exact: true })).toBeVisible();
	await expect(page.getByRole("tab", { name: "acct1", exact: true })).toBeVisible();
	await expect(page.getByText("通道树", { exact: true })).toBeVisible();
	await expect(page.getByRole("tree", { name: "视频通道树" })).toBeVisible();

	await page.getByRole("treeitem").filter({ hasText: "测试组织" }).click();
	await page.getByRole("treeitem").filter({ hasText: "测试设备" }).click();
	await page.getByRole("treeitem").filter({ hasText: "测试通道" }).click();

	await expect(page.getByText("通道 · ch1", { exact: true })).toBeVisible();
	await expect(page.getByText("通道名称", { exact: true })).toBeVisible();
	await page.getByRole("button", { name: "播放", exact: true }).click();
	await expect(page.locator("video")).toBeVisible();
	await expect(page.getByRole("button", { name: "停止", exact: true })).toBeVisible();
});
