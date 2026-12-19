import type {
	DataMapping,
	DataPipeline,
	DataSource,
	FieldMapping,
	GovernanceOutput,
	GovernanceStep,
	MatchStrategy,
	SourceField,
} from "../api/data-system";

/**
 * 数据治理配置备份文件。
 *
 * 只备份「配置」:数据源读取配置、治理流程、数据映射 —— 不含主体档案、原始数据行、
 * Excel 工作簿本体。恢复后数据源仍要到「原始数据」页重新导入 Excel。
 *
 * 跨环境引用一律用**名称**而不是 ID:ID 在新环境里不存在,名称是人维护的稳定锚点。
 */
export const BACKUP_FORMAT = "stack-tpl.data-governance-backup";
export const BACKUP_VERSION = 1;

/** chain = 数据源 + 治理流程 + 数据映射;pipeline = 只治理流程。 */
export type BackupScope = "chain" | "pipeline";

export type BackupSource = {
	name: string;
	sourceType: "excel";
	config: { excel: { sheet: string; headerRow: number; dataStartRow: number }; fields: SourceField[] };
	share: 0 | 1;
	status: 0 | 1;
};

export type BackupPipeline = {
	name: string;
	/** 引用的数据源名称。 */
	sourceName: string;
	steps: GovernanceStep[];
	fields: GovernanceOutput[];
	share: 0 | 1;
	status: 0 | 1;
};

export type BackupMapping = {
	name: string;
	/** 引用的治理流程名称。 */
	pipelineName: string;
	targetSubjectType: string;
	mapping: {
		/** 旧备份没有 mode,按复制字段处理。 */
		mode?: "copy" | "link";
		onMissing?: "skip" | "create";
		matchStrategies: MatchStrategy[];
		fieldMap: Record<string, FieldMapping>;
	};
	status: 0 | 1;
};

export type GovernanceBackup = {
	format: typeof BACKUP_FORMAT;
	version: typeof BACKUP_VERSION;
	exportedAt: string;
	scope: BackupScope;
	sources: BackupSource[];
	pipelines: BackupPipeline[];
	mappings: BackupMapping[];
};

/**
 * 从当前可见的列表数据生成备份。
 *
 * - `pipeline` 范围只带治理流程;数据源和数据映射留空。
 * - `chain` 范围的数据源**只包含被治理流程引用的那些** —— 导出用户没在用的数据源,
 *   恢复时反而可能覆盖目标环境的同名数据源。
 * - 数据源在当前操作者视角不可见时,其治理流程也跳过:引用还原不出来,导出就是坏数据。
 */
export function buildBackup(input: {
	scope: BackupScope;
	sources: DataSource[];
	pipelines: DataPipeline[];
	mappings: DataMapping[];
	exportedAt?: string;
}): GovernanceBackup {
	const sourceById = new Map(input.sources.map((row) => [row.id, row] as const));
	const pipelineNames = new Map(input.pipelines.map((row) => [row.id, row.name] as const));
	const chain = input.scope === "chain";
	const pipelines: BackupPipeline[] = [];
	for (const row of input.pipelines) {
		const source = sourceById.get(row.sourceId);
		if (!source) continue;
		// 全链路备份只承载 Excel 源，接口/数据库源的治理与映射不能脱离源配置单独恢复。
		if (chain && source.sourceType !== "excel") continue;
		const sourceName = source.name;
		pipelines.push({
			name: row.name,
			sourceName,
			steps: row.steps ?? [],
			fields: row.fields ?? [],
			share: row.share,
			status: row.status,
		});
	}
	const usedSources = new Set(pipelines.map((row) => row.sourceName));
	const keptPipelines = new Set(pipelines.map((row) => row.name));
	return {
		format: BACKUP_FORMAT,
		version: BACKUP_VERSION,
		exportedAt: input.exportedAt ?? new Date().toISOString(),
		scope: input.scope,
		// 备份格式只承载 Excel 源:接口/数据库源的连接与凭据不进备份文件。
		sources: chain
			? input.sources
					.filter((row) => usedSources.has(row.name) && row.sourceType === "excel")
					.map((row) => ({
						name: row.name,
						sourceType: "excel" as const,
						config: {
							excel: {
								sheet: row.config.excel?.sheet ?? "",
								headerRow: row.config.excel?.headerRow ?? 1,
								dataStartRow: row.config.excel?.dataStartRow ?? 2,
							},
							fields: row.config.fields,
						},
						share: row.share,
						status: row.status,
					}))
			: [],
		pipelines,
		mappings: chain
			? input.mappings.flatMap((row) => {
					const pipelineName = pipelineNames.get(row.pipelineId);
					if (!pipelineName || !keptPipelines.has(pipelineName)) return [];
					return [
						{
							name: row.name,
							pipelineName,
							targetSubjectType: row.targetSubjectType,
							mapping: row.mapping,
							status: row.status,
						},
					];
				})
			: [],
	};
}

