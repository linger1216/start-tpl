import assert from "node:assert/strict";
import test from "node:test";
import { cn } from "./utils.ts";

test("类名合并处理条件值与 Tailwind 冲突", () => {
	assert.equal(cn("px-2 py-1", "px-4"), "py-1 px-4");
	assert.equal(
		cn("text-muted-foreground", false, ["font-medium"], { hidden: false, block: true }),
		"text-muted-foreground font-medium block",
	);
	assert.equal(cn(), "");
});
