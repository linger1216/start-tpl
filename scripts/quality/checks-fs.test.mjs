import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { run as runAudit } from "./checks/audit.mjs";
import { run as runBiome } from "./checks/biome.mjs";
import { run as runBundleSize } from "./checks/bundle-size.mjs";
import { run as runCssSize } from "./checks/css-size.mjs";
import { run as runEnvFiles } from "./checks/env-files.mjs";
import { run as runGofmt } from "./checks/gofmt.mjs";
import { run as runHtmlMeta } from "./checks/html-meta.mjs";
import { run as runHygiene } from "./checks/hygiene.mjs";
import { run as runPermCodes } from "./checks/perm-codes.mjs";
import { run as runRoutesSync } from "./checks/routes-sync.mjs";
import { run as runSecretScan } from "./checks/secret-scan.mjs";
import { run as runTsSuppress } from "./checks/ts-suppress.mjs";
import { run as runTsconfigStrict } from "./checks/tsconfig-strict.mjs";

async function withTempRoot(callback) {
	const root = await mkdtemp(path.join(os.tmpdir(), "quality-check-"));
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

test("audit 检查按基线放行存量并拦截新增高危漏洞", async () => {
	await withTempRoot(async (root) => {
		const output = JSON.stringify({
			advisories: {
				111: { severity: "high", module_name: "old-pkg", title: "存量漏洞", findings: [{ version: "1.0.0" }] },
				222: {
					severity: "critical",
					module_name: "new-pkg",
					title: "新增漏洞",
					findings: [{ version: "2.0.0" }],
				},
				333: { severity: "moderate", module_name: "low-pkg", title: "中危漏洞" },
			},
			metadata: { vulnerabilities: { critical: 1, high: 1, moderate: 1, low: 0, info: 0 } },
		});
		await writeFixture(root, "quality/baseline/audit.json", JSON.stringify({ accepted: [{ id: "111" }, "999"] }));
		const failed = await runAudit({
			root,
			runCommand: async () => ({ exitCode: 1, stdout: output, stderr: "" }),
		});
		assert.equal(failed.status, "failed");
		assert.match(failed.reason, /新增高危\+严重漏洞 = 1/);
		assert.equal(failed.metrics.accepted, 1);
		assert.equal(failed.metrics.freshBlocking, 1);
		assert.equal(failed.metrics.staleBaselineIds, 1);
		assert.match(failed.evidence, /新增漏洞/);
		assert.match(failed.evidence, /可清理/);

		await writeFixture(
			root,
			"quality/baseline/audit.json",
			JSON.stringify({ accepted: [{ id: "111" }, { id: "222" }] }),
		);
		const passed = await runAudit({
			root,
			runCommand: async () => ({ exitCode: 1, stdout: output, stderr: "" }),
		});
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.freshBlocking, 0);
		assert.equal(passed.metrics.accepted, 2);
		assert.match(passed.reason, /新增高危\+严重 = 0/);
	});
});

test("audit 检查对非零退出码且无漏洞条目判失败", async () => {
	await withTempRoot(async (root) => {
		const output = JSON.stringify({
			advisories: {},
			metadata: { vulnerabilities: { critical: 0, high: 0, moderate: 0, low: 0, info: 0 } },
		});
		const result = await runAudit({
			root,
			runCommand: async () => ({ exitCode: 2, stdout: output, stderr: "network error" }),
		});
		assert.equal(result.status, "failed");
		assert.match(result.reason, /退出码/);
	});
});

test("audit 检查对缺失命令、超时与不可解析输出给出对应状态", async () => {
	const missing = await runAudit({
		root: ".",
		runCommand: async () => ({
			exitCode: null,
			stdout: "",
			stderr: "",
			spawnError: { code: "ENOENT", message: "缺 pnpm" },
		}),
	});
	assert.equal(missing.status, "unverified");
	const timedOut = await runAudit({
		root: ".",
		runCommand: async () => ({ exitCode: null, stdout: "", stderr: "", timedOut: true }),
	});
	assert.equal(timedOut.status, "failed");
	const garbled = await runAudit({
		root: ".",
		runCommand: async () => ({ exitCode: 1, stdout: "network error", stderr: "" }),
	});
	assert.equal(garbled.status, "unverified");
	const invalidJson = await runAudit({
		root: ".",
		runCommand: async () => ({ exitCode: 1, stdout: "{not-json", stderr: "" }),
	});
	assert.equal(invalidJson.status, "unverified");
});

