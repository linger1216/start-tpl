/**
 * 报表报告(BI)模块的数据访问层。
 *
 * 全部接口走 `apiRequest`(统一包络 `{code,message,data}`);列表接口返回 `{rows,total}`,
 * 分享列表 / 接收人 / 评论列表的 data 是数组本身。类型以后端 `server/api/v1/bi_*.go`
 * 与 `server/internal/model/bi/*.go` 的实际字段为准,不引入 zod。
 */
import { mutationOptions, queryOptions, type UseMutationOptions } from "@tanstack/react-query";
import { apiRequest } from "./client";

const BI_ROOT = "bi";
const PAGE_SIZE_MAX = 100;

// ─── 通用 ──────────────────────────────────────────────

export type BiCommon = {
	id: string;
	status: number;
	createdBy: string | null;
	updatedBy: string | null;
	createdAt: string | null;
	updatedAt: string | null;
};

export type BiListQuery = {
	page?: number;
	pageSize?: number;
	keyword?: string;
	status?: number;
};

export type BiScope = "all" | "owned" | "sharedByMe" | "sharedToMe";

export type BiScopedListQuery = BiListQuery & {
	scope?: BiScope;
};

export type BiPage<T> = {
	rows: T[];
	total: number;
};

export type RemovedResult = {
	removed: number;
};

export type UserBrief = {
	id: string;
	name: string;
	email: string;
};

// ─── 数据源 ────────────────────────────────────────────

export type ExternalDataSourceType = "mysql" | "postgresql";

export type DataSourceType = ExternalDataSourceType | "internal_raw" | "internal_subject";

export type DataSourceConnection = {
	host: string;
	port: number;
	database: string;
	username: string;
	password: string;
};

export type DataSourceRow = BiCommon & {
	name: string;
	sourceType: DataSourceType;
	refId: string;
	refName: string;
	connection: DataSourceConnection;
	share: number;
	createdByName: string;
	canManage: boolean;
};

export type DataSourceInput = {
	name: string;
	sourceType: ExternalDataSourceType;
	connection: DataSourceConnection;
	share: number;
	status?: number;
};

export type DataSourceUpdateInput = {
	name: string;
	sourceType: DataSourceType;
	connection?: DataSourceConnection;
	share: number;
	status?: number;
};

export type ProbeInput = {
	id?: string;
	sourceType: DataSourceType;
	connection: DataSourceConnection;
};

export type ProbeResult = {
	ok: boolean;
	message: string;
	elapsedMs: number;
};

export type ColumnInfo = {
	name: string;
	type: string;
	comment: string;
	isPrimaryKey: boolean;
};

export type TableInfo = {
	name: string;
	comment: string;
	columns: ColumnInfo[];
};

export type SchemaResult = {
	tables: TableInfo[];
};

export type FieldValueItem = {
	value: string;
	count: number;
};

export type FieldValuesResult = {
	values: FieldValueItem[];
	truncated: boolean;
};

export type FieldValuesInput = {
	id: string;
	tableName: string;
	field: string;
	limit?: number;
};

export type ImportableDatabaseSource = {
	sourceId: string;
	name: string;
	engine: string;
	host: string;
	port: number;
	database: string;
	username: string;
	share: number;
	imported: boolean;
};

export type ImportableRawSource = {
	sourceId: string;
	name: string;
	sourceType: string;
	fieldCount: number;
	rowCount: number;
	imported: boolean;
};

export type ImportableSubject = {
	code: string;
	name: string;
	fieldCount: number;
	rowCount: number;
	imported: boolean;
};

export type ImportableDataSources = {
	databases: ImportableDatabaseSource[];
	rawSources: ImportableRawSource[];
	subjects: ImportableSubject[];
};

export type ImportDataSourceKind = "database" | "raw" | "subject";

export type ImportDataSourceItem = {
	kind: ImportDataSourceKind;
	refId: string;
};

export type ImportDataSourceSkipped = {
	refId: string;
	reason: string;
};

export type ImportDataSourcesResult = {
	rows: DataSourceRow[];
	skipped: ImportDataSourceSkipped[];
};

// ─── 分组映射 ──────────────────────────────────────────

export type GroupMappingRule = {
	source: string;
	target: string;
};

export type GroupMappingRow = BiCommon & {
	name: string;
	config: GroupMappingRule[];
	share: number;
	createdByName: string;
	canManage: boolean;
};

export type GroupMappingInput = {
	name: string;
	config: GroupMappingRule[];
	share: number;
	status?: number;
};

