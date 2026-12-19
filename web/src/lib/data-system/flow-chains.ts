import type { DataMapping, DataPipeline, DataSource, DataSubject } from "../api/data-system";

/** 链路里的五个环节,顺序就是数据流的方向。 */
export type FlowStage = "source" | "raw" | "pipeline" | "mapping" | "subject";

/** 一条「数据源 → 治理 → 映射 → 档案」的可读链路;缺环节时链在那一段断开。 */
export type FlowChain = {
	/** 链路的身份:`源|治理|映射`,缺的环节用 `_` 占位。 */
	key: string;
	source: DataSource;
	pipeline?: DataPipeline;
	mapping?: DataMapping;
	/** 这一条数据源下的原始行数。 */
	rawCount: number;
	/** 映射目标类型下已有的档案数。 */
	subjectCount: number;
	/** 目标类型下只有一条档案时给出它的 id,便于直接打开详情。 */
	subjectId?: string;
	/** 第一个缺失的环节;齐全时为 undefined。 */
	breakAt?: FlowStage;
};

/** 流程页顶部的过滤条件:按主体类型看链路,和看到哪些档案。 */
export type FlowFilter = {
	/** 只看写出这类档案的链路;空 = 全部。 */
	subjectType?: string;
};
export type FlowSubjectType = { type: string; subjects: number; chains: number };

export type FlowStats = {
	sources: number;
	raw: number;
	pipelines: number;
	mappings: number;
	subjects: number;
	complete: number;
	broken: number;
};

const BREAK_ORDER: Record<FlowStage, number> = { source: 0, raw: 1, pipeline: 2, mapping: 3, subject: 4 };

function compareChains(left: FlowChain, right: FlowChain): number {
	// 完整的链路排在前面,断点越靠后越靠前;同级按名称,便于一眼找到断在哪。
	const leftBreak = left.breakAt ? BREAK_ORDER[left.breakAt] : Number.MAX_SAFE_INTEGER;
	const rightBreak = right.breakAt ? BREAK_ORDER[right.breakAt] : Number.MAX_SAFE_INTEGER;
	if (leftBreak !== rightBreak) return rightBreak - leftBreak;
	return [left.source.name, left.pipeline?.name ?? "", left.mapping?.name ?? ""]
		.join("\u0000")
		.localeCompare([right.source.name, right.pipeline?.name ?? "", right.mapping?.name ?? ""].join("\u0000"));
}

/**
 * 把四张表拼成链路。
 *
 * 一个数据源下每个「治理 + 映射」组合各占一行:映射是按目标主体类型写的,
 * 同一条治理挂多个映射时它们各自落到不同档案,拆开看才看得出哪一段断了。
 */