/** 备份文件名:带范围与导出时刻,同级目录多个备份不会互相覆盖。 */
export function backupFileName(scope: BackupScope, date = new Date()) {
	const pad = (value: number) => String(value).padStart(2, "0");
	const stamp = `${date.getFullYear()}${pad(date.getMonth() + 1)}${pad(date.getDate())}-${pad(date.getHours())}${pad(date.getMinutes())}`;
	return `数据治理备份-${scope === "chain" ? "全链路" : "治理流程"}-${stamp}.json`;
}

function text(value: unknown, label: string) {
	if (typeof value !== "string" || value.trim() === "") throw new Error(`${label}不能为空`);
	return value.trim();
}

function object(value: unknown, label: string) {
	if (!value || typeof value !== "object" || Array.isArray(value)) throw new Error(`${label}格式不正确`);
	return value as Record<string, unknown>;
}

function status(value: unknown): 0 | 1 {
	return value === 1 ? 1 : 0;
}

function parseSource(raw: unknown, index: number): BackupSource {
	const item = object(raw, `第 ${index + 1} 个数据源`);
	const config = object(item.config, `数据源「${String(item.name)}」的读取配置`);
	const fields = Array.isArray(config.fields) ? config.fields : [];
	// 旧备份文件把三个读取参数放在顶层,新格式放在 excel 里。
	const excel = config.excel && typeof config.excel === "object" ? (config.excel as Record<string, unknown>) : config;
	return {
		name: text(item.name, `第 ${index + 1} 个数据源的名称`),
		sourceType: "excel",
		config: {
			excel: {
				sheet: typeof excel.sheet === "string" ? excel.sheet : "",
				headerRow: Number(excel.headerRow) || 1,
				dataStartRow: Number(excel.dataStartRow) || 1,
			},
			fields: fields as SourceField[],
		},
		share: status(item.share),
		status: status(item.status),
	};
}

function parsePipeline(raw: unknown, index: number): BackupPipeline {
	const item = object(raw, `第 ${index + 1} 个治理流程`);
	const name = text(item.name, `第 ${index + 1} 个治理流程的名称`);
	return {
		name,
		sourceName: text(item.sourceName, `治理流程「${name}」的数据源名称`),
		steps: Array.isArray(item.steps) ? (item.steps as GovernanceStep[]) : [],
		fields: Array.isArray(item.fields) ? (item.fields as GovernanceOutput[]) : [],
		share: status(item.share),
		status: status(item.status),
	};
}

function parseMapping(raw: unknown, index: number): BackupMapping {
	const item = object(raw, `第 ${index + 1} 个数据映射`);
	const name = text(item.name, `第 ${index + 1} 个数据映射的名称`);
	const mapping = object(item.mapping, `数据映射「${name}」的字段配置`);
	return {
		name,
		pipelineName: text(item.pipelineName, `数据映射「${name}」的治理流程名称`),
		targetSubjectType: text(item.targetSubjectType, `数据映射「${name}」的主体类型`),
		mapping: {
			...(mapping.mode === "link" || mapping.mode === "copy" ? { mode: mapping.mode } : {}),
			...(mapping.onMissing === "skip" || mapping.onMissing === "create" ? { onMissing: mapping.onMissing } : {}),
			matchStrategies: Array.isArray(mapping.matchStrategies) ? (mapping.matchStrategies as MatchStrategy[]) : [],
			fieldMap:
				mapping.fieldMap && typeof mapping.fieldMap === "object"
					? (mapping.fieldMap as Record<string, FieldMapping>)
					: {},
		},
		status: status(item.status),
	};
}