// ─── 筛选条件 / 条件树 ─────────────────────────────────

export type FilterLogic = "AND" | "OR";

export type JoinType = "INNER JOIN" | "LEFT JOIN" | "RIGHT JOIN";

export type FilterJoin = {
	type: JoinType | string;
	table: string;
	alias: string;
	on: string;
};

export type ConditionOperator =
	| "="
	| "!="
	| ">="
	| "<="
	| "IN"
	| "NOT IN"
	| "IS NULL"
	| "IS NOT NULL"
	| "LIKE"
	| "BETWEEN";

export type ConditionLeaf = {
	field: string;
	operator: ConditionOperator;
	value?: unknown;
};

export type ConditionGroup = {
	logic: FilterLogic;
	items: ConditionNode[];
};

export type ConditionNode = ConditionGroup | ConditionLeaf;

/** 条件组带 `items`(或没有 operator),叶子必带 `operator`。 */
export function isConditionGroup(node: ConditionNode): node is ConditionGroup {
	return !("operator" in node);
}

export type FilterConfig = {
	dataSourceId: string;
	mainTableName: string;
	joins: FilterJoin[];
	conditions?: ConditionNode;
};

export type FilterRow = BiCommon & {
	name: string;
	description: string;
	config: FilterConfig;
	share: number;
	createdByName: string;
	canManage: boolean;
};

export type FilterInput = {
	name: string;
	description: string;
	config: FilterConfig;
	share: number;
	status?: number;
};

// ─── 指标 ──────────────────────────────────────────────

export type AggregationType = "SUM" | "AVG" | "COUNT" | "MAX" | "MIN";

export type MetricGroup = {
	field: string;
	groupMappingId: string;
	forceFill: boolean;
};

export type Aggregation = {
	type: AggregationType;
	field?: string;
};

export type TotalVariant = "current" | "ly" | "lp" | "yoy" | "mom" | "share";

export type TotalStrategy = AggregationType | "NONE";

export type TotalConfig = {
	variant: TotalVariant;
	strategy: TotalStrategy;
};

export type TimeRange = {
	startTime: string;
	endTime: string;
};

export type MetricFilter = {
	joins: FilterJoin[];
	conditions?: ConditionNode;
};

export type MetricConfig = {
	dataSourceId: string;
	mainTableName: string;
	searchTimeField: string;
	groups: MetricGroup[];
	aggregation: Aggregation[];
	filter: MetricFilter;
	total?: TotalConfig[];
	defaultTimeRange?: TimeRange;
};

export type MetricRow = BiCommon & {
	name: string;
	description: string;
	config: MetricConfig;
	share: number;
	createdByName: string;
	canManage: boolean;
};

export type MetricInput = {
	name: string;
	description: string;
	config: MetricConfig;
	share: number;
	status?: number;
};

export type PreviewQueryInput = {
	timeRange?: TimeRange;
	page?: number;
	pageSize?: number;
	groupValue?: string;
};

export type MetricPreviewInput = PreviewQueryInput & {
	config: MetricConfig;
};

export type PreviewRow = {
	group: string;
	current: number | null;
	ly: number | null;
	lp: number | null;
	yoy: number | null;
	mom: number | null;
	share: number | null;
};

export type PreviewMeta = {
	startTime: string;
	endTime: string;
};

export type PreviewResult = {
	rows: PreviewRow[];
	total: PreviewRow;
	columns: string[];
	meta: PreviewMeta;
};

// ─── 报表 ──────────────────────────────────────────────

export type SheetColumnFormat = {
	prefix?: string;
	suffix?: string;
};

export type SheetColumnConfig = {
	id: string;
	label: string;
	mode?: string;
	data?: unknown;
	children?: SheetColumnConfig[];
	format?: SheetColumnFormat;
	searchTime?: TimeRange;
	appearance?: Record<string, unknown>;
	sort?: string;
};

export type SheetTotalConfig = {
	enabled: boolean;
	strategies?: Record<string, string>;
};

export type SheetConfig = {
	columns: SheetColumnConfig[];
	total: SheetTotalConfig;
	appearance?: Record<string, unknown>;
};

export type SheetRow = BiCommon & {
	name: string;
	description: string;
	config: SheetConfig;
	share: number;
	createdByName: string;
	canManage: boolean;
};

export type SheetInput = {
	name: string;
	description: string;
	config: SheetConfig;
	share: number;
	status?: number;
};

