import { mutationOptions, queryOptions } from "@tanstack/react-query";
import { apiRequest } from "./client";

type Status = 0 | 1;

type ResourceRow = {
	id: string;
	status: Status;
	canManage?: boolean;
	updatedAt?: string;
};

export type SourceField = { key: string; label: string };

/** 数据源对接方式:Excel 上传、接口拉取、数据库表读取。 */
export type SourceType = "excel" | "http" | "database";

export type HTTPSource = {
	method: string;
	url: string;
	/** 读取时被服务端打码;留原值表示不修改。 */
	token?: string;
	/** 数据所在字段路径,如 data.rows;为空表示响应本身是数组。 */
	rowsPath?: string;
	timeoutSeconds?: number;

	/** 页码分页:参数名可配,起始页 1 或 0。 */
	pageParam?: string;
	pageSizeParam?: string;
	pageStart?: number;
	pageSize?: number;
	maxPages?: number;

	/** 时间窗口:只取时间列落在最近 N 分钟内的行,窗口起止按参数名传给对方。 */
	startTimeParam?: string;
	endTimeParam?: string;
	timeFormat?: "datetime" | "unix" | "unix_ms";
	windowColumn?: string;
	keyColumn?: string;
	windowMinutes?: number;
	/** 「首次同步」的起点(按时间格式写);留空表示不带时间参数。 */
	fullStart?: string;
};

/** 一次数据库连接测试的结果:连上后列出目标表的列。 */
export type DatabaseProbeResult = {
	elapsedMs: number;
	table?: string;
	columns: string[];
	/** 只表示连接或列结构查询失败;此时 columns 为空。 */
	error?: string;
};

/** 一次接口试调的结果:真实请求一次,顺带推断能确定的参数(推断不出的为空)。 */
export type HTTPProbeResult = {
	/** 实际请求的地址,已按分页与窗口参数拼好。 */
	url: string;
	status: number;
	elapsedMs: number;
	/** 只表示请求或解析失败;此时 status / body 仍尽量回填。 */
	error?: string;
	rowsPath?: string;
	rowCount: number;
	fields: string[];
	rows: Record<string, string>[];
	body: string;
	pageParam?: string;
	pageSizeParam?: string;
	startTimeParam?: string;
	endTimeParam?: string;
	windowColumn?: string;
	keyColumn?: string;
};

export type DatabaseOperator =
	| "="
	| "!="
	| ">"
	| ">="
	| "<"
	| "<="
	| "in"
	| "not_in"
	| "like"
	| "not_like"
	| "is_null"
	| "is_not_null";

/** 结构化筛选条件:列 + 运算符 + 值,不接收裸 SQL。 */
export type DatabaseCondition = {
	column: string;
	operator: DatabaseOperator;
	value?: string;
};

export type DatabaseSource = {
	type: string;
	host: string;
	port: number;
	name: string;
	user: string;
	/** 读取时被服务端打码;留原值表示不修改。 */
	password?: string;
	table: string;
	orderBy?: string;

	/** 时间窗口增量:只取最近 N 分钟内变更的行,按唯一列去重。三项缺一即退回全量。 */
	windowColumn?: string;
	keyColumn?: string;
	windowMinutes?: number;

	/** 多个条件按 AND 组合,只接受列名/固定操作符/参数值。 */
	conditions?: DatabaseCondition[];
};

export type SyncSchedule = {
	mode: "manual" | "interval" | "cron";
	intervalSeconds?: number;
	cron?: string;
};

export type SourceConfig = {
	fields: SourceField[];
	excel?: { sheet: string; headerRow: number; dataStartRow: number };
	http?: HTTPSource;
	database?: DatabaseSource;
	schedule?: SyncSchedule;
};

/** 删除影响里各引用对象对应的管理页入口。 */
export const DELETE_IMPACT_KIND_PATHS: Record<string, string> = {
	data_source: "/data-system/sources",
	data_pipeline: "/data-system/pipelines",
	data_mapping: "/data-system/mappings",
	data_raw: "/data-system/raw",
	data_subject: "/data-system/subjects",
	data_subject_type: "/data-system/subjects",
};

export const DELETE_IMPACT_ACTION_LABELS: Record<string, string> = {
	delete: "删除",
	cleanup: "清理",
	detach: "解除关联",
};

