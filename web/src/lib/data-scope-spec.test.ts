import assert from "node:assert/strict";
import test from "node:test";
import {
	checkRuleItems,
	ctxDeptIds,
	ctxRoleIds,
	ctxUserId,
	formatSubject,
	isIdent,
	PLUGIN_ITEM_KEY_MAX,
	PLUGIN_ITEM_VALUE_MAX,
	PLUGIN_ITEMS_MAX,
	POLICY_STATUS,
	parseItems,
	parseSubject,
	policyStatusMeta,
	validatePolicyCombo,
} from "./data-scope-spec.ts";

test("策略状态元信息覆盖三态并对脏值兜底", () => {
	assert.equal(policyStatusMeta(POLICY_STATUS.disabled).label, "停用");
	assert.equal(policyStatusMeta(POLICY_STATUS.live).label, "上线");
	assert.equal(policyStatusMeta(POLICY_STATUS.enabled).label, "启用");
	assert.deepEqual(policyStatusMeta(9), { label: "未知(9)", tone: "", hint: "" });
});

test("主体解析与格式化只接受合法形状", () => {
	assert.deepEqual(parseSubject("*"), { kind: "all" });
	assert.deepEqual(parseSubject("user:u1"), { kind: "user", id: "u1" });
	assert.deepEqual(parseSubject("role:r:extra"), { kind: "role", id: "r:extra" });
	assert.equal(formatSubject("dept", "d1"), "dept:d1");
	for (const bad of ["", "user", "user:", ":u", "team:1"]) {
		assert.equal(parseSubject(bad), null, bad);
	}
});

test("标识符校验限制 SQL 标识形状", () => {
	assert.equal(isIdent("a"), true);
	assert.equal(isIdent("_a1"), true);
	assert.equal(isIdent("a".repeat(64)), true);
	for (const bad of ["", "1a", "a-b", "a.b", "a".repeat(65)]) {
		assert.equal(isIdent(bad), false, bad);
	}
});

test("上下文取用户、角色与所属部门", () => {
	const ctx = {
		user: { id: "u1", name: "张三" },
		roles: [
			{ id: "r1", name: "管理员" },
			{ id: "r2", name: "审核员" },
		],
		depts: [
			{ id: "d1", name: "七宝镇", parentId: null, mine: true },
			{ id: "d2", name: "区", parentId: null, mine: false },
		],
		descendants: ["d1", "d3"],
	};
	assert.equal(ctxUserId(ctx), "u1");
	assert.deepEqual(ctxRoleIds(ctx), ["r1", "r2"]);
	assert.deepEqual(ctxDeptIds(ctx), ["d1"]);
	assert.equal(ctxUserId({ ...ctx, user: null }), null);
});

test("规则组合必须插件与列同时填或同时留空", () => {
	assert.equal(validatePolicyCombo({ column: null, pluginKey: null }), null);
	assert.equal(validatePolicyCombo({ column: "town_id", pluginKey: "mine" }), null);
	assert.equal(validatePolicyCombo({ column: "town_id", pluginKey: null }), "没选插件就不该填列;整类可见 = 什么也不填");
	assert.equal(
		validatePolicyCombo({ column: null, pluginKey: "mine" }),
		"配了插件就必须选一个列来配(`<资源表>.<列> in 插件(我)`)",
	);
});

test("输出值清单解析兼容 JSON 文本与旧字符串数组", () => {
	const raw = [{ key: " k ", value: " val " }, { value: "v2" }, " old ", { value: "" }, 1, null];
	const expected = [
		{ key: "k", value: "val" },
		{ key: "value", value: "v2" },
		{ key: "value", value: "old" },
	];
	assert.deepEqual(parseItems(raw), expected);
	assert.deepEqual(parseItems(JSON.stringify(raw)), expected);
	assert.deepEqual(parseItems('[" a ", "", "b"]'), [
		{ key: "value", value: "a" },
		{ key: "value", value: "b" },
	]);
	assert.deepEqual(parseItems("bad"), []);
	assert.deepEqual(parseItems({}), []);
	assert.deepEqual(parseItems(null), []);
	const long = parseItems([{ key: "k".repeat(PLUGIN_ITEM_KEY_MAX + 5), value: "v".repeat(PLUGIN_ITEM_VALUE_MAX + 5) }]);
	assert.equal(long[0].key.length, PLUGIN_ITEM_KEY_MAX);
	assert.equal(long[0].value.length, PLUGIN_ITEM_VALUE_MAX);
	const many = Array.from({ length: PLUGIN_ITEMS_MAX + 3 }, (_, index) => ({ key: `k${index}`, value: "v" }));
	assert.equal(parseItems(many).length, PLUGIN_ITEMS_MAX);
});

test("输出值清单校验行数与长度上限", () => {
	assert.equal(checkRuleItems([]), null);
	assert.equal(checkRuleItems([{ key: "", value: "v" }]), null);
	assert.equal(checkRuleItems([{ key: "a", value: "" }]), "输出值每行 value 不能为空");
	assert.equal(
		checkRuleItems([{ key: "a", value: "v".repeat(PLUGIN_ITEM_VALUE_MAX + 1) }]),
		`输出值 value 最长 ${PLUGIN_ITEM_VALUE_MAX} 个字符`,
	);
	assert.equal(
		checkRuleItems([{ key: "k".repeat(PLUGIN_ITEM_KEY_MAX + 1), value: "v" }]),
		`输出值 key 最长 ${PLUGIN_ITEM_KEY_MAX} 个字符`,
	);
	assert.equal(
		checkRuleItems(Array.from({ length: PLUGIN_ITEMS_MAX + 1 }, () => ({ key: "k", value: "v" }))),
		`输出值最多 ${PLUGIN_ITEMS_MAX} 行`,
	);
});