export type SheetPreviewColumn = {
	columnId: string;
	metricId: string;
	timeRange?: TimeRange;
};

export type SheetPreviewInput = {
	columns: SheetPreviewColumn[];
	total?: SheetTotalConfig;
};

export type SheetPreviewResult = {
	rows: Record<string, PreviewRow[]>;
	totals: Record<string, PreviewRow>;
};

export type SheetCompatResult = {
	ok: boolean;
	reason?: string;
	warnings?: string[];
};

// ─── 报告 ──────────────────────────────────────────────

export type ReportCanvas = "grid" | "white" | "dot" | "transparent";

export type ReportComponentType = "title" | "text" | "line" | "bar" | "pie" | "digit" | "sheet";

export type ReportComponent = {
	id: string;
	type: ReportComponentType | string;
	x: number;
	y: number;
	w: number;
	h: number;
	metricId?: string;
	variants?: string[];
	fixedTimeRange?: TimeRange;
	appearance?: Record<string, unknown>;
	[key: string]: unknown;
};

export type ReportConfig = {
	components: ReportComponent[];
	canvas: ReportCanvas | string;
	width: number;
	height: number;
};

export type ReportRow = BiCommon & {
	name: string;
	description: string;
	config: ReportConfig;
	share: number;
	createdByName: string;
	canManage: boolean;
};

export type ReportInput = {
	name: string;
	description: string;
	config: ReportConfig;
	share: number;
	status?: number;
};

// ─── 分享 ──────────────────────────────────────────────

export type ShareTargetType = "METRIC" | "SHEET" | "REPORT";

export type SharePermission = "ALLOW" | "DENY";

export type ShareRow = {
	id: string;
	targetType: ShareTargetType | string;
	targetId: string;
	targetName: string;
	toUser: UserBrief | null;
	fromUser: UserBrief | null;
	permission: SharePermission | string;
	parentShareId: string | null;
	childCount: number;
	createdAt: string | null;
};

export type ShareGrantee = {
	shareId: string;
	userId: string;
	userName: string;
	userEmail: string;
	permission: SharePermission | string;
	createdAt: string | null;
};

export type CreateShareInput = {
	targetType: ShareTargetType;
	targetId: string;
	toUserIds: string[];
	permission: SharePermission;
	parentShareId?: string;
};

export type RevokeShareGrantInput = {
	targetType: ShareTargetType;
	targetId: string;
	toUserId: string;
};

// ─── 评论 ──────────────────────────────────────────────

export type CommentMention = {
	id: string;
	user: UserBrief;
};

export type CommentItem = {
	id: string;
	targetType: ShareTargetType | string;
	targetId: string;
	userId: string;
	content: string;
	parentId: string | null;
	createdAt: string | null;
	updatedAt: string | null;
	user: UserBrief;
	mentions: CommentMention[];
	replies: CommentItem[];
};

export type CreateCommentInput = {
	targetType: ShareTargetType;
	targetId: string;
	content: string;
	parentId?: string;
	mentions?: string[];
};

// ─── 请求封装 ──────────────────────────────────────────

const biQuery = <T>(
	queryKey: readonly unknown[],
	queryFn: (signal: AbortSignal) => Promise<T>,
	options?: { enabled?: boolean },
) =>
	queryOptions({
		queryKey,
		queryFn: ({ signal }) => queryFn(signal),
		...options,
	});

const biMutation =
	<TInput, TResult>(mutationFn: (input: TInput) => Promise<TResult>) =>
	(options?: Omit<UseMutationOptions<TResult, Error, TInput>, "mutationFn">) =>
		mutationOptions<TResult, Error, TInput>({ mutationFn, ...options });

const biPathFilter = (resource: string) => () => ({ queryKey: [BI_ROOT, resource] });

type AllRowsQuery = Omit<BiScopedListQuery, "page" | "pageSize">;

async function fetchAllBiRows<T>(path: string, query: AllRowsQuery, signal?: AbortSignal): Promise<T[]> {
	const rows: T[] = [];
	let total = 0;
	for (let page = 1; page === 1 || rows.length < total; page += 1) {
		const result = await apiRequest<BiPage<T>>("GET", path, {
			query: { ...query, page, pageSize: PAGE_SIZE_MAX },
			signal,
		});
		const next = result.rows ?? [];
		if (next.length === 0) break;
		rows.push(...next);
		total = result.total;
	}
	return rows;
}