export type DataDeleteImpactTarget =
	| "data_source"
	| "data_pipeline"
	| "data_mapping"
	| "data_raw"
	| "data_subject"
	| "data_subject_type";

export type DeleteImpactItem = { id: string; name: string };
export type DeleteImpactGroup = {
	kind: string;
	label: string;
	count: number;
	items?: DeleteImpactItem[];
	message?: string;
};
export type DeleteImpactEffect = {
	kind: string;
	label: string;
	count: number;
	action: string;
};
export type DeleteImpactChoice = {
	key: string;
	label: string;
	description?: string;
	danger: boolean;
};
export type DeleteImpact = {
	target: DataDeleteImpactTarget;
	targets: DeleteImpactItem[];
	blockers: DeleteImpactGroup[];
	effects: DeleteImpactEffect[];
	choices: DeleteImpactChoice[];
	forceAllowed: boolean;
};

export type DataSourceInput = {
	name: string;
	sourceType: SourceType;
	config: SourceConfig;
	share: Status;
	status: Status;
};
export type DataSource = DataSourceInput &
	ResourceRow & {
		/** 同步状态由服务端维护,只读。 */
		nextSyncAt?: string;
		lastSyncedAt?: string;
		lastSyncStatus?: string;
		lastSyncError?: string;
		/** 定时健康检查结果;接口与数据库源才有,空表示尚未检查。 */
		healthStatus?: "healthy" | "unhealthy" | "";
		healthError?: string;
		healthCheckedAt?: string;
	};

export type SyncRunStatus = "pending" | "running" | "success" | "failed";
export type SyncTriggerKind = "hook" | "schedule" | "manual" | "import";

/** 一次同步运行的记录:取到多少行、更新了多少档案与字段。 */
export type SyncRun = ResourceRow & {
	sourceId: string;
	/** 非空表示只跑了这一条映射;空表示整个数据源。 */
	mappingId?: string;
	/** 按主体类型查在建任务时返回,列表接口可能为空。 */
	sourceName?: string;
	triggerKind: SyncTriggerKind;
	runStatus: SyncRunStatus;
	fetchedRows: number;
	/** 已跑完治理的行数;与 fetchedRows 相除就是进度。 */
	processedRows: number;
	/** 这次取到的数据和上次不同;false 表示内容没变,跳过了重写。 */
	dataChanged: boolean;
	updatedSubjects: number;
	/** 这次新建了多少份档案;只报更新数时,建档轮次看起来像什么都没写。 */
	createdSubjects: number;
	updatedFields: number;
	/** 因类型不符或取值冲突没写进档案的字段数。 */
	skippedFields?: number;
	error?: string;
	startedAt?: string;
	finishedAt?: string;
	durationMs?: number;
};

export type ValueType = "text" | "date" | "number" | "boolean" | "array";
export type FieldValue = string | number | boolean | null | FieldValue[] | { [key: string]: FieldValue };
export type GovernanceOutput = { key: string; label?: string; type: ValueType; fromRaw?: string };

export type OperatorSlot = { key: string; label: string };
/** 算子参数槽:注册项给默认值,治理步骤可覆盖。 */
export type OperatorParam = {
	key: string;
	label: string;
	default?: string;
	hint?: string;
	required?: boolean;
	options?: string[];
};

/** 数据算子:后端 Go 代码注册的只读目录条目,不在数据库里。 */
export type OperatorDef = {
	id: string;
	name: string;
	summary: string;
	/** 输出值的类型建议;治理步骤选中算子时默认采用。 */
	type?: ValueType;
	params?: OperatorParam[];
	inputs: OperatorSlot[];
	outputs: OperatorSlot[];
	samples?: Array<Record<string, string>>;
};

/** 治理步骤:引用一个算子,按槽位绑定本数据源的输入/输出业务键;params 只存覆盖值。 */
export type GovernanceStep = {
	op: string;
	in: Record<string, string>;
	out: Record<string, string>;
	params?: Record<string, string>;
	/** 编辑器里同一行的算子链共用这个标记;执行与校验都不看它。 */
	group?: string;
};

