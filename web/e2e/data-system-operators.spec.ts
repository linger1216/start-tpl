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
	await page.route("**/api/v1/auth/access**", (route) => route.fulfill(ok({ allowed: true, pageName: "数据算子" })));
	await page.route(/\/api\/v1\/menus\/mine(\?.*)?$/, (route) =>
		route.fulfill(
			ok({
				rows: [
					{
						id: "data-system-operators",
						parentId: null,
						name: "数据算子",
						path: "/data-system/operators",
						icon: "sliders-horizontal",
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

const OPERATOR = {
	id: "concat",
	name: "文本拼接",
	summary: "把多个输入槽按顺序拼成一段文本。",
	type: "text",
	params: [{ key: "sep", label: "分隔符", default: "-" }],
	inputs: [
		{ key: "a", label: "左值" },
		{ key: "b", label: "右值" },
	],
	outputs: [{ key: "out", label: "结果" }],
	samples: [{ a: "tab", b: "clos" }],
};

test("数据算子页展示算子目录并查看详情与效果预览", async ({ page }) => {
	await mockShell(page);
	let previewCalled = false;
	await page.route(/\/api\/v1\/data-operators\/concat\/previews(\?.*)?$/, (route) => {
		previewCalled = true;
		return route.fulfill(
			ok({
				samples: [{ inputs: { a: "tab", b: "clos" }, outputs: { out: "tab-clos" } }],
			}),
		);
	});
	await page.route(/\/api\/v1\/data-operators(\?.*)?$/, (route) =>
		route.fulfill(ok({ rows: [OPERATOR], total: 1 })),
	);

	await page.goto("/data-system/operators");
	await expect(page.getByRole("heading", { name: "数据算子", exact: true })).toBeVisible();
	await expect(page.getByText("文本拼接", { exact: true })).toBeVisible();
	await expect(page.getByText("把多个输入槽按顺序拼成一段文本。", { exact: true })).toBeVisible();

	// 主操作：打开算子详情并触发效果预览
	await page.getByRole("button", { name: "打开「文本拼接」详情" }).click();
	await expect(page.getByRole("dialog").getByRole("heading", { name: "文本拼接" })).toBeVisible();
	await expect(page.getByText("效果预览")).toBeVisible();
	await expect.poll(() => previewCalled).toBe(true);
	await expect(page.getByText("tab-clos")).toBeVisible();
});
