import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { run as runE2eTests } from "./checks/e2e-tests.mjs";
import { run as runGoTests } from "./checks/go-tests.mjs";
import { run as runWebTests } from "./checks/web-tests.mjs";

async function withTempRoot(callback) {
	const root = await mkdtemp(path.join(os.tmpdir(), "quality-runner-"));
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

test("e2e-tests 检查解析 Playwright JSON 报告并映射用例状态", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(
			root,
			"web/e2e/quality.spec.ts",
			'test("质量管理页展示", async () => {});\ntest("标题未执行", async () => {});\n',
		);
		const progress = [];
		const failed = await runE2eTests({
			root,
			reportProgress: (text) => progress.push(text),
			runCommand: async () => ({
				exitCode: 1,
				stdout: JSON.stringify({
					suites: [
						{
							file: "quality.spec.ts",
							specs: [
								{
									title: "质量管理页展示",
									tests: [{ results: [{ status: "failed", error: { message: "boom line\nsecond" } }] }],
								},
							],
							suites: [{ specs: [{ title: "标题未执行", tests: [{ results: [{ status: "skipped" }] }] }] }],
						},
					],
				}),
				stderr: "",
			}),
		});
		assert.equal(failed.status, "failed");
		assert.match(failed.reason, /e2e 未通过：失败 1/);
		assert.equal(failed.metrics.testsTotal, 2);
		assert.equal(failed.metrics.testsFailed, 1);
		assert.equal(failed.metrics.testsUnverified, 1);
		const statuses = Object.fromEntries(failed.tests.map((item) => [item.id, item.status]));
		assert.equal(statuses["e2e:web/e2e/quality.spec.ts:质量管理页展示"], "failed");
		assert.equal(statuses["e2e:web/e2e/quality.spec.ts:标题未执行"], "unverified");
		assert.match(failed.evidence, /web\/e2e\/quality\.spec\.ts › 质量管理页展示 — boom line/);
		assert.ok(progress.some((text) => text.includes("Playwright e2e 共 2 个用例")));

		const passed = await runE2eTests({
			root,
			runCommand: async () => ({
				exitCode: 0,
				stdout: JSON.stringify({
					suites: [
						{
							file: "quality.spec.ts",
							specs: [
								{ title: "质量管理页展示", tests: [{ results: [{ status: "passed" }] }] },
								{ title: "标题未执行", tests: [{ results: [{ status: "passed" }] }] },
							],
						},
					],
				}),
				stderr: "",
			}),
		});
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.testsPassed, 2);

		const unparsable = await runE2eTests({
			root,
			runCommand: async () => ({ exitCode: 0, stdout: "not-json", stderr: "" }),
		});
		assert.equal(unparsable.status, "unverified");
		const crashed = await runE2eTests({
			root,
			runCommand: async () => ({ exitCode: 1, stdout: "not-json", stderr: "boom" }),
		});
		assert.equal(crashed.status, "failed");
		const missing = await runE2eTests({
			root,
			runCommand: async () => ({
				exitCode: null,
				stdout: "",
				stderr: "",
				spawnError: { code: "ENOENT", message: "缺 pnpm" },
			}),
		});
		assert.equal(missing.status, "unverified");
		const timedOut = await runE2eTests({
			root,
			runCommand: async () => ({ exitCode: null, stdout: "", stderr: "", timedOut: true }),
		});
		assert.equal(timedOut.status, "failed");
	});
});