export type RawArchive = {
	status: string;
	reason?: string;
	message?: string;
	at?: string;
};
export type RawRecord = {
	sourceId: string;
	cells: Record<string, string>;
	/** 最近一次同步的入档结果,只在详情追溯时展示:done/partial/skipped/failed/pending。 */
	archive?: RawArchive;
};
export type RawRecordRow = RawRecord & ResourceRow;
export type RawImportResult = { inserted: number; replaced: number; skipped: number };

export type DataPipelineInput = {
	name: string;
	sourceId: string;
	steps: GovernanceStep[];
	fields: GovernanceOutput[];
	share: Status;
	status: Status;
};
export type DataPipeline = DataPipelineInput & ResourceRow;

type WriteMode = "update" | "fill_empty" | "overwrite";
/** 存在方式:any 不存在就建、existing 只写已有字段、missing 只在不存在时创建。 */
export type FieldPresence = "any" | "existing" | "missing";
export type MatchMode = "value" | "contains" | "within";
/**
 * 匹配条件方向以「数据源字段 → 主体字段」为准:
 * value 为默认值匹配;contains = 数据源包含主体;within = 数据源被主体包含。
 * sourceY 是空间匹配时源 Y 字段,可留空表示 Match 对应字段本身存 x,y 或 GeoJSON。
 */
export type MatchStrategy = {
	key: string;
	match: Record<string, string>;
	modes?: Record<string, MatchMode>;
	sourceY?: Record<string, string>;
};
/** 写入规则:from 可选多个治理字段;目标为数字时相加,其他类型按顺序拼接。 */
export type FieldMapping = { from: string[]; writeMode?: WriteMode; presence?: FieldPresence };
export type DataMappingInput = {
	name: string;
	pipelineId: string;
	targetSubjectType: string;
	mapping: {
		/** copy 复制字段进档案;link 只把原始记录关联到档案。 */
		mode?: "copy" | "link";
		matchStrategies: MatchStrategy[];
		fieldMap: Record<string, FieldMapping>;
		/** 找不到档案时:skip 跳过该行,create 用该行新建档案。 */
		onMissing?: "skip" | "create";
	};
	status: Status;
};
export type DataMapping = DataMappingInput & ResourceRow;

export type SubjectAttribute = { type: ValueType; label?: string; value?: FieldValue };
export type SubjectFilterField = {
	key: string;
	label?: string;
	type: ValueType;
	masked?: boolean;
	values: string[];
};
export type DataSubjectInput = {
	subjectType: string;
	attrs: Record<string, SubjectAttribute>;
	/** 要删掉的字段;属性没出现在 attrs 里只表示没改它,不算删除。 */
	removeAttrs?: string[];
	status: Status;
};
export type DataSubject = DataSubjectInput & ResourceRow & { subjectName: string };

/** 一组把字段写进这份档案的来源:数据源 → 治理 → 映射,加上文件和工件表。 */
export type SubjectOrigin = {
	sourceId?: string;
	sourceName?: string;
	pipelineId?: string;
	pipelineName?: string;
	mappingId?: string;
	mappingName?: string;
	fileName?: string;
	sheet?: string;
	/** 写进来的字段,优先显示显示名。 */
	fields: string[];
	rows: number;
	lastUpdatedAt?: string;
};

/** 两份档案为什么连在一起:同一个字段(业务键或显示名相同)取了同一个值。 */
export type SubjectLink = {
	fieldKey: string;
	fieldLabel?: string;
	targetFieldKey: string;
	targetFieldLabel?: string;
	value: string;
};

/** 关联档案自己有值的字段 —— 关联图上要看的是数据,不是关系。 */
export type RelatedField = { key: string; label: string; type: string; value: string };

export type RelatedSubject = {
	id: string;
	subjectName: string;
	subjectType: string;
	links: SubjectLink[];
	fields: RelatedField[];
};

export type SubjectRelations = { origins: SubjectOrigin[]; related: RelatedSubject[] };

/** 主体档案详情里的关联原始记录;数据来自原始数据表,不复制进档案。 */
export type SubjectRecordField = { key: string; label: string };
export type SubjectRecord = {
	id: string;
	rawRecordId: string;
	sourceId: string;
	sourceName: string;
	mappingId: string;
	mappingName: string;
	createdAt: string;
	/** 为什么关联到这份档案:按映射的匹配规则给出的说明。 */
	reason: string;
	/** 本档案自己的建档原始记录(同一行数据,不是与他人的关联)。 */
	ownRecord: boolean;
	cells: Record<string, string>;
	fields: SubjectRecordField[];
};

