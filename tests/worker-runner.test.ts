import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { test } from "node:test";

async function runWithIpc(script: string, args: string[], env: NodeJS.ProcessEnv = {}): Promise<number | null> {
	const child = spawn(process.execPath, ["--import", "tsx", script, ...args], {
		env: { ...process.env, ...env },
		stdio: ["ignore", "ignore", "ignore", "ipc"],
	});
	const timer = setTimeout(() => child.kill("SIGKILL"), 10_000);
	try {
		return await new Promise((resolve, reject) => {
			child.once("error", reject);
			child.once("exit", resolve);
		});
	} finally {
		clearTimeout(timer);
	}
}

test("调度子进程报错后关闭 IPC 并退出", async () => {
	assert.equal(await runWithIpc("scripts/job-runner.ts", ["__test__unknown_handler"]), 1);
});

test("通知投递子进程报错后关闭 IPC 并退出", async () => {
	assert.equal(
		await runWithIpc("scripts/delivery-runner.ts", [], {
			SMS_PROVIDER: "",
			SMS_PROVIDER_MODULE: "",
			EMAIL_PROVIDER_MODULE: "/__test__missing_provider.mjs",
		}),
		1,
	);
});
