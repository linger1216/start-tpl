/** 任务闭环(tc_close)的常量真源,以及只依赖这些字面量的一行取用函数。 */

import { RANDOM_PALETTE, stableIndex } from "#/lib/tag-color";

/** 单个流程模板的状态数上限 —— zod 校验与编辑器「添加状态」共用 */
export const MAX_WORKFLOW_STATUSES = 30;

/** 单个流程模板的转移边上限 —— zod 校验与编辑器「添加边」共用 */
export const MAX_WORKFLOW_EDGES = 200;

/**
 * 人写文本的长度上限 —— 评论正文 / 征询回复 / 任务说明 / 填报里的文本值 / 数据范围条件的值,
 * **五个字段同口径**(之前散在 6 处各写一遍 5000,改一处必漏另一处)。
 */
export const MAX_TEXT_LENGTH = 5000;

/**
 * 状态定义 —— `value` 是英文标识(落库 / 边引用 / `tc_task.status`),`label` 是展示名。
 *
 * **UI 一律显示 `label`**,`value` 只在落库与边(`edges.from/to`)里用;不在这里放任何"中文映射表"。
 */
export type WorkflowStatus = { value: string; label: string; terminal?: boolean };

/**
 * 状态图**快照**的形状 —— `tc_workflow.payload`(模板本体)与 `tc_task.payload.workflow`(任务快照)
 * 是同一份 JSON。
 */
export type WorkflowPayload = {
	name?: string;
	statuses: WorkflowStatus[];
	initial: string;
	edges: { from: string; to: string; who: string[]; via: "direct" | "action" }[];
};

/**
 * 从流程快照(`tc_task.workflow` / `tc_workflow.payload` / `tc_log` 里摸出来的 any JSON)取状态清单。
 * 这个松散断言之前在 5 处各写一遍 —— 统一到这里。
 */
export function statusesOf(workflow: unknown): WorkflowStatus[] {
	const bag = workflow && typeof workflow === "object" ? (workflow as { statuses?: unknown }) : null;
	return Array.isArray(bag?.statuses) ? (bag.statuses as WorkflowStatus[]) : [];
}

/** 从状态清单取展示名;取不到就回退 `value`(不抛错) */
export function statusLabelOf(statuses: readonly WorkflowStatus[] | undefined, value: string): string {
	return statuses?.find((item) => item.value === value)?.label ?? value;
}

/**
 * 任务优先级 —— 三档,`tc_task.priority` 存为 `tinyint(1)` 数字:
 *   `0` = P0 · 最高(紧急)
 *   `1` = P1 · 高
 *   `2` = P2 · 普通
 *
 * `value` 是档位编号(进库),`label` 是展示名(`P0 · 最高` 等),renderer 一律走 label。
 * 取不到 / 为 null → 回退 "未设置",不抛错(老数据 / 未选优先级 都是这个分支)。
 *
 * 顺序敏感:`priorityToneOf` 也用同一编号索引,要改值就同时改 spec + 组件色板。
 */
export const TASK_PRIORITIES = [0, 1, 2] as const;
export type TaskPriority = (typeof TASK_PRIORITIES)[number];

export const TASK_PRIORITY_LABEL: Record<TaskPriority, string> = {
	0: "P0 · 最高",
	1: "P1 · 高",
	2: "P2 · 普通",
};

/**
 * 优先级档位 → 颜色(胶囊底 + 字)。
 *
 * 与任务卡片和详情头的优先级徽章同一口径 —— 徽章与筛选胶囊同色,同一个 P0 在两处长得一样。
 * 哈希键 `p{档位}` 是约定:改它就要同时改这两处,所以**都从这里取**。
 */
export function priorityToneOf(priority: number | string | null | undefined): string {
	const n = typeof priority === "string" ? Number(priority) : priority;
	return RANDOM_PALETTE[stableIndex(`p${n ?? "x"}`, RANDOM_PALETTE.length)];
}

/** 从 `tc_task.priority` 取展示名;null/未知/空 → "未设置" */
export function priorityLabelOf(priority: number | string | null | undefined): string {
	if (priority === null || priority === undefined || priority === "") return "未设置";
	const n = typeof priority === "string" ? Number(priority) : priority;
	return TASK_PRIORITY_LABEL[n as TaskPriority] ?? "未设置";
}

/** 驳回的常用原因 —— 点一下填进输入框,省得每次从零打字 */
export const REJECT_PRESETS = [
	"材料不完整",
	"数据有误",
	"信息不一致",
	"不符合要求",
	"依据不足",
	"需补充说明",
	"流程不符",
	"重复提交",
	"超出范围",
];
/** 通过的常用意见 */
export const APPROVE_PRESETS = ["情况属实", "符合要求", "材料齐全", "已核对无误", "同意办理"];

/** 驳回原因落成评论时的前缀 —— 服务端写、评论流识别共用。 */
export const REJECT_NOTE_PREFIX = "驳回原因:";

/** 任务角色名称。 */
export const ROLE_LABEL: Record<string, string> = {
	admin: "管理员",
	creator: "创建者",
	executor: "执行者",
	participant: "参与者",
};

export const roleLabelOf = (role: string): string => ROLE_LABEL[role] ?? role;

export const VIA_LABEL = { direct: "直接改", action: "审批动作" } as const;

/** ⓘ 里「为什么有这些按钮」的一句话 —— 与记录头的按钮组同口径 */
export const ROLE_WHY: Record<string, string> = {
	admin: "系统管理员:按流程模板与条件执行状态转移。",
	creator: "任务创建人:编辑 / 删除 / 发起征询按身份;状态类按钮按模板里 who 含 creator 的边。",
	executor: "执行者:转交 / 发起征询按身份;状态类按钮按模板里 who 含 executor 的边。",
	participant: "参与者:发起征询按身份;状态类按钮按模板里 who 含 participant 的边。",
	viewer: "你不在这条任务的流程里(既不是创建人、也不是成员):只能看,不能推进。",
};
/** 「临期」阈值(7 天)—— 与服务端统计/筛选一致:卡片的临期标与「7 天内到期」同口径 */
const DUE_SOON_MS = 7 * 24 * 60 * 60 * 1000;

/** 单人提醒的逐人冷却(分钟)—— 实现与界面文案同源 */
export const REMINDER_COOLDOWN_MINUTES = 30;

export function taskDeadlineState(dueAt: string | null, now: number): "soon" | "overdue" | null {
	if (!dueAt || !Number.isFinite(now)) return null;
	const remaining = Date.parse(dueAt) - now;
	if (!Number.isFinite(remaining)) return null;
	if (remaining < 0) return "overdue";
	return remaining <= DUE_SOON_MS ? "soon" : null;
}