export function buildFlowChains(input: {
	sources: DataSource[];
	pipelines: DataPipeline[];
	mappings: DataMapping[];
	subjects: DataSubject[];
	/** 只给数量与唯一 id 的轻量汇总;传了就不扫 subjects 全量。 */
	subjectCounts?: Record<string, { count: number; firstId?: string }>;
	rawCounts: Record<string, number>;
	filter?: FlowFilter;
}): { chains: FlowChain[]; stats: FlowStats; subjectTypes: FlowSubjectType[] } {
	const chains: FlowChain[] = [];
	const subjectGroups = new Map<string, { count: number; firstId?: string }>();
	if (input.subjectCounts) {
		for (const [type, group] of Object.entries(input.subjectCounts)) subjectGroups.set(type, group);
	} else {
		for (const subject of input.subjects) {
			const group = subjectGroups.get(subject.subjectType) ?? { count: 0, firstId: subject.id };
			group.count += 1;
			subjectGroups.set(subject.subjectType, group);
		}
	}

	for (const source of input.sources) {
		const rawCount = input.rawCounts[source.id] ?? 0;
		const pipelines = input.pipelines.filter((item) => item.sourceId === source.id);
		if (pipelines.length === 0) {
			chains.push({ key: `${source.id}|_|_`, source, rawCount, subjectCount: 0, breakAt: "pipeline" });
			continue;
		}
		for (const pipeline of pipelines) {
			const mappings = input.mappings.filter((item) => item.pipelineId === pipeline.id);
			if (mappings.length === 0) {
				chains.push({
					key: `${source.id}|${pipeline.id}|_`,
					source,
					pipeline,
					rawCount,
					subjectCount: 0,
					breakAt: "mapping",
				});
				continue;
			}
			for (const mapping of mappings) {
				const group = subjectGroups.get(mapping.targetSubjectType) ?? { count: 0 };
				chains.push({
					key: `${source.id}|${pipeline.id}|${mapping.id}`,
					source,
					pipeline,
					mapping,
					rawCount,
					subjectCount: group.count,
					...(group.count === 1 && group.firstId ? { subjectId: group.firstId } : {}),
					...(group.count === 0 ? { breakAt: "subject" as const } : {}),
				});
			}
		}
	}

	// 过滤发生在统计之前:顶部数字跟着筛选走,不然「只看人」时数字还在说全库。
	const subjectType = input.filter?.subjectType ?? "";
	const visible = subjectType ? chains.filter((chain) => chain.mapping?.targetSubjectType === subjectType) : chains;
	visible.sort(compareChains);

	const countedSources = new Set(visible.map((chain) => chain.source.id));
	const countedPipelines = new Set(visible.map((chain) => chain.pipeline?.id).filter(Boolean));
	const countedMappings = new Set(visible.map((chain) => chain.mapping?.id).filter(Boolean));
	// 一个源会出现在多条链路里(每条映射一行),按链路累加会把它的原始数据重复计数。
	const visibleRaw = Array.from(countedSources).reduce((sum, id) => sum + (input.rawCounts[id] ?? 0), 0);
	const subjectTotal = subjectType
		? (subjectGroups.get(subjectType)?.count ?? 0)
		: Array.from(subjectGroups.values()).reduce((sum, group) => sum + group.count, 0);

	const stats: FlowStats = {
		sources: subjectType ? countedSources.size : input.sources.length,
		raw: subjectType ? visibleRaw : Object.values(input.rawCounts).reduce((sum, count) => sum + count, 0),
		pipelines: subjectType ? countedPipelines.size : input.pipelines.length,
		mappings: subjectType ? countedMappings.size : input.mappings.length,
		subjects: subjectTotal,
		complete: visible.filter((chain) => !chain.breakAt).length,
		broken: visible.filter((chain) => chain.breakAt).length,
	};

	// 类型清单不给过滤后的结果 —— 它就是下拉自己的选项,跟着筛选跑会把自己选没。
	const types = new Map<string, FlowSubjectType>();
	for (const [type, group] of subjectGroups) {
		types.set(type, { type, subjects: group.count, chains: 0 });
	}
	for (const chain of chains) {
		const type = chain.mapping?.targetSubjectType;
		const entry = type ? types.get(type) : undefined;
		if (entry) entry.chains += 1;
	}
	const subjectTypes = Array.from(types.values()).sort((left, right) => left.type.localeCompare(right.type));

	return { chains: visible, stats, subjectTypes };
}

/** 阶段在句子里的说法,断点提示用。 */
export const flowStageLabels: Record<FlowStage, string> = {
	source: "数据源",
	raw: "原始数据",
	pipeline: "数据治理",
	mapping: "数据映射",
	subject: "主体档案",
};

/** 断点提示文案:说明缺什么、下一步做什么。 */
export function breakHint(chain: FlowChain, typeLabel?: string): string {
	switch (chain.breakAt) {
		case "raw":
		case "pipeline":
			return "还没有数据治理 —— 这条数据源读进来的行不会进入任何档案。";
		case "mapping":
			return "还没有数据映射 —— 治理结果还没告诉系统该写成哪个字段。";
		case "subject":
			return `还没有「${typeLabel || chain.mapping?.targetSubjectType || ""}」类型的档案 —— 导入后会自动建档。`;
		default:
			return "";
	}
}
