import assert from "node:assert/strict";
import test from "node:test";
import { runCommand, stripAnsi } from "./command.mjs";

test("stripAnsi 去除 ANSI 颜色控制序列", () => {
	assert.equal(stripAnsi("\u001b[31m错误\u001b[0m 普通"), "错误 普通");
	assert.equal(stripAnsi(""), "");
});

test("runCommand 捕获标准输出、错误输出与退出码", async () => {
	const result = await runCommand(process.execPath, [
		"-e",
		"process.stdout.write('out'); process.stderr.write('err'); process.exit(3)",
	]);
	assert.equal(result.exitCode, 3);
	assert.equal(result.stdout, "out");
	assert.equal(result.stderr, "err");
	assert.equal(result.timedOut, false);
});

test("runCommand 截断输出尾部并转发 stdout 回调", async () => {
	const chunks = [];
	const result = await runCommand(process.execPath, ["-e", "process.stdout.write('abcdefghij')"], {
		maxOutput: 4,
		onStdout: (text) => chunks.push(text),
	});
	assert.equal(result.exitCode, 0);
	assert.equal(result.stdout, "ghij");
	assert.equal(chunks.join(""), "abcdefghij");
	const callbackError = await runCommand(process.execPath, ["-e", "process.stdout.write('ok')"], {
		onStdout: () => {
			throw new Error("boom");
		},
	});
	assert.equal(callbackError.exitCode, 0);
	assert.equal(callbackError.stdout, "ok");
});

test("runCommand 处理缺失命令与超时", async () => {
	const missing = await runCommand("quality-command-not-exists", []);
	assert.equal(missing.exitCode, null);
	assert.equal(missing.spawnError?.code, "ENOENT");
	const timedOut = await runCommand(process.execPath, ["-e", "setTimeout(() => {}, 5000)"], { timeoutMs: 120 });
	assert.equal(timedOut.timedOut, true);
	assert.equal(timedOut.exitCode, null);
});
