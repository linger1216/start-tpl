// TypeScript 严格模式：检查 tsconfig.json 关键严格选项开启。

import { readFile } from "node:fs/promises";
import path from "node:path";

const REQUIRED_OPTIONS = ["strict", "noUnusedLocals", "noUnusedParameters", "noFallthroughCasesInSwitch"];

function stripJsonComments(text) {
	let output = "";
	let inString = false;
	let escaped = false;
	for (let index = 0; index < text.length; index += 1) {
		const char = text[index];
		const next = text[index + 1];
		if (inString) {
			output += char;
			if (escaped) {
				escaped = false;
			} else if (char === "\\") {
				escaped = true;
			} else if (char === '"') {
				inString = false;
			}
			continue;
		}
		if (char === '"') {
			inString = true;
			output += char;
			continue;
		}
		if (char === "/" && next === "/") {
			while (index < text.length && text[index] !== "\n") {
				index += 1;
			}
			output += "\n";
			continue;
		}
		if (char === "/" && next === "*") {
			index += 2;
			while (index < text.length && !(text[index] === "*" && text[index + 1] === "/")) {
				index += 1;
			}
			index += 1;
			continue;
		}
		output += char;
	}
	return output;
}

function parseJsonWithComments(text) {
	return JSON.parse(stripJsonComments(text));
}

export async function run({ root }) {
	let config;
	try {
		const content = await readFile(path.join(root, "tsconfig.json"), "utf8");
		config = parseJsonWithComments(content);
	} catch (error) {
		return { status: "failed", reason: `解析 tsconfig.json 失败: ${error.message}`, evidence: "", metrics: null };
	}
	const options = config.compilerOptions ?? {};
	const missing = REQUIRED_OPTIONS.filter((key) => options[key] !== true);
	const metrics = { required: REQUIRED_OPTIONS.length, missing: missing.length };
	if (missing.length === 0) {
		return {
			status: "passed",
			reason: `TypeScript 严格选项齐全（${REQUIRED_OPTIONS.join(" / ")}）`,
			evidence: REQUIRED_OPTIONS.map((key) => `compilerOptions.${key} = ${options[key]}`).join("\n"),
			metrics,
		};
	}
	return {
		status: "failed",
		reason: `tsconfig.json 缺少严格选项: ${missing.join(", ")}`,
		evidence: REQUIRED_OPTIONS.map((key) => `compilerOptions.${key} = ${String(options[key])}`).join("\n"),
		metrics,
	};
}