/** 档案详情里的一个字段,只带展示需要的信息。 */
export type SubjectProfileField = { key: string; label: string; type: ValueType; value: string };
/** 某个数据源写进这份档案的扩展字段。 */
export type SubjectProfileSource = { sourceId?: string; sourceName: string; fields: SubjectProfileField[] };
export type SubjectProfile = {
	subject: DataSubject;
	/** 最后写入时间;subject 的元信息不出 JSON,走这个字段。 */
	updatedAt?: string;
	common: SubjectProfileField[];
	sources: SubjectProfileSource[];
};

/** 档案自己在地图上的一点(经纬度,WGS-84)。 */
export type SubjectGeometryPoint = { lng: number; lat: number };
/** 一个面:外环 + 若干个洞,坐标都是 [经度, 纬度]。 */
export type SubjectGeometryPolygon = { outer: number[][]; holes: number[][][] };
/** 一张面,可能由多个多边形组成。 */
export type SubjectGeometryFace = { polygons: SubjectGeometryPolygon[] };
/** 盖在档案上面的上层面(小区、网格)。 */
export type SubjectGeometryLayer = {
	subjectId: string;
	subjectType: string;
	name: string;
	face: SubjectGeometryFace;
};
export type SubjectGeometry = {
	subjectId: string;
	subjectType: string;
	name: string;
	point?: SubjectGeometryPoint;
	face?: SubjectGeometryFace;
	layers: SubjectGeometryLayer[];
};

export type FieldSource = {
	kind: "manual" | "import";
	sourceId?: string;
	sourceName?: string;
	pipelineId?: string;
	mappingId?: string;
	fileName?: string;
	sheet?: string;
	row?: number;
	inputHeaders?: string[];
	outputField?: string;
};

type FieldTransition = { beforePresent: boolean; before?: FieldValue; value: FieldValue; source: FieldSource };
export type FieldHistoryEntry = FieldTransition & {
	version: number;
	updatedAt: string;
	actorId: string;
	/** 操作人显示名,服务端按 actorId 查出来。 */
	actorName?: string;
};
type ImportChange = FieldTransition & { subjectId: string; subjectName: string; fieldKey: string };
type ImportIssue = {
	code: string;
	message: string;
	blocking: boolean;
	row?: number;
	mappingId?: string;
	fieldKey?: string;
};
export type ImportPreview = {
	digest: string;
	canConfirm: boolean;
	changes: ImportChange[];
	links: number;
	issues: ImportIssue[];
	rowCount: number;
};
type ImportResult = { updatedSubjects: number; createdSubjects: number; updatedFields: number };
async function encodeWorkbook(file: File) {
	const bytes = new Uint8Array(await file.arrayBuffer());
	let binary = "";
	for (let offset = 0; offset < bytes.length; offset += 32768) {
		binary += String.fromCharCode(...bytes.subarray(offset, offset + 32768));
	}
	return { fileName: file.name, fileBase64: btoa(binary) };
}

type ListQuery = {
	page: number;
	pageSize: number;
	keyword?: string;
	sourceId?: string;
	pipelineId?: string;
	subjectType?: string;
	filters?: string;
};
type Page<T> = { rows: T[]; total: number };

/** 按页取全量;导出与恢复前的名称解析都用它。 */
async function fetchAllRows<T>(
	path: string,
	query: Omit<ListQuery, "page" | "pageSize">,
	signal?: AbortSignal,
): Promise<T[]> {
	const rows: T[] = [];
	let total = 0;
	for (let page = 1; page === 1 || rows.length < total; page += 1) {
		const result = await apiRequest<Page<T>>("GET", path, { query: { ...query, page, pageSize: 100 }, signal });
		const next = result.rows ?? [];
		if (next.length === 0) break;
		rows.push(...next);
		total = result.total;
	}
	return rows;
}

