import { expect, type Page, test } from "@playwright/test";

const ok = (data: unknown) => ({
	status: 200,
	contentType: "application/json",
	body: JSON.stringify({ code: 0, message: "OK", data }),
});

async function mockGuestSession(page: Page) {
	await page.route("**/api/v1/auth/session", (route) =>
		route.fulfill({
			status: 401,
			contentType: "application/json",
			body: JSON.stringify({ code: 40100, message: "请先登录", data: null }),
		}),
	);
	await page.route("**/api/v1/auth/captcha", (route) => route.fulfill(ok({ enabled: false })));
}

async function horizontalOverflow(page: Page) {
	return page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
}

test("登录页在移动端与桌面端无横向滚动且表单可访问", async ({ page }) => {
	await mockGuestSession(page);
	for (const viewport of [
		{ width: 375, height: 812 },
		{ width: 1440, height: 900 },
	]) {
		await page.setViewportSize(viewport);
		await page.goto("/login");
		await expect(page.getByLabel("邮箱")).toBeVisible();
		await expect(page.getByLabel("密码", { exact: true })).toBeVisible();
		await expect(page.getByRole("button", { name: "登录" })).toBeVisible();
		expect(await horizontalOverflow(page)).toBeLessThanOrEqual(1);
	}
});

test("找回密码页移动端无横向滚动且主操作可达", async ({ page }) => {
	await mockGuestSession(page);
	await page.setViewportSize({ width: 375, height: 812 });
	await page.goto("/forgot-password");
	await expect(page.getByRole("button", { name: /发送|重置|提交/ }).first()).toBeVisible();
	expect(await horizontalOverflow(page)).toBeLessThanOrEqual(1);
});
