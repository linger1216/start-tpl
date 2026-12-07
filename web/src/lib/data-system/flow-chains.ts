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
	rawCounts: Record<string, number>;
}): { chains: FlowChain[]; stats: FlowStats } {
	const chains: FlowChain[] = [];
	const subjectIds = new Map<string, string[]>();
	for (const subject of input.subjects) {
		const ids = subjectIds.get(subject.subjectType);
		if (ids) ids.push(subject.id);
		else subjectIds.set(subject.subjectType, [subject.id]);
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
				const ids = subjectIds.get(mapping.targetSubjectType) ?? [];
				chains.push({
					key: `${source.id}|${pipeline.id}|${mapping.id}`,
					source,
					pipeline,
					mapping,
					rawCount,
					subjectCount: ids.length,
					...(ids.length === 1 ? { subjectId: ids[0] } : {}),
					...(ids.length === 0 ? { breakAt: "subject" as const } : {}),
				});
			}
		}
	}

	chains.sort(compareChains);
	const stats: FlowStats = {
		sources: input.sources.length,
		raw: Object.values(input.rawCounts).reduce((sum, count) => sum + count, 0),
		pipelines: input.pipelines.length,
		mappings: input.mappings.length,
		subjects: input.subjects.length,
		complete: chains.filter((chain) => !chain.breakAt).length,
		broken: chains.filter((chain) => chain.breakAt).length,
	};
	return { chains, stats };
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
export function breakHint(chain: FlowChain): string {
	switch (chain.breakAt) {
		case "raw":
		case "pipeline":
			return "还没有数据治理 —— 这条数据源读进来的行不会进入任何档案。";
		case "mapping":
			return "还没有数据映射 —— 治理结果还没告诉系统该写成哪个字段。";
		case "subject":
			return `还没有「${chain.mapping?.targetSubjectType ?? ""}」类型的档案 —— 导入后会自动建档。`;
		default:
			return "";
	}
}
