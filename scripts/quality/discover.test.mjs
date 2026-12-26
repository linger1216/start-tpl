import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { CATEGORY_ORDER, discoverTestInventory } from "./discover.mjs";

async function withTempRoot(callback) {
	const root = await mkdtemp(path.join(os.tmpdir(), "quality-discover-"));
	try {
		return await callback(root);
	} finally {
		await rm(root, { recursive: true, force: true });
	}
}

async function writeFixture(root, rel, content) {
	const fullPath = path.join(root, rel);
	await mkdir(path.dirname(fullPath), { recursive: true });
	await writeFile(fullPath, content);
}

test("自动发现仓库内三类测试且类别/ID 合法", async () => {
	const root = new URL("../..", import.meta.url).pathname;
	const items = await discoverTestInventory(root);
	const bySource = { go: 0, web: 0, e2e: 0 };
	const ids = new Set();
	for (const item of items) {
		assert.ok(item.id && item.file && item.title && item.name && item.source, `字段不完整: ${JSON.stringify(item)}`);
		assert.ok(CATEGORY_ORDER.includes(item.category), `未知类别: ${item.category}`);
		assert.ok(!ids.has(item.id), `id 重复: ${item.id}`);
		ids.add(item.id);
		bySource[item.source] += 1;
		if (item.source === "go") {
			assert.match(item.id, /^go:stacktpl\/.+:Test[A-Za-z0-9_]+$/);
			assert.match(item.name, /^Test[A-Za-z0-9_]+$/);
			assert.match(item.title, /[\u4e00-\u9fff]/, `Go 测试缺少中文目的说明: ${item.name} → ${item.title}`);
			assert.notEqual(item.title, item.name, `Go 测试不应直接展示类名: ${item.name}`);
		}
		if (item.source === "web") {
			assert.match(item.id, /^web:web\/src\/.+\.test\.tsx?:/);
		}
		if (item.source === "e2e") {
			assert.match(item.id, /^e2e:web\/e2e\/.+\.spec\.ts:/);
		}
	}
	assert.ok(items.length >= 500, `测试总数偏少: ${items.length}`);
	assert.ok(bySource.go >= 450, `Go 测试数量异常: ${bySource.go}`);
	assert.ok(bySource.web >= 40, `前端单测数量异常: ${bySource.web}`);
	assert.ok(bySource.e2e >= 8, `e2e 测试数量异常: ${bySource.e2e}`);
});

test("Go 测试目的说明覆盖表没有失效键", async () => {
	const fs = await import("node:fs/promises");
	const root = new URL("../..", import.meta.url);
	const items = await discoverTestInventory(root.pathname);
	const goNames = new Set(items.filter((item) => item.source === "go").map((item) => item.name));
	const descriptions = JSON.parse(await fs.readFile(new URL("quality/go-test-descriptions.json", root), "utf8"));
	const unknown = Object.keys(descriptions.tests ?? {}).filter((name) => !goNames.has(name));
	assert.deepEqual(unknown, [], `描述覆盖表包含不存在的测试名: ${unknown.join(", ")}`);
});

test("自动发现包含六类中的权限/安全/代码质量/用户体验用例", async () => {
	const root = new URL("../..", import.meta.url).pathname;
	const items = await discoverTestInventory(root);
	const categories = new Set(items.map((item) => item.category));
	for (const category of ["functional", "permission", "security", "code-quality", "ux"]) {
		assert.ok(categories.has(category), `缺少类别 ${category}`);
	}
	const perm = items.find((item) => item.id === "go:stacktpl/server/internal/library/perm:TestMatches");
	assert.ok(perm, "缺少权限用例 TestMatches");
	assert.equal(perm.category, "permission");
	const schema = items.find((item) => item.file.includes("library/schema/schema_test.go"));
	assert.ok(schema, "缺少 schema 守卫测试");
	assert.equal(schema.category, "code-quality");
});

test("前端测试标题支持 test/it 与括号之间的空白", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(root, "go.mod", "module example.com/demo\n");
		await writeFixture(
			root,
			"web/src/lib/space.test.ts",
			"test (\"空白后标题\", () => {});\nit  ('单引号标题', () => {});\ntest\t(`模板标题`, () => {});\n",
		);
		const items = await discoverTestInventory(root);
		const titles = items.filter((item) => item.source === "web").map((item) => item.name);
		assert.deepEqual([...titles].sort(), ["单引号标题", "模板标题", "空白后标题"].sort());
	});
});

