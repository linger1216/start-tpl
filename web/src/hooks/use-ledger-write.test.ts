import assert from "node:assert/strict";
import test from "node:test";
import { toast } from "sonner";
import { writeSuccess } from "./use-ledger-write.ts";

const mutableToast = toast as unknown as { success: (...args: unknown[]) => unknown };

test("writeSuccess 先等待失效查询，再关弹窗并吐司", async () => {
	const events: string[] = [];
	const calls: unknown[][] = [];
	const original = mutableToast.success;
	mutableToast.success = (...args: unknown[]) => {
		calls.push(args);
	};
	try {
		const run = writeSuccess<string>(
			async () => {
				events.push("invalidate-start");
				await new Promise((resolve) => setTimeout(resolve, 1));
				events.push("invalidate-end");
			},
			{
				close: (data) => events.push(`close:${data}`),
				message: (data) => {
					events.push(`message:${data}`);
					return `已保存 ${data}`;
				},
				description: (data) => {
					events.push(`description:${data}`);
					return `编号 ${data}`;
				},
			},
		);
		await run("A1");
	} finally {
		mutableToast.success = original;
	}
	assert.deepEqual(events, ["invalidate-start", "invalidate-end", "close:A1", "message:A1", "description:A1"]);
	assert.deepEqual(calls, [["已保存 A1", { description: "编号 A1" }]]);
});

test("没有 message 时不吐司，仅执行关弹窗", async () => {
	const calls: unknown[][] = [];
	const original = mutableToast.success;
	mutableToast.success = (...args: unknown[]) => {
		calls.push(args);
	};
	try {
		let invalidated = false;
		let closed = "";
		await writeSuccess<string>(
			async () => {
				invalidated = true;
			},
			{
				close: (data) => {
					closed = data;
				},
			},
		)("B2");
		assert.equal(invalidated, true);
		assert.equal(closed, "B2");
		assert.equal(calls.length, 0);
	} finally {
		mutableToast.success = original;
	}
});

test("失效查询失败时向上抛错且不执行后续收尾", async () => {
	let closed = false;
	let toasted = false;
	const original = mutableToast.success;
	mutableToast.success = () => {
		toasted = true;
	};
	try {
		await assert.rejects(
			writeSuccess<string>(
				async () => {
					throw new Error("刷新失败");
				},
				{
					close: () => {
						closed = true;
					},
					message: () => "已保存",
				},
			)("C3"),
			/刷新失败/,
		);
		assert.equal(closed, false);
		assert.equal(toasted, false);
	} finally {
		mutableToast.success = original;
	}
});