function dataResource<T extends ResourceRow, TInput>(path: string) {
	const queryKey = ["data-system", path];
	return {
		queryKey,
		list: {
			queryOptions: (query: ListQuery) =>
				queryOptions({
					queryKey: [...queryKey, "list", query],
					queryFn: ({ signal }) => apiRequest<Page<T>>("GET", path, { query, signal }),
				}),
		},
		/** 按页取全部匹配行(不分页)—— 导出、恢复与下拉选项用。 */
		all: {
			queryOptions: (query: Omit<ListQuery, "page" | "pageSize">) =>
				queryOptions({
					queryKey: [...queryKey, "all", query],
					queryFn: ({ signal }) => fetchAllRows<T>(path, query, signal),
				}),
		},
		options: {
			queryOptions: () =>
				queryOptions({
					queryKey: [...queryKey, "options"],
					queryFn: async ({ signal }) => {
						const rows = await fetchAllRows<T>(path, {}, signal);
						return Array.from(new Map(rows.map((row) => [row.id, row])).values());
					},
				}),
		},
		detail: {
			queryOptions: (id: string) =>
				queryOptions({
					queryKey: [...queryKey, "detail", id],
					queryFn: ({ signal }) => apiRequest<T>("GET", `${path}/${encodeURIComponent(id)}`, { signal }),
					enabled: Boolean(id),
				}),
		},
		save: {
			mutationOptions: () =>
				mutationOptions({
					mutationFn: ({ id, input }: { id?: string; input: TInput }) =>
						id
							? apiRequest<T>("PUT", `${path}/${encodeURIComponent(id)}`, { body: input })
							: apiRequest<T>("POST", path, { body: input }),
				}),
		},
		remove: {
			mutationOptions: () =>
				mutationOptions({
					mutationFn: (input: string | { id: string; force?: boolean; choice?: string }) => {
						const id = typeof input === "string" ? input : input.id;
						const query: Record<string, string> = { ids: id };
						if (typeof input !== "string" && input.force) {
							query.force = "true";
							if (input.choice) query.choice = input.choice;
						}
						return apiRequest("DELETE", path, { query });
					},
				}),
		},
	};
}

// fixed 为真表示清单默认展示、参与搜索的固定字段;扩展字段只存在档案的属性里。
export type SubjectFieldSchema = {
	key: string;
	label?: string;
	type: string;
	fixed?: boolean;
	/** 页面上把值打码显示;导出仍给原值。 */
	masked?: boolean;
};
export type SubjectFieldUsage = SubjectFieldSchema & { count: number; total: number };
export type SubjectTypeInput = { code: string; name: string; fields: SubjectFieldSchema[] };

export type SubjectTypeSchema = {
	type: string;
	label?: string;
	/** 类型定义自己的 id:类型是档案的容器,改名、改字段、删除都动它。 */
	id?: string;
	fields: SubjectFieldSchema[];
};