test("自动发现按路径与标题归类六大类别", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(root, "go.mod", "module example.com/demo\n");
		await writeFixture(
			root,
			"server/internal/library/perm/perm_test.go",
			"package perm\n// TestMatches 匹配权限码\nfunc TestMatches(t *testing.T) {}\n",
		);
		await writeFixture(
			root,
			"server/internal/library/schema/schema_test.go",
			"package schema\n// TestSchema 校验表结构\nfunc TestSchema(t *testing.T) {}\n",
		);
		await writeFixture(
			root,
			"server/internal/middleware/foo_test.go",
			"package middleware\n// TestHeader 校验安全响应头\nfunc TestHeader(t *testing.T) {}\n",
		);
		await writeFixture(
			root,
			"server/internal/service/perf/bench_test.go",
			"package perf\n// TestBenchLatency 校验耗时\nfunc TestBenchLatency(t *testing.T) {}\n",
		);
		await writeFixture(
			root,
			"server/internal/service/quality/quality_test.go",
			"package quality\n// TestQualityFlow 校验质量流程\nfunc TestQualityFlow(t *testing.T) {}\n",
		);
		await writeFixture(root, "web/src/lib/perm.test.ts", 'test("权限校验", () => {});\n');
		await writeFixture(root, "web/src/lib/security.test.ts", 'test("安全会话", () => {});\n');
		await writeFixture(root, "web/src/lib/perf.test.ts", 'test("性能优化", () => {});\n');
		await writeFixture(root, "web/src/lib/diff.test.ts", 'test("格式 diff", () => {});\n');
		await writeFixture(root, "web/src/lib/ui.test.ts", 'test("弹窗滚动交互", () => {});\n');
		await writeFixture(root, "web/src/lib/plain.test.ts", 'test("普通功能", () => {});\n');
		await writeFixture(root, "web/e2e/quality.spec.ts", 'test("质量管理页", async () => {});\n');
		await writeFixture(root, "web/e2e/ux-baseline.spec.ts", 'test("登录页基线", async () => {});\n');
		await writeFixture(root, "web/e2e/foo.spec.ts", 'test("普通页面", async () => {});\n');
		const items = await discoverTestInventory(root);
		const categoryOf = (needle) => items.find((item) => item.id.includes(needle))?.category;
		assert.equal(categoryOf("TestMatches"), "permission");
		assert.equal(categoryOf("TestSchema"), "code-quality");
		assert.equal(categoryOf("TestHeader"), "security");
		assert.equal(categoryOf("TestBenchLatency"), "performance");
		assert.equal(categoryOf("TestQualityFlow"), "functional");
		assert.equal(categoryOf("web/src/lib/perm.test.ts"), "permission");
		assert.equal(categoryOf("web/src/lib/security.test.ts"), "security");
		assert.equal(categoryOf("web/src/lib/perf.test.ts"), "performance");
		assert.equal(categoryOf("web/src/lib/diff.test.ts"), "code-quality");
		assert.equal(categoryOf("web/src/lib/ui.test.ts"), "ux");
		assert.equal(categoryOf("web/src/lib/plain.test.ts"), "functional");
		assert.equal(categoryOf("e2e:web/e2e/quality.spec.ts"), "ux");
		assert.equal(categoryOf("e2e:web/e2e/ux-baseline.spec.ts"), "ux");
		assert.equal(categoryOf("e2e:web/e2e/foo.spec.ts"), "functional");
	});
});

test("Go 测试标题优先取描述表与中文注释并回退词表翻译", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(root, "go.mod", "module example.com/demo\n");
		await writeFixture(
			root,
			"server/a/a_test.go",
			"package a\n// TestCommented 直接取中文注释\nfunc TestCommented(t *testing.T) {}\n// TestOverridden 会被描述表覆盖\nfunc TestOverridden(t *testing.T) {}\nfunc TestLoadConfig(t *testing.T) {}\n",
		);
		await writeFixture(
			root,
			"quality/go-test-descriptions.json",
			JSON.stringify({
				files: { "server/a/a_test.go": "示例模块" },
				words: { load: "加载", config: "配置" },
				tests: { TestOverridden: "描述表覆盖标题" },
			}),
		);
		const items = await discoverTestInventory(root);
		const byName = Object.fromEntries(items.map((item) => [item.name, item.title]));
		assert.equal(byName.TestCommented, "直接取中文注释");
		assert.equal(byName.TestOverridden, "描述表覆盖标题");
		assert.equal(byName.TestLoadConfig, "示例模块：加载配置");
	});
});

test("前端单测标题支持多种引号与重复标题编号", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(
			root,
			"web/src/lib/titles.test.ts",
			'test("重复标题", () => {});\ntest("重复标题", () => {});\nit(\'单引号标题\', () => {});\ntest(`反引号标题`, () => {});\n',
		);
		const items = await discoverTestInventory(root);
		const ids = items.map((item) => item.id);
		assert.equal(ids.length, 4);
		assert.ok(ids.includes("web:web/src/lib/titles.test.ts:重复标题"));
		assert.ok(ids.includes("web:web/src/lib/titles.test.ts:重复标题#2"));
		assert.ok(ids.includes("web:web/src/lib/titles.test.ts:单引号标题"));
		assert.ok(ids.includes("web:web/src/lib/titles.test.ts:反引号标题"));
	});
});
