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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "成品示例" })));
	await page.route("**/api/v1/menus/mine", (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "demo",
						parentId: null,
						name: "Demo",
						path: "#group/Demo",
						icon: "grid-3x3",
						sort: 7,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "screen-parent",
						parentId: "demo",
						name: "大屏",
						path: "#group/demo-screen",
						icon: "video",
						sort: 3,
						visible: 1,
						status: 1,
						type: 2,
						perm: "",
						createdAt: null,
						updatedAt: null,
					},
					{
						id: "screen-showcase",
						parentId: "screen-parent",
						name: "成品示例",
						path: "/demo/screen/showcase",
						icon: "sparkles",
						sort: 4,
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

test("成品示例页覆盖全部组件示例并支持分类与典型交互", async ({ page }) => {
	const errors: string[] = [];
	page.on("pageerror", (error) => errors.push(error.message));
	await mockShell(page);
	await page.setViewportSize({ width: 1600, height: 1000 });
	await page.goto("/demo/screen/showcase");

	await expect(page.getByRole("heading", { name: "成品示例" })).toBeVisible();
	await expect(page.locator(".showcase-card")).toHaveCount(77);
	await expect(page.locator(".showcase-config-trigger")).toHaveCount(77);
	await expect(page.locator(".showcase-section")).toHaveCount(28);
	await expect(page.locator(".showcase-section-head h2").first()).toHaveText("BorderBox");

	await page.getByRole("tab", { name: /边框成品/ }).click();
	await expect(page.locator(".showcase-card")).toHaveCount(13);
	await expect(page.locator(".scenario-content.is-borderbox1")).toHaveCount(1);
	for (let index = 1; index <= 13; index += 1) {
		await expect(page.locator(`.scenario-content.is-borderbox${index}`)).toHaveCount(1);
	}
	await expect(page.locator(".dv-border-box-11-title")).toHaveText("应急物资调拨");
	await expect(page.locator(".scenario-content.is-borderbox1 .scenario-panel-title strong")).toHaveText("城市运行总览");
	await expect(page.locator(".scenario-content.is-borderbox1 .scenario-panel-title small")).toHaveText(
		"CITY OPERATION OVERVIEW · BorderBox1",
	);
	await expect(page.locator(".scenario-content.is-borderbox11 .scenario-panel-subtitle")).toHaveText(
		"EMERGENCY SUPPLIES · BorderBox11",
	);
	expect(
		await page
			.locator(".dv-border-box-1 svg.border")
			.first()
			.evaluate((node) => getComputedStyle(node).borderTopWidth),
	).toBe("0px");
	await page.getByRole("tab", { name: /装饰成品/ }).click();
	await expect(page.locator(".showcase-card")).toHaveCount(13);
	await page.getByRole("tab", { name: /数据与容器/ }).click();
	await expect(page.locator(".showcase-card")).toHaveCount(14);
	await expect(page.locator(".showcase-section")).toHaveCount(8);
	await page.getByRole("tab", { name: /图表专题/ }).click();
	await expect(page.locator(".showcase-card")).toHaveCount(29);
	await expect(page.locator(".showcase-section")).toHaveCount(17);
	const section = (name: string) =>
		page.locator(".showcase-section").filter({ has: page.getByRole("heading", { name, exact: true }) });
	await expect(section("LineChart").locator(".showcase-card")).toHaveCount(3);
	await expect(section("BarChart").locator(".showcase-card")).toHaveCount(6);
	await expect(section("HeatGrid").locator(".showcase-card")).toHaveCount(3);
	await expect(section("ScatterChart").locator(".showcase-card")).toHaveCount(4);
	await expect(page.locator(".showcase-card").filter({ hasText: "浦锦街道事件量在各街镇中排第一" })).toBeVisible();
	await expect(page.locator(".showcase-card").filter({ hasText: "工作日上午 11 点与下午 4 点是事件高峰" })).toBeVisible();
	await expect(page.locator(".showcase-card").filter({ hasText: "办结率越高，群众满意度整体也越高" })).toBeVisible();
	await expect(page.locator(".showcase-card").filter({ hasText: "Ridgeline 分布图 · 暗色组件" })).toBeVisible();
	await expect(page.locator(".rl-figure")).toBeVisible();
	await expect(page.locator(".dvc-line-chart")).toHaveCount(3);
	await expect(page.locator(".dvc-bar-chart")).toHaveCount(6);
	await expect(page.locator(".dvc-heat-grid")).toHaveCount(3);
	await expect(page.locator(".dvc-scatter-chart")).toHaveCount(3);
	await expect(page.locator(".dvc-boxplot")).toBeVisible();
	await expect(page.locator(".dvc-funnel")).toBeVisible();
	await page.getByRole("tab", { name: /文字专题/ }).click();
	await expect(page.locator(".showcase-card")).toHaveCount(8);
	await expect(page.locator(".text-overview")).toHaveCount(8);
	await expect(page.locator(".text-scene").filter({ hasText: "诉件概览" })).toBeVisible();
	await page.getByRole("tab", { name: /全部/ }).click();
	await expect(page.locator(".showcase-card")).toHaveCount(77);

	const slotMetrics = async () =>
		page.locator(".showcase-card").evaluateAll((cards) =>
			cards.map((card) => {
				const rect = card.getBoundingClientRect();
				const panelRect = card.querySelector(".showcase-panel-content")?.getBoundingClientRect();
				return {
					cardW: Math.round(rect.width * 100) / 100,
					cardH: Math.round(rect.height * 100) / 100,
					panelW: Math.round((panelRect?.width ?? 0) * 100) / 100,
					panelH: Math.round((panelRect?.height ?? 0) * 100) / 100,
				};
			}),
		);
	const size1920 = await slotMetrics();
	expect(new Set(size1920.map((item) => `${item.cardW}x${item.cardH}`)).size).toBe(1);
	expect(size1920[0].cardW).toBeCloseTo(360, 1);
	expect(size1920[0].cardH).toBeCloseTo(908 / 3, 1);
	expect(size1920[0].panelW).toBeCloseTo(360, 1);
	expect(size1920[0].panelH).toBeCloseTo(908 / 3, 1);
	await page.getByRole("button", { name: /3840 · 双栏/ }).click();
	const size3840 = await slotMetrics();
	expect(new Set(size3840.map((item) => `${item.cardW}x${item.cardH}`)).size).toBe(1);
	expect(size3840[0].cardW).toBeCloseTo(373, 1);
	expect(size3840[0].cardH).toBeCloseTo(908 / 3, 1);
	expect(size3840[0].panelW).toBeCloseTo(373, 1);
	expect(size3840[0].panelH).toBeCloseTo(908 / 3, 1);
	await page.getByRole("button", { name: /1920 · 单栏/ }).click();

	// 暂停模拟，避免自动时钟影响断言。
	await page.getByRole("button", { name: /暂停模拟/ }).click();
	await expect(page.getByRole("button", { name: /继续模拟/ })).toBeVisible();


	const borderCard = page.locator(".showcase-card").filter({ hasText: "城市运行总览" });
	await borderCard.getByRole("button", { name: "打开组件配置" }).click();
	await page.locator('[data-slot="popover-content"]').getByRole("combobox", { name: "边框样式" }).click();
	await page.getByRole("option", { name: "BorderBox4" }).click();
	await expect(borderCard.locator(".dv-border-box-4")).toHaveCount(1);
	await page.locator('[data-slot="popover-content"]').getByRole("button", { name: "恢复默认" }).click();
	await expect(borderCard.locator(".dv-border-box-1")).toHaveCount(1);
	await page.keyboard.press("Escape");

	const arrowConfigCard = page.locator(".showcase-card").filter({ hasText: "双向标题分隔" });
	await arrowConfigCard.getByRole("button", { name: "打开组件配置" }).click();
	await page.locator('[data-slot="popover-content"]').getByRole("button", { name: "主题配色：紫罗兰" }).click();
	await page.locator('[data-slot="popover-content"]').getByRole("switch", { name: "翻转方向" }).click();
	await expect(arrowConfigCard.locator(".showcase-status")).toContainText("反向");
	await page.locator('[data-slot="popover-content"]').getByRole("button", { name: "恢复默认" }).click();
	await expect(arrowConfigCard.locator(".showcase-status")).toContainText("正向");
	await page.keyboard.press("Escape");

	const flopCard = page.locator(".showcase-card").filter({ hasText: "今日累计上报" });
	await flopCard.getByRole("button", { name: "打开组件配置" }).click();
	await page.locator('[data-slot="popover-content"]').getByRole("textbox", { name: "后缀文字" }).fill("单");
	await expect(flopCard.locator(".showcase-status")).toContainText("单（自动");
	await page.keyboard.press("Escape");

	const overviewCard = page.locator(".showcase-card").filter({ hasText: "城市运行总览" });
	const overviewAction = overviewCard.locator(".showcase-panel-tools").getByRole("button", { name: "模拟上报" });
	await expect(overviewAction).toBeVisible();
	await expect(overviewAction.locator("svg")).toHaveCount(1);
	await expect(overviewAction).toHaveText("");
	await expect(
		overviewCard.locator(".showcase-panel-tools").getByRole("button", { name: "打开组件配置" }),
	).toBeVisible();
	const eventsBefore = await overviewCard.locator(".scenario-overview-item strong").first().textContent();
	await overviewCard.getByRole("button", { name: "模拟上报" }).click();
	const eventsAfter = await overviewCard.locator(".scenario-overview-item strong").first().textContent();
	expect(eventsAfter).not.toBe(eventsBefore);

	const arrowCard = page.locator(".showcase-card").filter({ hasText: "双向标题分隔" });
	await expect(arrowCard.locator(".showcase-status")).toContainText("正向");
	await arrowCard.getByRole("button", { name: "翻转方向" }).click();
	await expect(arrowCard.locator(".showcase-status")).toContainText("反向");

	const waterCard = page.locator(".showcase-card").filter({ hasText: "水库水位监测" });
	await expect(waterCard.locator(".showcase-status")).toContainText("当前水位 68%");
	await waterCard.getByRole("button", { name: "加水 +5%" }).click();
	await expect(waterCard.locator(".showcase-status")).toContainText("当前水位 73%");

	const eventsCard = page.locator(".showcase-card").filter({ hasText: "实时事件流转" });
	await eventsCard.locator(".dv-scroll-board .row-item .ceil").first().dispatchEvent("click");
	const screenDialog = page.getByRole("dialog");
	await expect(screenDialog).toBeVisible();
	await screenDialog.getByRole("tab", { name: "处置流程" }).click();
	await expect(screenDialog.locator(".screen-dialog-body.screen-dialog-timeline")).toBeVisible();
	await screenDialog.getByRole("tab", { name: "指挥调度" }).click();
	await expect(screenDialog.locator(".screen-dialog-body.screen-dialog-dispatch")).toBeVisible();
	await screenDialog.getByRole("button", { name: "关闭弹窗" }).click();
	await expect(screenDialog).toHaveCount(0);

	const alertsCard = page.locator(".showcase-card").filter({ hasText: "设备告警轮播" });
	const initialAlertRow = await alertsCard.locator(".dv-scroll-board .row-item").first().textContent();
	await expect
		.poll(async () => (await alertsCard.locator(".dv-scroll-board .row-item").first().textContent()) ?? "", {
			timeout: 8_000,
		})
		.not.toBe(initialAlertRow);

	const loadingCard = page.locator(".showcase-card").filter({ hasText: "12345 工单同步" });
	await loadingCard.getByRole("button", { name: "模拟完成" }).click();
	await expect(loadingCard.locator(".showcase-done-state")).toContainText("同步完成");

	const fullScreenCard = page.locator(".showcase-card").filter({ hasText: "FULLSCREEN CONTAINER" });
	await fullScreenCard.getByRole("button", { name: "全屏投放" }).click();
	await expect(page.locator(".showcase-fullscreen-open")).toBeVisible();
	await page.locator(".showcase-fullscreen-exit").click();
	await expect(page.locator(".showcase-fullscreen-open")).toHaveCount(0);

	expect(errors).toEqual([]);
});
