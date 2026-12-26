// 进程执行封装：捕获输出尾部、处理超时与启动失败。

import { spawn } from "node:child_process";

const DEFAULT_MAX_OUTPUT = 12_000;

const ESCAPE_CHAR = String.fromCharCode(27);
const ANSI_PATTERN = new RegExp(`${ESCAPE_CHAR}\\[[0-?]*[ -/]*[@-~]`, "g");

export function stripAnsi(text) {
	return String(text ?? "").replace(ANSI_PATTERN, "");
}

function keepTail(current, chunk, maxOutput) {
	const next = current + chunk.toString();
	if (next.length <= maxOutput) {
		return next;
	}
	return next.slice(next.length - maxOutput);
}

export function runCommand(
	cmd,
	args = [],
	{ cwd, timeoutMs = 300_000, env, maxOutput = DEFAULT_MAX_OUTPUT, onStdout } = {},
) {
	return new Promise((resolve) => {
		let stdout = "";
		let stderr = "";
		let timedOut = false;
		let settled = false;

		const child = spawn(cmd, args, {
			cwd,
			env: { ...process.env, ...env },
			stdio: ["ignore", "pipe", "pipe"],
		});

		const finish = (payload) => {
			if (settled) {
				return;
			}
			settled = true;
			clearTimeout(timer);
			resolve({ stdout, stderr, ...payload });
		};

		const timer = setTimeout(() => {
			timedOut = true;
			child.kill("SIGTERM");
			setTimeout(() => child.kill("SIGKILL"), 2000).unref();
		}, timeoutMs);

		child.stdout.on("data", (chunk) => {
			stdout = keepTail(stdout, chunk, maxOutput);
			if (onStdout) {
				try {
					onStdout(chunk.toString());
				} catch {
					// 进度回调异常不影响命令执行与结果捕获
				}
			}
		});
		child.stderr.on("data", (chunk) => {
			stderr = keepTail(stderr, chunk, maxOutput);
		});
		child.on("error", (error) => {
			finish({ exitCode: null, timedOut, spawnError: { code: error.code, message: error.message } });
		});
		child.on("close", (code) => {
			finish({ exitCode: code, timedOut });
		});
	});
}