export const dataApi = {
	sources: dataResource<DataSource, DataSourceInput>("/data-sources"),
	syncRuns: {
		list: {
			queryOptions: (sourceId: string | undefined, page = 1, pageSize = 20) =>
				queryOptions({
					queryKey: ["data-system", "/data-source-syncs", sourceId ?? "all", page, pageSize],
					queryFn: ({ signal }) =>
						apiRequest<Page<SyncRun>>("GET", "/data-source-syncs", {
							query: { sourceId, page, pageSize },
							signal,
						}),
				}),
		},
		request: {
			mutationOptions: () =>
				mutationOptions({
					mutationFn: (input: string | { sourceId: string; mappingId?: string }) => {
						const sourceId = typeof input === "string" ? input : input.sourceId;
						const mappingId = typeof input === "string" ? "" : (input.mappingId ?? "");
						return apiRequest<SyncRun>("POST", `/data-sources/${encodeURIComponent(sourceId)}/syncs`, {
							...(mappingId ? { body: { mappingId } } : {}),
						});
					},
				}),
		},
		token: {
			mutationOptions: () =>
				mutationOptions({
					mutationFn: (sourceId: string) =>
						apiRequest<{ token: string }>("POST", `/data-sources/${encodeURIComponent(sourceId)}/sync-token`),
				}),
		},
	},
	rawRecords: dataResource<RawRecordRow, RawRecord>("/data-raw-records"),
	pipelines: dataResource<DataPipeline, DataPipelineInput>("/data-pipelines"),
	mappings: dataResource<DataMapping, DataMappingInput>("/data-mappings"),
	subjects: dataResource<DataSubject, DataSubjectInput>("/data-subjects"),
	subjectCounts: {
		queryOptions: () =>
			queryOptions({
				queryKey: ["data-system", "/data-subjects", "counts"],
				queryFn: ({ signal }) =>
					apiRequest<{ rows: { type: string; total: number; firstId?: string }[] }>("GET", "/data-subjects/counts", {
						signal,
					}),
				select: (data) => data.rows,
			}),
	},
	fieldHistory: {
		queryOptions: (id: string, fieldKey: string, page: number, pageSize: number) =>
			queryOptions({
				queryKey: ["data-system", "/data-subjects", "field-history", id, fieldKey, page, pageSize],
				queryFn: ({ signal }) =>
					apiRequest<Page<FieldHistoryEntry>>("GET", `/data-subjects/${encodeURIComponent(id)}/field-history`, {
						query: { fieldKey, page, pageSize },
						signal,
					}),
			}),
	},
	subjectFilterOptions: {
		queryOptions: (subjectType: string) =>
			queryOptions({
				queryKey: ["data-system", "/data-subjects", "filter-options", subjectType],
				queryFn: ({ signal }) =>
					apiRequest<{ fields: SubjectFilterField[] }>("GET", "/data-subjects/filter-options", {
						query: { subjectType },
						signal,
					}),
				select: (data) => data.fields,
				enabled: Boolean(subjectType),
				// 选项值跟着档案内容变,不留缓存,每次进入清单重新取。
				gcTime: 0,
				staleTime: 0,
				refetchOnMount: "always",
			}),
	},
	subjectTypes: {
		all: {
			queryOptions: () =>
				queryOptions({
					queryKey: ["data-system", "/data-subject-types"],
					queryFn: ({ signal }) => apiRequest<{ rows: SubjectTypeSchema[] }>("GET", "/data-subject-types", { signal }),
					select: (data) => data.rows,
					// 字段定义随时会被档案编辑器改掉。这里不留缓存:每次挂载重新取,
					// 免得新建映射时还拿着改之前的字段表。
					gcTime: 0,
					staleTime: 0,
					refetchOnMount: "always",
				}),
		},
		save: {
			mutationOptions: () =>
				mutationOptions({
					mutationFn: ({ id, input }: { id?: string; input: SubjectTypeInput }) =>
						id
							? apiRequest<SubjectTypeSchema>("PUT", `/data-subject-types/${encodeURIComponent(id)}`, { body: input })
							: apiRequest<SubjectTypeSchema>("POST", "/data-subject-types", { body: input }),
				}),
		},
		extensions: {
			queryOptions: (id: string) =>
				queryOptions({
					queryKey: ["data-system", "/data-subject-types", id, "extensions"],
					queryFn: ({ signal }) =>
						apiRequest<{ rows: SubjectFieldUsage[] }>(
							"GET",
							`/data-subject-types/${encodeURIComponent(id)}/extensions`,
							{ signal },
						),
					select: (data) => data.rows,
					enabled: Boolean(id),
					// 扩展字段跟着档案值变,不留缓存。
					gcTime: 0,
					staleTime: 0,
					refetchOnMount: "always",
				}),
		},
		remove: {
			mutationOptions: () =>
				mutationOptions({
					mutationFn: (input: string | { id: string; force?: boolean; choice?: string }) => {
						const id = typeof input === "string" ? input : input.id;
						const query: Record<string, string> = {};
						if (typeof input !== "string" && input.force) {
							query.force = "true";
							if (input.choice) query.choice = input.choice;
						}
						return apiRequest("DELETE", `/data-subject-types/${encodeURIComponent(id)}`, { query });
					},
				}),
		},
	},
	deleteImpact: {
		queryOptions: (target: DataDeleteImpactTarget, ids: string[]) =>
			queryOptions({
				queryKey: ["data-system", "delete-impact", target, ids],
				queryFn: ({ signal }) =>
					apiRequest<DeleteImpact>("GET", "/data-system/delete-impacts", {
						query: { target, ids: ids.join(",") },
						signal,
					}),
				enabled: ids.length > 0,
			}),
	},
	subjectProfile: {
		queryOptions: (id: string) =>
			queryOptions({
				queryKey: ["data-system", "/data-subjects", "profile", id],
				queryFn: ({ signal }) =>
					apiRequest<SubjectProfile>("GET", `/data-subjects/${encodeURIComponent(id)}/profile`, { signal }),
				enabled: Boolean(id),
			}),
	},
	subjectGeometry: {
		queryOptions: (id: string) =>
			queryOptions({
				queryKey: ["data-system", "/data-subjects", "geometry", id],
				queryFn: ({ signal }) =>
					apiRequest<SubjectGeometry>("GET", `/data-subjects/${encodeURIComponent(id)}/geometry`, { signal }),
				enabled: Boolean(id),
			}),
	},
	subjectRelations: {
		queryOptions: (id: string) =>
			queryOptions({
				queryKey: ["data-system", "/data-subjects", "relations", id],
				queryFn: ({ signal }) =>
					apiRequest<SubjectRelations>("GET", `/data-subjects/${encodeURIComponent(id)}/relations`, { signal }),
				enabled: Boolean(id),
			}),
	},
	subjectRecords: {
		queryOptions: (id: string, page: number, pageSize = 20) =>
			queryOptions({
				queryKey: ["data-system", "/data-subjects", "records", id, page, pageSize],
				queryFn: ({ signal }) =>
					apiRequest<{ rows: SubjectRecord[]; total: number }>(
						"GET",
						`/data-subjects/${encodeURIComponent(id)}/records`,
						{ query: { page, pageSize }, signal },
					),
				enabled: Boolean(id),
			}),
	},
	rawImport: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: async ({
					sourceId,
					file,
					replace,
					onProgress,
				}: {
					sourceId: string;
					file: File;
					replace: boolean;
					onProgress?: (percent: number) => void;
				}) =>
					apiRequest<RawImportResult>("POST", "/data-raw-records/imports", {
						body: { sourceId, replace, ...(await encodeWorkbook(file)) },
						onUploadProgress: onProgress,
					}),
			}),
	},
	importPreview: {
		mutationOptions: (pipelineId: string) =>
			mutationOptions({
				mutationFn: async (file: File) =>
					apiRequest<ImportPreview>("POST", `/data-pipelines/${encodeURIComponent(pipelineId)}/import-previews`, {
						body: await encodeWorkbook(file),
					}),
			}),
	},
	confirmImport: {
		mutationOptions: (pipelineId: string) =>
			mutationOptions({
				mutationFn: async ({ file, digest }: { file: File; digest: string }) =>
					apiRequest<ImportResult>("POST", `/data-pipelines/${encodeURIComponent(pipelineId)}/imports`, {
						body: { ...(await encodeWorkbook(file)), digest },
					}),
			}),
	},
};