test("biome 检查按错误与警告阈值判定", async () => {
	const passed = await runBiome({
		root: ".",
		runCommand: async () => ({ exitCode: 0, stdout: "Checked 12 files in 8ms\nFound 1 warning", stderr: "" }),
	});
	assert.equal(passed.status, "passed");
	assert.deepEqual(passed.metrics, { errors: 0, warnings: 1, exitCode: 0 });

	const failed = await runBiome({
		root: ".",
		runCommand: async () => ({ exitCode: 1, stdout: "Checked 12 files\nFound 2 errors\nFound 3 warnings", stderr: "" }),
	});
	assert.equal(failed.status, "failed");
	assert.equal(failed.metrics.errors, 2);
	assert.equal(failed.metrics.warnings, 3);

	const exitOnly = await runBiome({
		root: ".",
		runCommand: async () => ({ exitCode: 2, stdout: "Checked 12 files", stderr: "boom" }),
	});
	assert.equal(exitOnly.status, "failed");
	assert.match(exitOnly.reason, /退出码 2/);

	const missing = await runBiome({
		root: ".",
		runCommand: async () => ({
			exitCode: null,
			stdout: "",
			stderr: "",
			spawnError: { code: "ENOENT", message: "缺 pnpm" },
		}),
	});
	assert.equal(missing.status, "unverified");
	const timedOut = await runBiome({
		root: ".",
		runCommand: async () => ({ exitCode: null, stdout: "", stderr: "", timedOut: true }),
	});
	assert.equal(timedOut.status, "failed");
});

test("bundle-size 检查统计首屏 JS 并拦截缺失与超标产物", async () => {
	await withTempRoot(async (root) => {
		assert.equal((await runBundleSize({ root })).status, "unverified");
		await writeFixture(root, "web/dist/index.html", '<script type="module" src="/assets/index-a.js"></script>');
		await writeFixture(root, "web/dist/assets/index-a.js", "console.log('入口');");
		const passed = await runBundleSize({ root });
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.initialFiles, 1);
		assert.equal(passed.metrics.totalRawBytes, Buffer.byteLength("console.log('入口');"));
		assert.ok(passed.metrics.allJsTotalBytes >= passed.metrics.totalRawBytes);

		await writeFixture(
			root,
			"web/dist/index.html",
			'<link rel="modulepreload" href="/assets/vendor.js"><script type="module" src="/assets/missing.js"></script>',
		);
		await writeFixture(root, "web/dist/assets/vendor.js", "export const a = 1;");
		const broken = await runBundleSize({ root });
		assert.equal(broken.status, "failed");
		assert.match(broken.reason, /不存在的 JS/);

		await writeFixture(root, "web/dist/index.html", '<script type="module" src="/assets/huge.js"></script>');
		await writeFixture(root, "web/dist/assets/huge.js", Buffer.alloc(1024 * 1024 + 1));
		const huge = await runBundleSize({ root });
		assert.equal(huge.status, "failed");
		assert.match(huge.reason, /首屏 JS 体积超标/);

		await writeFixture(root, "web/dist/index.html", '<div id="root"></div>');
		assert.equal((await runBundleSize({ root })).status, "unverified");
	});
});

test("css-size 检查统计首屏 CSS 并拦截缺失与超标样式", async () => {
	await withTempRoot(async (root) => {
		assert.equal((await runCssSize({ root })).status, "unverified");
		await writeFixture(root, "web/dist/index.html", '<link rel="stylesheet" href="/assets/app.css">');
		await writeFixture(root, "web/dist/assets/app.css", "body{color:red}");
		const passed = await runCssSize({ root });
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.files, 1);
		assert.equal(passed.metrics.totalRawBytes, Buffer.byteLength("body{color:red}"));

		await writeFixture(root, "web/dist/index.html", '<link rel="stylesheet" href="/assets/missing.css">');
		const broken = await runCssSize({ root });
		assert.equal(broken.status, "failed");
		assert.match(broken.reason, /不存在的 CSS/);

		await writeFixture(root, "web/dist/index.html", '<link rel="stylesheet" href="/assets/huge.css">');
		await writeFixture(root, "web/dist/assets/huge.css", Buffer.alloc(250 * 1024 + 1));
		const huge = await runCssSize({ root });
		assert.equal(huge.status, "failed");
		assert.match(huge.reason, /首屏 CSS 体积超标/);

		await writeFixture(root, "web/dist/index.html", "<div></div>");
		assert.equal((await runCssSize({ root })).status, "unverified");
	});
});