export type RestoreKind = "source" | "pipeline" | "mapping";
/** create = 目标环境没有同名记录;update = 覆盖同名记录;blocked = 引用解析不出来,跳过。 */
export type RestoreAction = "create" | "update" | "blocked";
export type RestorePlanItem = {
	kind: RestoreKind;
	name: string;
	action: RestoreAction;
	reason?: string;
};

export const restoreKindLabels: Record<RestoreKind, string> = {
	source: "数据源",
	pipeline: "治理流程",
	mapping: "数据映射",
};

/**
 * 恢复预演:只回名字、动作与原因,不碰网络。
 *
 * 冲突语义是「同名覆盖」:恢复是拿备份覆盖回目标环境,跳过会让重复导入失效。
 * 覆盖可能被服务端的依赖守卫拒绝(有启用的下游治理/映射时不能改其配置),
 * 那种失败发生在执行期,这里只预演引用是否解析得出来。
 */
export function planRestore(
	backup: GovernanceBackup,
	existing: { sources: Array<{ name: string }>; pipelines: Array<{ name: string }>; mappings: Array<{ name: string }> },
): RestorePlanItem[] {
	const existingSources = new Set(existing.sources.map((row) => row.name));
	const existingPipelines = new Set(existing.pipelines.map((row) => row.name));
	const existingMappings = new Set(existing.mappings.map((row) => row.name));
	// 备份内同名的先到先得,与执行期一致(名称在服务端不唯一)。
	const backupSources = new Set(backup.sources.map((row) => row.name));
	const backupPipelines = new Set(backup.pipelines.map((row) => row.name));
	const items: RestorePlanItem[] = [];
	for (const row of backup.sources) {
		items.push({
			kind: "source",
			name: row.name,
			action: existingSources.has(row.name) ? "update" : "create",
		});
	}
	for (const row of backup.pipelines) {
		const resolvable = existingSources.has(row.sourceName) || backupSources.has(row.sourceName);
		items.push({
			kind: "pipeline",
			name: row.name,
			action: resolvable ? (existingPipelines.has(row.name) ? "update" : "create") : "blocked",
			...(resolvable ? {} : { reason: `找不到数据源「${row.sourceName}」` }),
		});
	}
	for (const row of backup.mappings) {
		const resolvable = existingPipelines.has(row.pipelineName) || backupPipelines.has(row.pipelineName);
		items.push({
			kind: "mapping",
			name: row.name,
			action: resolvable ? (existingMappings.has(row.name) ? "update" : "create") : "blocked",
			...(resolvable ? {} : { reason: `找不到治理流程「${row.pipelineName}」` }),
		});
	}
	return items;
}

/** 解析备份文件;格式、版本、必填名称有问题时抛中文错误,恢复前就拦住。 */
export function parseBackup(source: string): GovernanceBackup {
	let raw: unknown;
	try {
		raw = JSON.parse(source);
	} catch {
		throw new Error("不是有效的 JSON 文件");
	}
	if (!raw || typeof raw !== "object" || Array.isArray(raw)) throw new Error("备份文件内容不是对象");
	const data = raw as Record<string, unknown>;
	if (data.format !== BACKUP_FORMAT) throw new Error("这不是数据治理备份文件");
	if (data.version !== BACKUP_VERSION) {
		throw new Error(`备份文件版本不支持（${String(data.version)}），请用当前版本重新导出`);
	}
	if (data.scope !== "chain" && data.scope !== "pipeline") throw new Error("备份文件缺少导出范围");
	const scope = data.scope;
	const pipelines = Array.isArray(data.pipelines) ? data.pipelines.map(parsePipeline) : null;
	if (!pipelines) throw new Error("备份文件缺少治理流程列表");
	if (scope === "chain" && (!Array.isArray(data.sources) || !Array.isArray(data.mappings))) {
		throw new Error("备份文件缺少数据源或数据映射列表");
	}
	return {
		format: BACKUP_FORMAT,
		version: BACKUP_VERSION,
		exportedAt: typeof data.exportedAt === "string" ? data.exportedAt : "",
		scope,
		sources: Array.isArray(data.sources) ? data.sources.map(parseSource) : [],
		pipelines,
		mappings: Array.isArray(data.mappings) ? data.mappings.map(parseMapping) : [],
	};
}