export type DataResource<TRow extends ResourceRow, TInput> = ReturnType<typeof dataResource<TRow, TInput>>;

export type OperatorSample = { inputs: Record<string, string>; outputs: Record<string, string>; error?: string };

/**
 * 数据算子目录:只读,来自后端 Go 注册表。
 * 没有增删改/共享/状态,所以不走通用 dataResource。
 */
export const operatorsApi = {
	list: {
		queryOptions: (query: { page: number; pageSize: number; keyword?: string }) =>
			queryOptions({
				queryKey: ["data-system", "/data-operators", "list", query],
				queryFn: ({ signal }) => apiRequest<Page<OperatorDef>>("GET", "/data-operators", { query, signal }),
			}),
		/** 取全部算子,治理编辑器用它建 ID → 算子映射。 */
		all: {
			queryOptions: () =>
				queryOptions({
					queryKey: ["data-system", "/data-operators", "all"],
					queryFn: async ({ signal }) => {
						const rows: OperatorDef[] = [];
						let total = 0;
						for (let page = 1; page === 1 || rows.length < total; page += 1) {
							const result = await apiRequest<Page<OperatorDef>>("GET", "/data-operators", {
								query: { page, pageSize: 100 },
								signal,
							});
							const next = result.rows ?? [];
							if (next.length === 0) break;
							rows.push(...next);
							total = result.total;
						}
						return rows;
					},
				}),
		},
	},
	preview: {
		mutationOptions: (id: string) =>
			mutationOptions({
				mutationFn: ({
					samples,
					params,
				}: {
					samples: Array<Record<string, string>>;
					params?: Record<string, string>;
				}) =>
					apiRequest<{ samples: OperatorSample[] }>("POST", `/data-operators/${encodeURIComponent(id)}/previews`, {
						body: { samples, params },
					}),
			}),
	},
};