test("env-files 检查拒绝入库的 .env 与私钥证书文件", async () => {
	const failed = await runEnvFiles({
		root: ".",
		runCommand: async () => ({
			exitCode: 0,
			stdout: ".env.example\0.env\0web/.env.local\0certs/server.pem\0keys/client.pfx\0src/app.ts\0",
			stderr: "",
		}),
	});
	assert.equal(failed.status, "failed");
	assert.equal(failed.metrics.forbidden, 4);
	assert.match(failed.evidence, /web\/\.env\.local/);
	const passed = await runEnvFiles({
		root: ".",
		runCommand: async () => ({ exitCode: 0, stdout: ".env.example\0src/app.ts\0", stderr: "" }),
	});
	assert.equal(passed.status, "passed");
	assert.equal(passed.metrics.forbidden, 0);
	const noGit = await runEnvFiles({
		root: ".",
		runCommand: async () => ({
			exitCode: null,
			stdout: "",
			stderr: "",
			spawnError: { code: "ENOENT", message: "缺 git" },
		}),
	});
	assert.equal(noGit.status, "unverified");
	const notRepo = await runEnvFiles({
		root: ".",
		runCommand: async () => ({ exitCode: 128, stdout: "", stderr: "not a git repository" }),
	});
	assert.equal(notRepo.status, "unverified");
});

test("gofmt 检查按未格式化文件列表判定", async () => {
	const passed = await runGofmt({ root: ".", runCommand: async () => ({ exitCode: 0, stdout: "", stderr: "" }) });
	assert.equal(passed.status, "passed");
	const failed = await runGofmt({
		root: ".",
		runCommand: async () => ({ exitCode: 0, stdout: "server/a.go\nserver/b.go\n", stderr: "" }),
	});
	assert.equal(failed.status, "failed");
	assert.equal(failed.metrics.unformatted, 2);
	assert.match(failed.evidence, /gofmt -w/);
	const exitFailed = await runGofmt({
		root: ".",
		runCommand: async () => ({ exitCode: 2, stdout: "", stderr: "syntax error" }),
	});
	assert.equal(exitFailed.status, "failed");
	assert.equal(
		(
			await runGofmt({
				root: ".",
				runCommand: async () => ({
					exitCode: null,
					stdout: "",
					stderr: "",
					spawnError: { code: "ENOENT", message: "缺 gofmt" },
				}),
			})
		).status,
		"unverified",
	);
	assert.equal(
		(
			await runGofmt({
				root: ".",
				runCommand: async () => ({ exitCode: null, stdout: "", stderr: "", timedOut: true }),
			})
		).status,
		"failed",
	);
});

test("html-meta 检查核对页面基础元信息齐全性", async () => {
	await withTempRoot(async (root) => {
		assert.equal((await runHtmlMeta({ root })).status, "failed");
		await writeFixture(
			root,
			"web/index.html",
			'<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>质量管理</title></head><body></body></html>',
		);
		const passed = await runHtmlMeta({ root });
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.missing, 0);
		await writeFixture(root, "web/index.html", "<html><head><title> </title></head></html>");
		const failed = await runHtmlMeta({ root });
		assert.equal(failed.status, "failed");
		assert.match(failed.reason, /lang, charset, viewport, title/);
	});
});

test("hygiene 检查扫描前端生产代码中的 console.log 与 debugger", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(root, "web/src/clean.ts", "export const value = 1;");
		await writeFixture(root, "web/src/clean.test.ts", 'console.log("测试允许");');
		await writeFixture(root, "web/src/routeTree.gen.ts", "console.log('生成文件');");
		const passed = await runHygiene({ root });
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.filesScanned, 1);

		await writeFixture(root, "web/src/dirty.ts", 'console.log("调试");\ndebugger;\n');
		const failed = await runHygiene({ root });
		assert.equal(failed.status, "failed");
		assert.equal(failed.metrics.hits, 2);
		assert.match(failed.evidence, /web\/src\/dirty\.ts:1 console\.log/);
		assert.match(failed.evidence, /web\/src\/dirty\.ts:2 debugger/);
	});
});