function biResource<TRow extends BiCommon, TInput, TUpdate = TInput>(resource: string, path: string) {
	const key = [BI_ROOT, resource] as const;
	return {
		pathFilter: biPathFilter(resource),
		list: {
			queryOptions: (query: BiScopedListQuery = {}) =>
				biQuery<BiPage<TRow>>([...key, "list", query], (signal) =>
					apiRequest<BiPage<TRow>>("GET", path, { query, signal }),
				),
		},
		all: {
			queryOptions: (query: AllRowsQuery = {}) =>
				biQuery<TRow[]>([...key, "all", query], (signal) => fetchAllBiRows<TRow>(path, query, signal)),
		},
		detail: {
			queryOptions: (id: string) =>
				biQuery<TRow>(
					[...key, "detail", id],
					(signal) => apiRequest<TRow>("GET", `${path}/${encodeURIComponent(id)}`, { signal }),
					{ enabled: Boolean(id) },
				),
		},
		create: {
			mutationOptions: biMutation((input: TInput) => apiRequest<TRow>("POST", path, { body: input })),
		},
		update: {
			mutationOptions: biMutation((input: { id: string; input: TUpdate }) =>
				apiRequest<TRow>("PUT", `${path}/${encodeURIComponent(input.id)}`, { body: input.input }),
			),
		},
		remove: {
			mutationOptions: biMutation((input: { id: string }) =>
				apiRequest<RemovedResult>("DELETE", `${path}/${encodeURIComponent(input.id)}`),
			),
		},
	};
}

// ─── 对外对象 ──────────────────────────────────────────

const dataSourceResource = biResource<DataSourceRow, DataSourceInput, DataSourceUpdateInput>(
	"data-sources",
	"/bi/data-sources",
);
const groupMappingResource = biResource<GroupMappingRow, GroupMappingInput>("group-mappings", "/bi/group-mappings");
const filterResource = biResource<FilterRow, FilterInput>("filters", "/bi/filters");
const metricResource = biResource<MetricRow, MetricInput>("metrics", "/bi/metrics");
const sheetResource = biResource<SheetRow, SheetInput>("sheets", "/bi/sheets");
const reportResource = biResource<ReportRow, ReportInput>("reports", "/bi/reports");

