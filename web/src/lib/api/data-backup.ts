import type { BackupScope, GovernanceBackup, RestoreKind } from "../data-system/backup";
import { apiRequest } from "./client";
import type { DataMapping, DataPipeline, DataSource } from "./data-system";

type Row = DataSource | DataPipeline | DataMapping;

export type RestoreOutcome = {
	kind: RestoreKind;
	name: string;
	status: "created" | "updated" | "skipped" | "failed";
	message?: string;
};

const paths = {
	sources: "/data-sources",
	pipelines: "/data-pipelines",
	mappings: "/data-mappings",
} as const;

/** 取全量并按名称建索引;重名取第一条,与恢复预演的口径一致。 */
async function nameIndex(path: string) {
	const rows: Row[] = [];
	let total = 0;
	for (let page = 1; page === 1 || rows.length < total; page += 1) {
		const result = await apiRequest<{ rows: Row[]; total: number }>("GET", path, {
			query: { page, pageSize: 100 },
		});
		const next = result.rows ?? [];
		if (next.length === 0) break;
		rows.push(...next);
		total = result.total;
	}
	const byName = new Map<string, Row>();
	for (const row of rows) if (!byName.has(row.name)) byName.set(row.name, row);
	return byName;
}

/**
 * 执行恢复:数据源 → 治理流程 → 数据映射,名称逐级解析成目标环境的 ID。
 *
 * 同名覆盖(带原 ID 发 PUT)而不是新建,保住下游引用。单项失败不影响后续,
 * 服务端因启用下游而拒绝覆盖时,错误原文进结果列表。
 */
export async function restoreBackup(backup: GovernanceBackup): Promise<RestoreOutcome[]> {
	const sources = await nameIndex(paths.sources);
	const pipelines = await nameIndex(paths.pipelines);
	const mappings = await nameIndex(paths.mappings);
	const outcomes: RestoreOutcome[] = [];

	const write = async (
		kind: RestoreKind,
		name: string,
		path: string,
		input: Record<string, unknown>,
		index: Map<string, Row>,
	) => {
		const existing = index.get(name);
		try {
			const saved = await apiRequest<Row>(
				existing ? "PUT" : "POST",
				existing ? `${path}/${encodeURIComponent(existing.id)}` : path,
				{ body: input },
			);
			// 新建后立刻放进索引,下游按名称解析得到新 ID。
			if (!existing) index.set(name, saved);
			outcomes.push({ kind, name, status: existing ? "updated" : "created" });
		} catch (error) {
			outcomes.push({
				kind,
				name,
				status: "failed",
				message: error instanceof Error ? error.message : String(error),
			});
		}
	};

	for (const row of backup.sources) {
		await write("source", row.name, paths.sources, row, sources);
	}
	for (const row of backup.pipelines) {
		const source = sources.get(row.sourceName);
		if (!source) {
			outcomes.push({
				kind: "pipeline",
				name: row.name,
				status: "skipped",
				message: `找不到数据源「${row.sourceName}」`,
			});
			continue;
		}
		await write(
			"pipeline",
			row.name,
			paths.pipelines,
			{
				name: row.name,
				sourceId: source.id,
				steps: row.steps,
				output: row.output,
				share: row.share,
				status: row.status,
			},
			pipelines,
		);
	}
	for (const row of backup.mappings) {
		const pipeline = pipelines.get(row.pipelineName);
		if (!pipeline) {
			outcomes.push({
				kind: "mapping",
				name: row.name,
				status: "skipped",
				message: `找不到治理流程「${row.pipelineName}」`,
			});
			continue;
		}
		await write(
			"mapping",
			row.name,
			paths.mappings,
			{
				name: row.name,
				pipelineId: pipeline.id,
				targetSubjectType: row.targetSubjectType,
				mapping: row.mapping,
				status: row.status,
			},
			mappings,
		);
	}
	return outcomes;
}

export type { BackupScope };