test("perm-codes 检查按菜单种子与基线校验权限码声明", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(
			root,
			"server/migrations/mysql/0001_menu.sql",
			"INSERT IGNORE INTO `sys_menu` (`id`,`name`,`path`,`perm`) VALUES ('m1','质量管理','/quality',''),('m2','运行测试','#perm/sys:quality:run','sys:quality:run');",
		);
		await writeFixture(
			root,
			"server/internal/controller/quality/quality.go",
			'package quality\nfunc (c *Controller) A() { guard.Require(ctx, "page:quality:view") }\nfunc (c *Controller) B() { guard.Require(ctx, "sys:quality:run") }\n',
		);
		await writeFixture(
			root,
			"server/internal/controller/quality/quality_test.go",
			'package quality\nconst x = "sys:ignored:in_test"\n',
		);
		await writeFixture(root, "web/src/components/page.tsx", 'const canRun = useHasPerm("sys:quality:run");');
		const passed = await runPermCodes({ root });
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.missing, 0);
		assert.equal(passed.metrics.used, 2);

		await writeFixture(root, "web/src/components/page.tsx", 'const extra = useHasPerm("page:unknown_page:view");');
		const failed = await runPermCodes({ root });
		assert.equal(failed.status, "failed");
		assert.equal(failed.metrics.freshMissing, 1);
		assert.match(failed.evidence, /page:unknown_page:view/);

		await writeFixture(
			root,
			"quality/baseline/perm-codes.json",
			JSON.stringify({ accepted: [{ code: "page:unknown_page:view" }, { code: "sys:stale:perm" }] }),
		);
		const accepted = await runPermCodes({ root });
		assert.equal(accepted.status, "passed");
		assert.equal(accepted.metrics.baselineAccepted, 1);
		assert.equal(accepted.metrics.staleBaseline, 1);
		assert.match(accepted.evidence, /可清理/);
	});
});

test("routes-sync 检查校对路由文件与 routeTree 生成物同步", async () => {
	await withTempRoot(async (root) => {
		assert.equal((await runRoutesSync({ root })).status, "failed");
		await writeFixture(root, "web/src/routes/__root.tsx", "export const x = 1;");
		await writeFixture(root, "web/src/routes/route.tsx", "export const y = 1;");
		await writeFixture(root, "web/src/routes/(main)/quality.tsx", "export const a = 1;");
		await writeFixture(root, "web/src/routes/(main)/users.$id.tsx", "export const b = 1;");
		await writeFixture(root, "web/src/routes/(main)/index.tsx", "export const c = 1;");
		await writeFixture(root, "web/src/routeTree.gen.ts", "path: '/', '/quality', '/users/$id'");
		const passed = await runRoutesSync({ root });
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.routes, 3);
		await writeFixture(root, "web/src/routeTree.gen.ts", "path: '/', '/quality'");
		const failed = await runRoutesSync({ root });
		assert.equal(failed.status, "failed");
		assert.match(failed.evidence, /users\.\$id\.tsx → \/users\/\$id/);
	});
});