/** 治理步骤走查用的一行:输入/输出都以算子槽位 Key 为键。 */
export type StepPreviewRow = {
	inputs: Record<string, string>;
	outputs: Record<string, string>;
	/** 进入本行算子链之前的原值(多算子串联时 inputs 已被中间步骤覆盖)。 */
	origin?: Record<string, string>;
	error?: string;
};

/**
 * 数据源上下文里的预览:字段样例值、治理步骤结果。
 * 样例数据来自该数据源已导入的原始数据;没导入原始数据时返回空。
 */
export const previewApi = {
	httpProbe: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (http: HTTPSource) =>
					apiRequest<HTTPProbeResult>("POST", "/data-sources/http-previews", { body: { http } }),
			}),
	},
	databaseProbe: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (database: DatabaseSource) =>
					apiRequest<DatabaseProbeResult>("POST", "/data-sources/database-previews", { body: { database } }),
			}),
	},
	fieldValues: {
		queryOptions: (sourceId: string, fieldKey: string, limit = 5) =>
			queryOptions({
				queryKey: ["data-system", "/data-sources", "field-values", sourceId, fieldKey, limit],
				queryFn: ({ signal }) =>
					apiRequest<{ values: string[] }>("GET", `/data-sources/${encodeURIComponent(sourceId)}/field-values`, {
						query: { fieldKey, limit },
						signal,
					}),
				enabled: Boolean(sourceId && fieldKey),
			}),
	},
	fieldSamples: {
		queryOptions: (sourceId: string, limit = 5) =>
			queryOptions({
				queryKey: ["data-system", "/data-sources", "field-samples", sourceId, limit],
				queryFn: ({ signal }) =>
					apiRequest<{ samples: Record<string, string[]> }>(
						"GET",
						`/data-sources/${encodeURIComponent(sourceId)}/field-samples`,
						{ query: { limit }, signal },
					),
				enabled: Boolean(sourceId),
			}),
	},
	pipelineRows: {
		queryOptions: (pipelineId: string, limit = 10) =>
			queryOptions({
				queryKey: ["data-system", "/data-pipelines", "row-previews", pipelineId, limit],
				queryFn: ({ signal }) =>
					apiRequest<{ fields: { key: string; label?: string }[]; rows: Record<string, string>[] }>(
						"GET",
						`/data-pipelines/${encodeURIComponent(pipelineId)}/row-previews`,
						{ query: { limit }, signal },
					),
				enabled: Boolean(pipelineId),
				retry: false,
			}),
	},
	schedule: {
		queryOptions: (schedule: SyncSchedule) =>
			queryOptions({
				queryKey: [
					"data-system",
					"/data-sources",
					"schedule-previews",
					schedule.mode,
					schedule.intervalSeconds ?? 0,
					schedule.cron ?? "",
				],
				queryFn: ({ signal }) =>
					apiRequest<{ times: string[] }>("POST", "/data-sources/schedule-previews", {
						body: {
							mode: schedule.mode,
							intervalSeconds: schedule.intervalSeconds ?? 0,
							cron: schedule.cron ?? "",
						},
						signal,
					}),
				enabled: schedule.mode === "interval" || schedule.mode === "cron",
				retry: false,
			}),
	},
	mapping: {
		mutationOptions: (pipelineId: string) =>
			mutationOptions({
				mutationFn: async (input: {
					targetSubjectType: string;
					mapping: DataMappingInput["mapping"];
					limit?: number;
				}) =>
					apiRequest<{
						rows: number;
						matched: number;
						created: number;
						changes: number;
						links: number;
						issueCounts: { code: string; message: string; count: number }[];
					}>("POST", `/data-pipelines/${encodeURIComponent(pipelineId)}/mapping-previews`, { body: input }),
			}),
	},
	steps: {
		mutationOptions: (sourceId: string) =>
			mutationOptions({
				mutationFn: async ({
					steps,
					target,
					first,
					limit = 5,
				}: {
					steps: GovernanceStep[];
					target: number;
					first?: number;
					limit?: number;
				}) =>
					apiRequest<{ rows: StepPreviewRow[] }>(
						"POST",
						`/data-sources/${encodeURIComponent(sourceId)}/step-previews`,
						{
							body: { steps, target, first, limit },
						},
					),
			}),
	},
};