export const biApi = {
	pathFilter: () => ({ queryKey: [BI_ROOT] }),

	dataSources: {
		...dataSourceResource,
		importable: {
			queryOptions: () =>
				biQuery<ImportableDataSources>([BI_ROOT, "data-sources", "importable"], (signal) =>
					apiRequest<ImportableDataSources>("GET", "/bi/data-sources/importable", { signal }),
				),
		},
		import: {
			mutationOptions: biMutation((input: { items: ImportDataSourceItem[] }) =>
				apiRequest<ImportDataSourcesResult>("POST", "/bi/data-sources/import", { body: input }),
			),
		},
		probe: {
			mutationOptions: biMutation((input: ProbeInput) =>
				apiRequest<ProbeResult>("POST", "/bi/data-sources/probe", { body: input }),
			),
		},
		schema: {
			queryOptions: (id: string) =>
				biQuery<SchemaResult>(
					[BI_ROOT, "data-sources", "schema", id],
					(signal) => apiRequest<SchemaResult>("GET", `/bi/data-sources/${encodeURIComponent(id)}/schema`, { signal }),
					{ enabled: Boolean(id) },
				),
		},
		fieldValues: {
			mutationOptions: biMutation((input: FieldValuesInput) =>
				apiRequest<FieldValuesResult>("POST", `/bi/data-sources/${encodeURIComponent(input.id)}/field-values`, {
					body: {
						tableName: input.tableName,
						field: input.field,
						...(input.limit !== undefined ? { limit: input.limit } : {}),
					},
				}),
			),
			queryOptions: (input: FieldValuesInput) =>
				biQuery<FieldValuesResult>([BI_ROOT, "data-sources", "field-values", input], (signal) =>
					apiRequest<FieldValuesResult>("POST", `/bi/data-sources/${encodeURIComponent(input.id)}/field-values`, {
						body: {
							tableName: input.tableName,
							field: input.field,
							...(input.limit !== undefined ? { limit: input.limit } : {}),
						},
						signal,
					}),
				),
		},
	},

	groupMappings: groupMappingResource,

	filters: filterResource,

	metrics: {
		...metricResource,
		preview: {
			mutationOptions: biMutation((input: MetricPreviewInput) =>
				apiRequest<PreviewResult>("POST", "/bi/metrics/preview", { body: input }),
			),
		},
		query: {
			mutationOptions: biMutation((input: { id: string; query?: PreviewQueryInput }) =>
				apiRequest<PreviewResult>("POST", `/bi/metrics/${encodeURIComponent(input.id)}/query`, {
					body: input.query ?? {},
				}),
			),
			// 报告组件按 metricId + 时间范围渲染,与 mutation 同接口,按 queryKey 缓存复用
			queryOptions: (input: { id: string; query?: PreviewQueryInput }) =>
				biQuery<PreviewResult>(
					[BI_ROOT, "metrics", "query", input],
					(signal) =>
						apiRequest<PreviewResult>("POST", `/bi/metrics/${encodeURIComponent(input.id)}/query`, {
							body: input.query ?? {},
							signal,
						}),
					{ enabled: Boolean(input.id) },
				),
		},
	},

	sheets: {
		...sheetResource,
		preview: {
			mutationOptions: biMutation((input: SheetPreviewInput) =>
				apiRequest<SheetPreviewResult>("POST", "/bi/sheets/preview", { body: input }),
			),
			queryOptions: (input: SheetPreviewInput) =>
				biQuery<SheetPreviewResult>([BI_ROOT, "sheets", "preview", input], (signal) =>
					apiRequest<SheetPreviewResult>("POST", "/bi/sheets/preview", { body: input, signal }),
				),
		},
		compat: {
			queryOptions: (input: { id: string; newMetricId?: string }) =>
				biQuery<SheetCompatResult>(
					[BI_ROOT, "sheets", "compat", input],
					(signal) =>
						apiRequest<SheetCompatResult>("GET", `/bi/sheets/${encodeURIComponent(input.id)}/compat`, {
							query: { newMetricId: input.newMetricId },
							signal,
						}),
					{ enabled: Boolean(input.id) },
				),
		},
	},

	reports: {
		...reportResource,
		clone: {
			mutationOptions: biMutation((input: { id: string }) =>
				apiRequest<ReportRow>("POST", `/bi/reports/${encodeURIComponent(input.id)}/clone`),
			),
		},
	},

	shares: {
		pathFilter: biPathFilter("shares"),
		// 分享列表的 data 是数组本身(不是 {rows,total})
		list: {
			queryOptions: (input: { direction?: "from" | "to" } = {}) =>
				biQuery<ShareRow[]>([BI_ROOT, "shares", "list", input], (signal) =>
					apiRequest<ShareRow[]>("GET", "/bi/shares", { query: input, signal }),
				),
		},
		grantees: {
			queryOptions: (input: { targetType: ShareTargetType; targetId: string }) =>
				biQuery<ShareGrantee[]>(
					[BI_ROOT, "shares", "grantees", input],
					(signal) => apiRequest<ShareGrantee[]>("GET", "/bi/shares/grantees", { query: input, signal }),
					{ enabled: Boolean(input.targetId) },
				),
		},
		create: {
			mutationOptions: biMutation((input: CreateShareInput) =>
				apiRequest<ShareRow[]>("POST", "/bi/shares", { body: input }),
			),
		},
		remove: {
			mutationOptions: biMutation((input: { id: string }) =>
				apiRequest<RemovedResult>("DELETE", `/bi/shares/${encodeURIComponent(input.id)}`),
			),
		},
		revokeGrant: {
			mutationOptions: biMutation((input: RevokeShareGrantInput) =>
				apiRequest<RemovedResult>("POST", "/bi/shares/revoke-grant", { body: input }),
			),
		},
	},

	comments: {
		pathFilter: biPathFilter("comments"),
		// 评论列表的 data 是根评论数组(含 replies)
		list: {
			queryOptions: (input: { targetType: ShareTargetType; targetId: string }) =>
				biQuery<CommentItem[]>(
					[BI_ROOT, "comments", "list", input],
					(signal) => apiRequest<CommentItem[]>("GET", "/bi/comments", { query: input, signal }),
					{ enabled: Boolean(input.targetId) },
				),
		},
		create: {
			mutationOptions: biMutation((input: CreateCommentInput) =>
				apiRequest<CommentItem>("POST", "/bi/comments", { body: input }),
			),
		},
		remove: {
			mutationOptions: biMutation((input: { id: string }) =>
				apiRequest<RemovedResult>("DELETE", `/bi/comments/${encodeURIComponent(input.id)}`),
			),
		},
	},
};

export type BiApi = typeof biApi;