test("secret-scan 检查识别疑似密钥且跳过二进制与锁文件", async () => {
	await withTempRoot(async (root) => {
		const awsKey = ["AKIA", "0123456789ABCDEF"].join("");
		const privateKey = ["-----BEGIN", "RSA", "PRIVATE KEY-----"].join(" ");
		const githubToken = ["ghp", "0123456789abcdefghij0123456789abcdef"].join("_");
		const openaiKey = ["sk", "abcdefghijklmnopqrstuvwx"].join("-");
		const slackToken = ["xoxb", "1234567890abcdef"].join("-");
		const googleKey = ["AIza", "0123456789abcdefghij0123456789abcde"].join("");
		await writeFixture(
			root,
			"leak.txt",
			[awsKey, privateKey, githubToken, openaiKey, slackToken, googleKey].join("\n"),
		);
		await writeFixture(root, "clean.txt", "const ok = 1;");
		await writeFixture(root, "assets/logo.png", "binary");
		await writeFixture(root, "pnpm-lock.yaml", awsKey);
		await writeFixture(root, "binary.dat", "a\0b");
		const runCommand = async () => ({
			exitCode: 0,
			stdout: "leak.txt\0clean.txt\0assets/logo.png\0pnpm-lock.yaml\0binary.dat\0",
			stderr: "",
		});
		const failed = await runSecretScan({ root, runCommand });
		assert.equal(failed.status, "failed");
		assert.equal(failed.metrics.matches, 6);
		assert.equal(failed.metrics.filesScanned, 2);
		assert.equal(failed.metrics.filesSkipped, 3);
		assert.equal(failed.evidence.includes(awsKey), false);
		assert.match(failed.evidence, /leak\.txt:1 \(aws-access-key\)/);
		assert.match(failed.evidence, /leak\.txt:2 \(private-key\)/);
		assert.match(failed.evidence, /leak\.txt:3 \(github-token\)/);
		assert.match(failed.evidence, /leak\.txt:4 \(openai-key\)/);
		assert.match(failed.evidence, /leak\.txt:5 \(slack-token\)/);
		assert.match(failed.evidence, /leak\.txt:6 \(google-api-key\)/);

		const passed = await runSecretScan({
			root,
			runCommand: async () => ({ exitCode: 0, stdout: "clean.txt\0assets/logo.png\0", stderr: "" }),
		});
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.matches, 0);
		assert.equal(
			(
				await runSecretScan({
					root,
					runCommand: async () => ({
						exitCode: null,
						stdout: "",
						stderr: "",
						spawnError: { code: "ENOENT", message: "缺 git" },
					}),
				})
			).status,
			"unverified",
		);
		assert.equal(
			(
				await runSecretScan({
					root,
					runCommand: async () => ({ exitCode: 128, stdout: "", stderr: "not a git repository" }),
				})
			).status,
			"unverified",
		);
	});
});

test("ts-suppress 检查拦截类型抑制注释并跳过生成文件", async () => {
	await withTempRoot(async (root) => {
		await writeFixture(root, "web/src/ok.ts", "export const a: number = 1;");
		await writeFixture(root, "web/src/routeTree.gen.ts", "// @ts-nocheck\nexport const tree = 1;");
		const passed = await runTsSuppress({ root });
		assert.equal(passed.status, "passed");
		assert.equal(passed.metrics.filesScanned, 1);
		await writeFixture(
			root,
			"web/src/bad.ts",
			"// @ts-ignore\nexport const b = 1;\n// @ts-nocheck\nexport const c = 2;\n",
		);
		const failed = await runTsSuppress({ root });
		assert.equal(failed.status, "failed");
		assert.equal(failed.metrics.hits, 2);
		assert.match(failed.evidence, /web\/src\/bad\.ts:1 @ts-ignore/);
		assert.match(failed.evidence, /web\/src\/bad\.ts:3 @ts-nocheck/);
	});
});

test("tsconfig-strict 检查解析带注释的 tsconfig 并校验严格选项", async () => {
	await withTempRoot(async (root) => {
		assert.equal((await runTsconfigStrict({ root })).status, "failed");
		await writeFixture(
			root,
			"tsconfig.json",
			'{\n // 行注释\n "compilerOptions": {\n  /* 块注释 */\n  "strict": true,\n  "noUnusedLocals": true,\n  "noUnusedParameters": true,\n  "noFallthroughCasesInSwitch": true\n }\n}',
		);
		const passed = await runTsconfigStrict({ root });
		assert.equal(passed.status, "passed");
		await writeFixture(root, "tsconfig.json", '{"compilerOptions":{"strict":true,"noUnusedLocals":false}}');
		const failed = await runTsconfigStrict({ root });
		assert.equal(failed.status, "failed");
		assert.match(failed.reason, /noUnusedLocals, noUnusedParameters, noFallthroughCasesInSwitch/);
		await writeFixture(root, "tsconfig.json", "{invalid");
		const invalid = await runTsconfigStrict({ root });
		assert.equal(invalid.status, "failed");
		assert.match(invalid.reason, /解析 tsconfig\.json 失败/);
	});
});