test("go-tests 检查解析 go test -json 输出并上报进度", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(root, "go.mod", "module example.com/demo\n");
		await writeFixture(
			root,
			"server/demo/demo_test.go",
			"package demo\n// TestAlpha 验证通过场景\nfunc TestAlpha(t *testing.T) {}\n// TestBeta 验证跳过场景\nfunc TestBeta(t *testing.T) {}\n",
		);
		const passLines = [
			{ Action: "run", Package: "example.com/demo/server/demo", Test: "TestAlpha" },
			{ Action: "pass", Package: "example.com/demo/server/demo", Test: "TestAlpha" },
			{ Action: "pass", Package: "example.com/demo/server/demo", Test: "TestAlpha/sub" },
			{ Action: "skip", Package: "example.com/demo/server/demo", Test: "TestBeta" },
		];
		const progress = [];
		const passed = await runGoTests({
			root,
			reportProgress: (text) => progress.push(text),
			runCommand: async (_cmd, _args, options) => {
				const output = `${passLines.map((line) => JSON.stringify(line)).join("\n")}\nwarning: artificial line\n`;
				options?.onStdout?.(output);
				return { exitCode: 0, stdout: output, stderr: "" };
			},
		});
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.testsTotal, 2);
		assert.equal(passed.metrics.testsPassed, 1);
		assert.equal(passed.metrics.testsUnverified, 1);
		const alpha = passed.tests.find((item) => item.id === "go:example.com/demo/server/demo:TestAlpha");
		const beta = passed.tests.find((item) => item.id === "go:example.com/demo/server/demo:TestBeta");
		assert.equal(alpha?.status, "passed");
		assert.equal(beta?.status, "unverified");
		assert.ok(progress.some((text) => text.includes("Go 测试准备执行 2 个")));
		assert.ok(progress.some((text) => text.includes("Go 测试已执行")));
		assert.match(passed.evidence, /其他输出:/);

		const failLines = [
			{ Action: "pass", Package: "example.com/demo/server/demo", Test: "TestAlpha" },
			{ Action: "fail", Package: "example.com/demo/server/demo", Test: "TestBeta" },
		];
		const failed = await runGoTests({
			root,
			runCommand: async () => ({
				exitCode: 1,
				stdout: `${failLines.map((line) => JSON.stringify(line)).join("\n")}\n`,
				stderr: "exit status 1",
			}),
		});
		assert.equal(failed.status, "failed");
		assert.equal(failed.metrics.testsFailed, 1);
		assert.match(failed.evidence, /失败测试:/);
		assert.match(failed.evidence, /go:example\.com\/demo\/server\/demo:TestBeta/);

		const missing = await runGoTests({
			root,
			runCommand: async () => ({
				exitCode: null,
				stdout: "",
				stderr: "",
				spawnError: { code: "ENOENT", message: "缺 go" },
			}),
		});
		assert.equal(missing.status, "unverified");
		const timedOut = await runGoTests({
			root,
			runCommand: async () => ({ exitCode: null, stdout: "", stderr: "", timedOut: true }),
		});
		assert.equal(timedOut.status, "failed");
	});
});

test("web-tests 检查逐文件运行前端单测并解析 TAP 结果", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(
			root,
			"web/src/lib/demo.test.ts",
			'test("通过用例", () => {});\ntest("失败用例", () => {});\ntest("跳过用例", () => {});\n',
		);
		const calls = [];
		const failed = await runWebTests({
			root,
			reportProgress: () => {},
			runCommand: async (cmd, args, options) => {
				calls.push({ cmd, args, cwd: options.cwd });
				return {
					exitCode: 1,
					stdout: "TAP version 13\nok 1 - 通过用例\nnot ok 2 - 失败用例\nok 3 - 跳过用例 # SKIP 缺少环境\n",
					stderr: "",
				};
			},
		});
		assert.equal(failed.status, "failed");
		assert.equal(calls.length, 1);
		assert.equal(calls[0].cmd, "node");
		assert.deepEqual(calls[0].args, [
			"--experimental-strip-types",
			"--test",
			"--test-reporter=tap",
			"web/src/lib/demo.test.ts",
		]);
		assert.equal(calls[0].cwd, root);
		assert.equal(failed.metrics.testsTotal, 3);
		const statuses = Object.fromEntries(failed.tests.map((item) => [item.id, item.status]));
		assert.equal(statuses["web:web/src/lib/demo.test.ts:通过用例"], "passed");
		assert.equal(statuses["web:web/src/lib/demo.test.ts:失败用例"], "failed");
		assert.equal(statuses["web:web/src/lib/demo.test.ts:跳过用例"], "unverified");
		assert.match(failed.evidence, /web\/src\/lib\/demo\.test\.ts › 失败用例/);

		const passed = await runWebTests({
			root,
			runCommand: async () => ({ exitCode: 0, stdout: "TAP version 13\nok 1 - 通过用例\n", stderr: "" }),
		});
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.testsPassed, 1);
		assert.equal(passed.metrics.testsUnverified, 2);

		const missing = await runWebTests({
			root,
			runCommand: async () => ({
				exitCode: null,
				stdout: "",
				stderr: "",
				spawnError: { code: "ENOENT", message: "缺 node" },
			}),
		});
		assert.equal(missing.status, "unverified");
		const timedOut = await runWebTests({
			root,
			runCommand: async () => ({ exitCode: null, stdout: "", stderr: "", timedOut: true }),
		});
		assert.equal(timedOut.status, "failed");
	});
});
