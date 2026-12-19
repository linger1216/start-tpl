import { PLACEHOLDER_EMPTY } from "#/lib/constants";
import { roleLabelOf, statusLabelOf, type WorkflowStatus } from "#/lib/task/close-spec";

type Member = { userId: string; name: string | null };

/** 动作流中的一条动作 —— 详情接口返回的行,与 API 层共用同一形状。 */
export type TaskActionItem = {
	id: string;
	rootActionId: string;
	isLocking: boolean;
	fromStatus: string | null;
	toStatus: string | null;
	creatorId: string;
	creatorName: string | null;
	assigneeId: string;
	assigneeName: string | null;
	status: string;
};

/**
 * 「交给谁」的候选:创建人 / 执行人 / 参与者各一行,按人员 id 去重。
 *
 * 入参里的 `meId` + `isAdmin` 决定「我」是否出现在候选里:
 * - 非管理员不能把动作交给自己,直接过滤掉;
 * - 管理员例外(代他人发起是管理员场景)。
 * 执行人只在与创建人重复时被去重收掉(创建人排在最前,先到先得)。
 */
export function peopleOptionsOf(input: {
	creatorId: string;
	creatorName: string | null;
	/** 执行人是任务列;传入后在候选里单列一行(与创建人重复时去重) */
	executorId?: string | null;
	executorName?: string | null;
	members: readonly Member[];
	meId: string;
	isAdmin: boolean;
}) {
	const list = [
		{ value: input.creatorId, label: input.creatorName ?? "创建人", hint: roleLabelOf("creator") },
		...(input.executorId
			? [{ value: input.executorId, label: input.executorName ?? input.executorId, hint: roleLabelOf("executor") }]
			: []),
		...input.members.map((row) => ({
			value: row.userId,
			label: row.name ?? row.userId,
			hint: roleLabelOf("participant"),
		})),
	];
	const seen = new Set<string>();
	return list.filter((option) => {
		if (option.value === input.meId && !input.isAdmin) return false;
		if (seen.has(option.value)) return false;
		seen.add(option.value);
		return true;
	});
}

/**
 * 「轮到你了」的待办条目。
 *
 * `pending` 必须是**已经筛好的**:指给我、且还 `active` 的那几条(筛法在详情页,与服务端
 * 「有没有轮到我的动作」同一判据)。所以这里不再判 `status` —— 进来的都待答复。
 */
export function todoItemsOf(
	pending: readonly TaskActionItem[],
	all: readonly TaskActionItem[],
	statuses: WorkflowStatus[],
) {
	return pending.map((row) => {
		const root = all.find((item) => item.id === row.rootActionId);
		return {
			id: row.id,
			title:
				row.isLocking && root?.toStatus
					? `${row.creatorName ?? PLACEHOLDER_EMPTY} 发起 ${statusLabelOf(statuses, root.fromStatus ?? "")} → ${statusLabelOf(statuses, root.toStatus)}`
					: `${row.creatorName ?? PLACEHOLDER_EMPTY} 发起征询`,
			consult: !row.isLocking,
		};
	});
}

/**
 * 「处理顺序」提示:把已选人员 id 换成展示名,并按审批 / 征询两种模式拼一句人话。
 *
 * 入参:
 * - `mode`:`approve` 审批、`consult` 征询、`null` 还没选模式(只给中性提示);
 * - `ids`:已选人员,**数组顺序就是处理顺序**;
 * - `people`:候选表,用于查展示名;查不到回退 id;
 * - `target`:审批通过后的目标状态名(缺省显示「目标状态」)。
 */
export function orderHintOf(
	mode: "approve" | "consult" | null,
	ids: readonly string[],
	people: readonly { value: string; label: string }[],
	target?: string,
	flowMode: "serial" | "parallel" = "serial",
) {
	if (!ids.length)
		return {
			names: [],
			text: mode === "approve" ? "选好审批人后,这里会显示他们审批的先后顺序。" : "选好后,这里会显示征询的先后顺序。",
		};
	const names = ids.map((id) => people.find((person) => person.value === id)?.label ?? id);
	const destination = target ?? "目标状态";
	return {
		names,
		text:
			mode === "approve"
				? ids.length > 1
					? `这 ${ids.length} 位会依次审批,全部通过后进入「${destination}」;任一人驳回就退回当前状态。`
					: `通过后进入「${destination}」;驳回则退回当前状态。`
				: flowMode === "parallel" && ids.length > 1
					? `${ids.length} 位会同时收到征询，全部回复后结束。`
					: ids.length > 1
						? `${ids.length} 位会依次收到征询,先选的人先收到。`
						: "这位会收到征询并回复。",
	};
}
