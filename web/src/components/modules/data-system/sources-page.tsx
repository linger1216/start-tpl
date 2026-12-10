import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Database, FileSpreadsheet, MoreHorizontal, Play, Plug, Upload } from "lucide-react";
import { lazy, Suspense, useEffect, useState, useSyncExternalStore } from "react";
import { toast } from "sonner";
import type { ExcelHeaderResult } from "#/components/modules/shared/excel-header-import-dialog";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Tag } from "#/components/ui/tag";
import {
	type DatabaseProbeResult,
	type DatabaseSource,
	type DataSource,
	type DataSourceInput,
	dataApi,
	type HTTPProbeResult,
	type HTTPSource,
	previewApi,
	type SourceField,
	type SourceType,
	type SyncSchedule,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { pinyinKey } from "#/lib/pinyin-key";
import { formatLocalMinute } from "#/lib/time";
import {
	ConfigBasics,
	DataEditorDialog,
	RuleGrid,
	type RuleRow,
	requiredText,
	ruleRow,
	uniqueText,
} from "./editor-kit";
import { type DataEditorProps, DataResourcePage } from "./resource-page";
import { SourceSyncDialog } from "./source-sync";
import { syncRunSummary, TRIGGER_LABELS } from "./sync-run-list";

const ExcelHeaderImportDialog = lazy(() =>
	import("#/components/modules/shared/excel-header-import-dialog").then((module) => ({
		default: module.ExcelHeaderImportDialog,
	})),
);

/** 编辑中的有效列:比后端的 SourceField 多一个「业务键是否被手改过」,决定要不要继续自动生成。 */
type SourceFieldDraft = SourceField & { keyEdited: boolean };

const emptyField = (): SourceFieldDraft => ({ key: "", label: "", keyEdited: false });

const SOURCE_TYPES: Array<{ value: SourceType; label: string; hint: string; Icon: typeof Database }> = [
	{ value: "excel", label: "Excel 工作表", hint: "手工上传工作簿导入", Icon: FileSpreadsheet },
	{ value: "http", label: "接口", hint: "从 HTTP 接口拉取 JSON", Icon: Plug },
	{ value: "database", label: "数据库表", hint: "直接读业务库的一张表", Icon: Database },
];

/** 有效列的表头列名随对接方式变:同一个 `label` 字段在三种源里含义不同。 */
/** 由上传文件名推一个数据源名称:去掉扩展名,没有「台账」后缀就补上。 */
function sourceNameFromFile(fileName: string): string {
	const base = fileName.replace(/\.[^.]+$/, "").trim();
	if (!base) return "";
	return base.endsWith("台账") ? base : `${base}台账`;
}

const HEADER_LABELS: Record<SourceType, string> = {
	excel: "Excel 表头",
	http: "JSON 字段",
	database: "列名",
};

const TIME_FORMAT_LABELS = {
	datetime: "日期时间",
	unix: "秒级时间戳",
	unix_ms: "毫秒时间戳",
} as const;

const emptyHTTP = (): HTTPSource => ({
	method: "GET",
	url: "",
	rowsPath: "",
	timeoutSeconds: 30,
	pageStart: 1,
	pageSize: 200,
	maxPages: 50,
	timeFormat: "datetime",
});

/** 窗口时间示例:按当前配置的时间格式给出可用值,方便直接打开链接看返回。 */
function previewTime(millis: number, format: HTTPSource["timeFormat"]): string {
	const date = new Date(millis);
	if (format === "unix") return String(Math.floor(millis / 1000));
	if (format === "unix_ms") return String(millis);
	const pad = (value: number) => String(value).padStart(2, "0");
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

/** 按当前配置拼一个请求示例:覆盖地址里原有的同名参数。 */
function httpRequestPreview(http: HTTPSource): string {
	const base = http.url.trim();
	if (!base) return "";
	let parsed: URL;
	try {
		parsed = new URL(base);
	} catch {
		return base;
	}
	const pageParam = http.pageParam?.trim();
	const sizeParam = http.pageSizeParam?.trim();
	const startParam = http.startTimeParam?.trim();
	const endParam = http.endTimeParam?.trim();
	const replaced = new Set([pageParam, sizeParam, startParam, endParam].filter(Boolean));
	const pairs: string[] = [];
	for (const [key, value] of new URLSearchParams(parsed.search)) {
		if (!replaced.has(key)) pairs.push(`${key}=${value}`);
	}
	if (pageParam) {
		pairs.push(`${pageParam}=${http.pageStart && http.pageStart > 0 ? http.pageStart : 1}`);
		if (sizeParam) pairs.push(`${sizeParam}=${http.pageSize || 200}`);
	}
	const windowMinutes = http.windowMinutes ?? 0;
	if (windowMinutes > 0) {
		const end = Date.now();
		const start = end - windowMinutes * 60_000;
		if (startParam) pairs.push(`${startParam}=${previewTime(start, http.timeFormat)}`);
		if (endParam) pairs.push(`${endParam}=${previewTime(end, http.timeFormat)}`);
	}
	return `${parsed.origin}${parsed.pathname}${pairs.length ? `?${pairs.join("&")}` : ""}`;
}

/** 去掉地址里的几个查询参数;解析失败就原样返回。 */
function stripURLParams(raw: string, keys: string[]): string {
	if (!keys.length) return raw;
	try {
		const parsed = new URL(raw.trim());
		for (const key of keys) parsed.searchParams.delete(key);
		return parsed.toString();
	} catch {
		return raw;
	}
}

/** 从粘进来的地址里认参数名与示例值:先认每页条数,否则 pageSize 会被当成 page。 */
function detectURLParams(raw: string) {
	const hints = { pageParam: "", pageSizeParam: "", startTimeParam: "", endTimeParam: "", pageStart: 0, pageSize: 0 };
	let parsed: URL;
	try {
		parsed = new URL(raw.trim());
	} catch {
		return hints;
	}
	const sizeNames = new Set(["size", "pagesize", "page_size", "per_page", "perpage", "limit", "count"]);
	const pageNames = new Set(["page", "pagenum", "page_no", "pageno", "pageindex", "current", "curpage", "currentpage"]);
	for (const [key, value] of parsed.searchParams) {
		const lower = key.toLowerCase();
		const hasTimeWord = /time|date|stamp/.test(lower);
		if (!hints.pageSizeParam && sizeNames.has(lower)) {
			hints.pageSizeParam = key;
			const size = Number(value);
			if (Number.isFinite(size) && size > 0) hints.pageSize = size;
			continue;
		}
		if (!hints.pageParam && (pageNames.has(lower) || lower.includes("page"))) {
			hints.pageParam = key;
			const start = Number(value);
			if (Number.isFinite(start) && start >= 0) hints.pageStart = start;
			continue;
		}
		if (
			!hints.startTimeParam &&
			(["start", "begin", "from", "st"].includes(lower) || (hasTimeWord && /start|begin|from/.test(lower)))
		) {
			hints.startTimeParam = key;
			continue;
		}
		if (
			!hints.endTimeParam &&
			(["end", "finish", "to", "et"].includes(lower) || (hasTimeWord && /end|finish|to/.test(lower)))
		) {
			hints.endTimeParam = key;
		}
	}
	return hints;
}

/** 连接串预览:密码永远只是 ***,不把已保存的口令回显出来。 */
function databaseURL(database: DatabaseSource): string {
	if (!database.host.trim()) return "";
	const user = database.user.trim() ? `${encodeURIComponent(database.user.trim())}:***@` : "";
	return `mysql://${user}${database.host.trim()}:${database.port || 3306}/${database.name.trim()}`;
}

/** 连接测试结果:状态 + 表里的列。 */
function DatabaseProbePanel({ result }: { result: DatabaseProbeResult }) {
	return (
		<div className="mt-1 space-y-2 rounded-md border border-border bg-muted/40 p-2">
			<div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
				<span className={result.error ? "font-medium text-destructive" : "font-medium"}>
					{result.error ?? `连接成功 · ${result.elapsedMs} ms · ${result.columns.length} 列`}
				</span>
				{result.table ? <span className="text-muted-foreground">表 {result.table}</span> : null}
			</div>
			{result.columns.length ? (
				<div className="flex flex-wrap gap-1">
					{result.columns.map((column) => (
						<Tag key={column} variant="outline" className="font-mono text-xs">
							{column}
						</Tag>
					))}
				</div>
			) : null}
		</div>
	);
}

/** SQL 预览:与后台库表取数同一套拼法,方便核对表、列、窗口与排序。 */
function databaseSQL(database: DatabaseSource, fields: RuleRow<SourceFieldDraft>[]): string {
	const table = database.table.trim();
	if (!table) return "";
	const quote = (name: string) => `\`${name.replaceAll("`", "``")}\``;
	const keys = fields.map(({ data }) => data.key.trim()).filter(Boolean);
	const windowColumn = database.windowColumn?.trim() ?? "";
	const keyColumn = database.keyColumn?.trim() ?? "";
	const windowed = (database.windowMinutes ?? 0) > 0;
	const columns = [...keys];
	for (const column of windowed ? [windowColumn, keyColumn] : []) {
		if (column && !columns.includes(column)) columns.push(column);
	}
	const lines = [`SELECT ${(columns.length ? columns : ["*"]).map(quote).join(", ")}`, `FROM ${quote(table)}`];
	const conditions: string[] = [];
	for (const condition of database.conditions ?? []) {
		const column = condition.column.trim();
		if (!column) continue;
		if (condition.operator === "is_null" || condition.operator === "is_not_null") {
			conditions.push(`${quote(column)} ${condition.operator === "is_null" ? "IS NULL" : "IS NOT NULL"}`);
			continue;
		}
		const value = condition.value?.trim() ?? "";
		if (condition.operator === "in" || condition.operator === "not_in") {
			const list = value
				.split(/[,\n]/)
				.map((item) => item.trim())
				.filter(Boolean)
				.map((item) => `'${item}'`);
			if (list.length) {
				conditions.push(`${quote(column)} ${condition.operator === "in" ? "IN" : "NOT IN"} (${list.join(", ")})`);
			}
			continue;
		}
		if (value) conditions.push(`${quote(column)} ${condition.operator} '${value}'`);
	}
	if (windowed && windowColumn) {
		const end = Date.now();
		const start = end - (database.windowMinutes ?? 0) * 60_000;
		conditions.push(
			`${quote(windowColumn)} >= '${previewTime(start, "datetime")}' AND ${quote(windowColumn)} < '${previewTime(end, "datetime")}'`,
		);
	}
	if (conditions.length) lines.push(`WHERE ${conditions.join(" AND ")}`);
	const order = database.orderBy?.trim() || (windowed ? `${quote(windowColumn)} asc` : quote(keyColumn));
	if (order) lines.push(`ORDER BY ${order}`);
	lines.push("LIMIT 2000 OFFSET 0");
	return lines.join("\n");
}

/** 试调结果:一行状态 + 字段名 + 对方响应原文。 */
function HTTPProbePanel({ result }: { result: HTTPProbeResult }) {
	return (
		<div className="mt-1 space-y-2 rounded-md border border-border bg-muted/40 p-2">
			<div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
				<span className={result.error ? "font-medium text-destructive" : "font-medium"}>
					{result.error ?? `HTTP ${result.status} · ${result.elapsedMs} ms · 取到 ${result.rowCount} 行`}
				</span>
				{result.rowsPath ? <span className="text-muted-foreground">数据路径 {result.rowsPath}</span> : null}
			</div>
			{result.fields.length ? (
				<div className="flex flex-wrap gap-1">
					{result.fields.slice(0, 12).map((field) => (
						<Tag key={field} variant="outline" className="font-mono text-xs">
							{field}
						</Tag>
					))}
					{result.fields.length > 12 ? (
						<Tag variant="outline" className="text-xs">
							+{result.fields.length - 12}
						</Tag>
					) : null}
				</div>
			) : null}
			<pre className="max-h-48 overflow-auto whitespace-pre-wrap break-all rounded bg-background p-2 font-mono text-[11px] leading-4">
				{result.body}
			</pre>
		</div>
	);
}

const emptyDatabase = (): DatabaseSource => ({
	type: "mysql",
	host: "127.0.0.1",
	port: 3306,
	name: "",
	user: "",
	password: "",
	table: "",
	conditions: [],
	match: "and",
	orderBy: "",
	windowColumn: "",
	keyColumn: "",
	windowMinutes: 0,
});

const emptySchedule = (): SyncSchedule => ({ mode: "manual", intervalSeconds: 300 });

function SourceEditor({ initial, onSave, ...dialog }: DataEditorProps<DataSource, DataSourceInput>) {
	const [config, setConfig] = useState(() => ({
		name: initial?.name ?? "",
		share: initial?.share ?? 0,
		status: initial?.status ?? 1,
		sourceType: (initial?.sourceType ?? "excel") as SourceType,
		sheet: initial?.config.excel?.sheet ?? "",
		headerRow: initial?.config.excel?.headerRow ?? 1,
		dataStartRow: initial?.config.excel?.dataStartRow ?? 2,
		http: initial?.config.http ?? emptyHTTP(),
		database: initial?.config.database ?? emptyDatabase(),
		schedule: initial?.config.schedule ?? emptySchedule(),
	}));
	const [fields, setFields] = useState<RuleRow<SourceFieldDraft>[]>(() =>
		(initial?.config.fields ?? []).map((field) => ruleRow({ ...field, keyEdited: Boolean(field.key) })),
	);
	const [headerImportOpen, setHeaderImportOpen] = useState(false);
	/** 最近一次试调结果;只用于展示与回填,不参与保存。 */
	const [probe, setProbe] = useState<HTTPProbeResult | null>(null);
	const probeMutation = useMutation(previewApi.httpProbe.mutationOptions());
	const [dbProbe, setDbProbe] = useState<DatabaseProbeResult | null>(null);
	const databaseProbe = useMutation(previewApi.databaseProbe.mutationOptions());
	/** 调度预览要防抖:手打 Cron 表达式时别每敲一个字就发一次请求。 */
	const [scheduleDraft, setScheduleDraft] = useState(config.schedule);
	useEffect(() => {
		const timer = setTimeout(() => setScheduleDraft(config.schedule), 400);
		return () => clearTimeout(timer);
	}, [config.schedule]);
	const schedulePreview = useQuery(previewApi.schedule.queryOptions(scheduleDraft));
	/** 从 Excel 识别出的工作簿里有哪些工作表;没识别过就为空,工作表退回手填。 */
	const [sheetNames, setSheetNames] = useState<string[]>([]);
	const type = config.sourceType;
	const headerLabel = HEADER_LABELS[type];

	function saveSource() {
		const name = requiredText(config.name, "名称");
		if (type === "excel") {
			requiredText(config.sheet, "工作表名称");
			if (!Number.isInteger(config.headerRow) || config.headerRow < 1) throw new Error("表头行必须为正整数");
			if (!Number.isInteger(config.dataStartRow) || config.dataStartRow <= config.headerRow) {
				throw new Error("数据起始行要在表头行之后");
			}
		}
		if (!fields.length) throw new Error("请添加至少一列有效字段");
		// 先按行点出空值(说清是第几个字段的哪一格),再做跨行查重。
		// 空值的行号必须比查重先报 —— 空串会成片"重复",报出来只会误导。
		const sourceFields = fields.map(({ data }, index) => {
			const n = index + 1;
			if (type === "http" || type === "database") {
				// 接口属性名 / 数据库列名本身就是业务键与取数路径,不能按中文名转拼音;
				// 中文名只用于界面展示,可以留空。
				const key = data.key.trim();
				if (!key) throw new Error(`第 ${n} 个字段的${headerLabel}不能为空`);
				return { key, label: data.label.trim() || key };
			}
			if (!data.label.trim()) throw new Error(`第 ${n} 个字段的${headerLabel}不能为空`);
			// 业务键由字段名自动转拼音,界面不再让人维护它。
			const key = data.key.trim() || pinyinKey(data.label.trim());
			if (!key) throw new Error(`第 ${n} 个字段的名称无法生成业务键`);
			return { key, label: data.label.trim() };
		});
		if (type === "excel") {
			uniqueText(
				sourceFields.map(({ label }) => label),
				headerLabel,
			);
		}
		uniqueText(
			sourceFields.map(({ key }) => key),
			"字段名",
		);
		const schedule = config.schedule.mode === "manual" ? { mode: "manual" as const } : config.schedule;
		onSave({
			name,
			sourceType: type,
			status: config.status,
			share: config.share,
			config: {
				fields: sourceFields,
				schedule,
				...(type === "excel"
					? { excel: { sheet: config.sheet, headerRow: config.headerRow, dataStartRow: config.dataStartRow } }
					: {}),
				...(type === "http" ? { http: config.http } : {}),
				...(type === "database" ? { database: { ...config.database, conditions: [] } } : {}),
			},
		});
	}

	/** Excel 识别出的表头 → 有效列;与识别结果同名的手工列被替换,其余手工列保留。 */
	function applyHeaders(result: ExcelHeaderResult) {
		const headers = result.headers.map((header) => header.trim()).filter(Boolean);
		if (!headers.length) {
			toast.error("没有识别到可用表头。");
			return;
		}
		setSheetNames(result.sheets);
		const used = new Set<string>();
		const detected = headers.map((header) => {
			const base = pinyinKey(header) || "field";
			let key = base;
			let suffix = 2;
			while (used.has(key)) key = `${base}_${suffix++}`;
			used.add(key);
			return { key, label: header, keyEdited: false };
		});
		const detectedHeaders = new Set(headers);
		const kept = fields.filter((row) => !detectedHeaders.has(row.data.label.trim()));
		for (const row of kept) used.add(row.data.key);
		setFields([...detected.map(ruleRow), ...kept]);
		setConfig((current) => ({
			...current,
			// 名称留空时用「文件名 + 台账」兜底;文件名已经带「台账」就不重复加。
			name: current.name.trim() || sourceNameFromFile(result.fileName),
			sheet: result.sheet,
			headerRow: result.headerRow,
			dataStartRow: Math.max(current.dataStartRow, result.headerRow + 1),
		}));
		toast.success(
			kept.length > 0
				? `已按 Excel 表头重建 ${detected.length} 个有效列，保留 ${kept.length} 个手工列。`
				: `已按 Excel 表头生成 ${detected.length} 个有效列。`,
		);
	}

	/** 地址一粘进来就按查询串回填参数名与示例页码,不用等试调。 */
	function updateHTTPURL(value: string) {
		const hints = detectURLParams(value);
		const next: HTTPSource = { ...config.http, url: value };
		const fill = (key: "pageParam" | "pageSizeParam" | "startTimeParam" | "endTimeParam", hint: string) => {
			if (!next[key]?.trim() && hint) next[key] = hint;
		};
		fill("pageParam", hints.pageParam);
		fill("pageSizeParam", hints.pageSizeParam);
		fill("startTimeParam", hints.startTimeParam);
		fill("endTimeParam", hints.endTimeParam);
		if (hints.pageStart > 0) next.pageStart = hints.pageStart;
		if (hints.pageSize > 0) next.pageSize = hints.pageSize;
		// 示例值已经落进上面的输入框,地址里就不再保留,避免同步时把过期窗口原样发出去。
		const consumed = [hints.pageParam, hints.pageSizeParam, hints.startTimeParam, hints.endTimeParam];
		next.url = stripURLParams(value, consumed.filter(Boolean));
		setConfig({ ...config, http: next });
	}

	/** 试调一次接口:只往空字段里回填,已经填过的一律不动。 */
	async function probeHTTP() {
		try {
			const result = await probeMutation.mutateAsync(config.http);
			setProbe(result);
			const next: HTTPSource = { ...config.http };
			let filled = 0;
			const fill = (
				key:
					| "rowsPath"
					| "pageParam"
					| "pageSizeParam"
					| "startTimeParam"
					| "endTimeParam"
					| "windowColumn"
					| "keyColumn",
				value?: string,
			) => {
				if (!value || next[key]?.trim()) return;
				next[key] = value;
				filled += 1;
			};
			fill("rowsPath", result.rowsPath);
			fill("pageParam", result.pageParam);
			fill("pageSizeParam", result.pageSizeParam);
			fill("startTimeParam", result.startTimeParam);
			fill("endTimeParam", result.endTimeParam);
			fill("windowColumn", result.windowColumn);
			fill("keyColumn", result.keyColumn);
			let addedFields = 0;
			if (!fields.length && result.fields.length) {
				const used = new Set<string>();
				const detected = result.fields.map((field) => {
					let key = field;
					for (let index = 2; used.has(key); index += 1) key = `${field}_${index}`;
					used.add(key);
					return ruleRow<SourceFieldDraft>({ key, label: "", keyEdited: true });
				});
				setFields(detected);
				addedFields = detected.length;
			}
			setConfig({ ...config, http: next });
			if (result.error) {
				toast.error(result.error);
			} else {
				const parts = [`已回填 ${filled} 项参数`];
				if (addedFields) parts.push(`按返回生成 ${addedFields} 个有效列`);
				toast.success(`${parts.join("，")}。`);
			}
			if (result.rowsPath && config.http.rowsPath?.trim() && result.rowsPath !== config.http.rowsPath) {
				toast.warning(`当前数据路径取不到数据，已按返回内容推断为「${result.rowsPath}」。`);
			}
		} catch (error) {
			toast.error(toApiError(error).message);
		}
	}

	/** 测试数据库连接;通过后按列生成有效列,中文名留空时显示列名。 */
	async function probeDatabase() {
		try {
			const result = await databaseProbe.mutateAsync(config.database);
			setDbProbe(result);
			if (result.error) {
				toast.error(result.error);
				return;
			}
			let added = 0;
			if (!fields.length && result.columns.length) {
				const detected = result.columns.map((column) =>
					ruleRow<SourceFieldDraft>({ key: column, label: "", keyEdited: true }),
				);
				setFields(detected);
				added = detected.length;
			}
			toast.success(added ? `连接成功，已按列生成 ${added} 个有效列。` : "连接成功。");
		} catch (error) {
			toast.error(toApiError(error).message);
		}
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑数据源" : "新建数据源"}
			description="选一种对接方式，再配置要读取的列；字段名就是导入后显示的名字。"
			onSubmit={saveSource}
			aside={
				type === "excel" ? (
					<Suspense fallback={null}>
						<ExcelHeaderImportDialog
							open={headerImportOpen}
							onOpenChange={setHeaderImportOpen}
							title="从 Excel 识别有效列"
							description="选择工作表和表头行（扫描前 200 行），按列名生成有效列；不会导入数据行。"
							onImport={applyHeaders}
						/>
					</Suspense>
				) : null
			}
		>
			<ConfigBasics
				name={config.name}
				onName={(name) => setConfig({ ...config, name })}
				status={config.status}
				onStatus={(status) => setConfig({ ...config, status })}
				shared={config.share}
				onShared={(share) => setConfig({ ...config, share })}
			/>
			<DetailRow label="对接方式" hint={initial ? "类型创建后不能修改：原始与治理都是按读法配置的。" : undefined}>
				<div className="flex flex-wrap gap-2">
					{SOURCE_TYPES.map((item) => {
						const active = item.value === type;
						return (
							<button
								key={item.value}
								type="button"
								disabled={Boolean(initial) && !active}
								title={item.hint}
								onClick={() => setConfig({ ...config, sourceType: item.value })}
								className={`flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-sm transition-colors disabled:cursor-not-allowed disabled:opacity-40 ${
									active
										? "border-primary/45 bg-primary/5 text-foreground"
										: "border-border text-muted-foreground hover:border-border-strong"
								}`}
							>
								<item.Icon className={`size-4 ${active ? "text-primary" : ""}`} />
								{item.label}
							</button>
						);
					})}
				</div>
			</DetailRow>

			{type === "excel" ? (
				<DetailRow
					label="读取位置"
					hint={
						sheetNames.length > 0
							? "工作表是 Excel 里的页签名；表头行是列名所在行，数据从下一行开始读。"
							: "先「从 Excel 识别」可把工作表变成下拉；没识别过就手填页签名。"
					}
				>
					<div className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_5.5rem_5.5rem]">
						<Label htmlFor="data-source-sheet" className="grid gap-1 text-xs font-normal text-muted-foreground">
							工作表
							{sheetNames.length > 0 ? (
								<Select value={config.sheet} onValueChange={(value) => setConfig({ ...config, sheet: value ?? "" })}>
									<SelectTrigger id="data-source-sheet" aria-label="工作表" className="w-full min-w-0">
										<SelectValue>{config.sheet || "请选择工作表"}</SelectValue>
									</SelectTrigger>
									<SelectContent alignItemWithTrigger={false} align="start">
										{sheetNames.map((name) => (
											<SelectItem key={name} value={name}>
												{name}
											</SelectItem>
										))}
									</SelectContent>
								</Select>
							) : (
								<Input
									id="data-source-sheet"
									value={config.sheet}
									placeholder="如 房屋"
									maxLength={31}
									onChange={(event) => setConfig({ ...config, sheet: event.target.value })}
								/>
							)}
						</Label>
						<Label htmlFor="data-source-header-row" className="grid gap-1 text-xs font-normal text-muted-foreground">
							表头行
							<Input
								id="data-source-header-row"
								type="number"
								min={1}
								max={10000}
								value={config.headerRow || ""}
								onChange={(event) => setConfig({ ...config, headerRow: Number(event.target.value) })}
							/>
						</Label>
						<Label htmlFor="data-source-data-row" className="grid gap-1 text-xs font-normal text-muted-foreground">
							数据起始行
							<Input
								id="data-source-data-row"
								type="number"
								min={2}
								max={10000}
								value={config.dataStartRow || ""}
								onChange={(event) => setConfig({ ...config, dataStartRow: Number(event.target.value) })}
							/>
						</Label>
					</div>
				</DetailRow>
			) : null}

			{type === "http" ? (
				<>
					<DetailRow
						label="接口"
						hint="服务端按调度或推送触发时拉取；可以先「试调接口」，按地址与返回把能确定的参数回填。"
					>
						<div className="grid gap-2">
							<div className="grid gap-2 sm:grid-cols-[5.5rem_minmax(0,1fr)]">
								<Label htmlFor="data-source-method" className="grid gap-1 text-xs font-normal text-muted-foreground">
									方法
									<Select
										value={config.http.method}
										onValueChange={(value) =>
											setConfig({ ...config, http: { ...config.http, method: value ?? "GET" } })
										}
									>
										<SelectTrigger id="data-source-method" aria-label="方法" className="w-full min-w-0">
											<SelectValue>{config.http.method}</SelectValue>
										</SelectTrigger>
										<SelectContent alignItemWithTrigger={false} align="start">
											<SelectItem value="GET">GET</SelectItem>
											<SelectItem value="POST">POST</SelectItem>
										</SelectContent>
									</Select>
								</Label>
								<Label
									htmlFor="data-source-url"
									className="grid min-w-0 gap-1 text-xs font-normal text-muted-foreground"
								>
									地址
									<div className="flex gap-2">
										<Input
											id="data-source-url"
											className="min-w-0 flex-1"
											placeholder="https://example.com/api/rows"
											value={config.http.url}
											onChange={(event) => updateHTTPURL(event.target.value)}
										/>
										<Button
											type="button"
											variant="outline"
											size="sm"
											disabled={probeMutation.isPending}
											onClick={probeHTTP}
										>
											<Play className="size-3.5" />
											{probeMutation.isPending ? "调用中…" : "试调接口"}
										</Button>
									</div>
								</Label>
							</div>
							<div className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6rem]">
								<Label htmlFor="data-source-rows-path" className="grid gap-1 text-xs font-normal text-muted-foreground">
									数据路径
									<Input
										id="data-source-rows-path"
										placeholder="data.rows，留空表示响应本身是数组"
										value={config.http.rowsPath ?? ""}
										onChange={(event) =>
											setConfig({ ...config, http: { ...config.http, rowsPath: event.target.value } })
										}
									/>
								</Label>
								<Label htmlFor="data-source-token" className="grid gap-1 text-xs font-normal text-muted-foreground">
									访问口令
									<Input
										id="data-source-token"
										type="password"
										autoComplete="off"
										placeholder={initial?.config.http?.token ? "已保存，留空不修改" : "可选，按 Bearer 发送"}
										value={config.http.token ?? ""}
										onChange={(event) => setConfig({ ...config, http: { ...config.http, token: event.target.value } })}
									/>
								</Label>
								<Label htmlFor="data-source-timeout" className="grid gap-1 text-xs font-normal text-muted-foreground">
									超时（秒）
									<Input
										id="data-source-timeout"
										type="number"
										min={1}
										max={300}
										value={config.http.timeoutSeconds ?? 30}
										onChange={(event) =>
											setConfig({ ...config, http: { ...config.http, timeoutSeconds: Number(event.target.value) } })
										}
									/>
								</Label>
							</div>
							{httpRequestPreview(config.http) ? (
								<p className="wrap-break-word font-mono text-[11px] leading-4 text-muted-foreground">
									{config.http.method || "GET"} {httpRequestPreview(config.http)}
								</p>
							) : null}
							{probe ? <HTTPProbePanel result={probe} /> : null}
						</div>
					</DetailRow>
					<DetailRow label="分页" hint="页码参数留空表示不分页；起始页为 0 还是 1 由对方接口决定。">
						<div className="grid gap-2 sm:grid-cols-3">
							<Label htmlFor="data-source-page-param" className="grid gap-1 text-xs font-normal text-muted-foreground">
								页码参数
								<Input
									id="data-source-page-param"
									placeholder="如 page"
									value={config.http.pageParam ?? ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, pageParam: event.target.value } })
									}
								/>
							</Label>
							<Label
								htmlFor="data-source-page-size-param"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								每页条数参数
								<Input
									id="data-source-page-size-param"
									placeholder="如 pageSize"
									value={config.http.pageSizeParam ?? ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, pageSizeParam: event.target.value } })
									}
								/>
							</Label>
							<Label htmlFor="data-source-page-start" className="grid gap-1 text-xs font-normal text-muted-foreground">
								起始页码
								<Input
									id="data-source-page-start"
									type="number"
									min={0}
									value={config.http.pageStart ?? 1}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, pageStart: Number(event.target.value) } })
									}
								/>
							</Label>
							<Label htmlFor="data-source-page-size" className="grid gap-1 text-xs font-normal text-muted-foreground">
								每页条数
								<Input
									id="data-source-page-size"
									type="number"
									min={1}
									max={1000}
									value={config.http.pageSize ?? 200}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, pageSize: Number(event.target.value) } })
									}
								/>
							</Label>
							<Label htmlFor="data-source-max-pages" className="grid gap-1 text-xs font-normal text-muted-foreground">
								最多页数
								<Input
									id="data-source-max-pages"
									type="number"
									min={1}
									max={500}
									value={config.http.maxPages ?? 50}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, maxPages: Number(event.target.value) } })
									}
								/>
							</Label>
						</div>
					</DetailRow>
					<DetailRow
						label="增量同步"
						hint="配了窗口后只取最近 N 分钟；起止时间用下面的开始/结束时间参数传给对方，时间字段与唯一字段用于去重。"
					>
						<div className="grid gap-2 sm:grid-cols-3">
							<Label htmlFor="data-source-start-param" className="grid gap-1 text-xs font-normal text-muted-foreground">
								开始时间参数
								<Input
									id="data-source-start-param"
									placeholder="如 startTime"
									value={config.http.startTimeParam ?? ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, startTimeParam: event.target.value } })
									}
								/>
							</Label>
							<Label htmlFor="data-source-end-param" className="grid gap-1 text-xs font-normal text-muted-foreground">
								结束时间参数
								<Input
									id="data-source-end-param"
									placeholder="如 endTime"
									value={config.http.endTimeParam ?? ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, endTimeParam: event.target.value } })
									}
								/>
							</Label>
							<Label
								htmlFor="data-source-http-time-format"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								时间格式
								<Select
									value={config.http.timeFormat ?? "datetime"}
									onValueChange={(value) =>
										setConfig({
											...config,
											http: { ...config.http, timeFormat: value as "datetime" | "unix" | "unix_ms" },
										})
									}
								>
									<SelectTrigger id="data-source-http-time-format" aria-label="时间格式" className="w-full min-w-0">
										<SelectValue>{TIME_FORMAT_LABELS[config.http.timeFormat ?? "datetime"]}</SelectValue>
									</SelectTrigger>
									<SelectContent alignItemWithTrigger={false} align="start">
										<SelectItem value="datetime">日期时间</SelectItem>
										<SelectItem value="unix">秒级时间戳</SelectItem>
										<SelectItem value="unix_ms">毫秒时间戳</SelectItem>
									</SelectContent>
								</Select>
							</Label>
							<Label
								htmlFor="data-source-http-window-column"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								时间字段
								<Input
									id="data-source-http-window-column"
									placeholder="如 updated_at"
									value={config.http.windowColumn ?? ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, windowColumn: event.target.value } })
									}
								/>
							</Label>
							<Label
								htmlFor="data-source-http-key-column"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								唯一字段
								<Input
									id="data-source-http-key-column"
									placeholder="如 id"
									value={config.http.keyColumn ?? ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, keyColumn: event.target.value } })
									}
								/>
							</Label>
							<Label
								htmlFor="data-source-http-window-minutes"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								同步窗口（分钟）
								<Input
									id="data-source-http-window-minutes"
									type="number"
									min={0}
									max={43200}
									placeholder="0 表示全量"
									value={config.http.windowMinutes || ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, windowMinutes: Number(event.target.value) } })
									}
								/>
							</Label>
						</div>
					</DetailRow>
					<DetailRow
						label="首次同步"
						hint="只在这个源还没有原始数据时生效：按这里的时间到当前时刻取一次全量，之后按上面的窗口增量。留空则首次不带时间参数。"
					>
						<div className="grid gap-2 sm:grid-cols-3">
							<Label
								htmlFor="data-source-http-full-start"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								首次同步时间
								<Input
									id="data-source-http-full-start"
									placeholder="可选，如 2020-01-01 00:00:00"
									value={config.http.fullStart ?? ""}
									onChange={(event) =>
										setConfig({ ...config, http: { ...config.http, fullStart: event.target.value } })
									}
								/>
							</Label>
						</div>
					</DetailRow>
				</>
			) : null}

			{type === "database" ? (
				<>
					<DetailRow label="连接" hint="只读账号即可；连接信息与取数设置分开填。">
						<div className="grid gap-2">
							<div className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_5rem_minmax(0,1fr)]">
								<Label htmlFor="data-source-db-host" className="grid gap-1 text-xs font-normal text-muted-foreground">
									主机
									<Input
										id="data-source-db-host"
										value={config.database.host}
										onChange={(event) =>
											setConfig({ ...config, database: { ...config.database, host: event.target.value } })
										}
									/>
								</Label>
								<Label htmlFor="data-source-db-port" className="grid gap-1 text-xs font-normal text-muted-foreground">
									端口
									<Input
										id="data-source-db-port"
										type="number"
										min={1}
										max={65535}
										value={config.database.port || ""}
										onChange={(event) =>
											setConfig({ ...config, database: { ...config.database, port: Number(event.target.value) } })
										}
									/>
								</Label>
								<Label htmlFor="data-source-db-name" className="grid gap-1 text-xs font-normal text-muted-foreground">
									库名
									<Input
										id="data-source-db-name"
										value={config.database.name}
										onChange={(event) =>
											setConfig({ ...config, database: { ...config.database, name: event.target.value } })
										}
									/>
								</Label>
							</div>
							<div className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]">
								<Label htmlFor="data-source-db-user" className="grid gap-1 text-xs font-normal text-muted-foreground">
									用户
									<Input
										id="data-source-db-user"
										autoComplete="off"
										value={config.database.user}
										onChange={(event) =>
											setConfig({ ...config, database: { ...config.database, user: event.target.value } })
										}
									/>
								</Label>
								<Label
									htmlFor="data-source-db-password"
									className="grid gap-1 text-xs font-normal text-muted-foreground"
								>
									密码
									<Input
										id="data-source-db-password"
										type="password"
										autoComplete="off"
										placeholder={initial?.config.database?.password ? "已保存，留空不修改" : ""}
										value={config.database.password ?? ""}
										onChange={(event) =>
											setConfig({ ...config, database: { ...config.database, password: event.target.value } })
										}
									/>
								</Label>
								<div className="flex items-end">
									<Button
										type="button"
										variant="outline"
										size="sm"
										disabled={databaseProbe.isPending}
										onClick={probeDatabase}
									>
										<Plug className="size-3.5" />
										{databaseProbe.isPending ? "连接中…" : "测试连接"}
									</Button>
								</div>
							</div>
							{databaseURL(config.database) ? (
								<p className="wrap-break-word font-mono text-[11px] leading-4 text-muted-foreground">
									{databaseURL(config.database)}
								</p>
							) : null}
							{dbProbe ? <DatabaseProbePanel result={dbProbe} /> : null}
						</div>
					</DetailRow>
					<DetailRow
						label="取数"
						hint="库表源不设行数上限，按唯一列分页把表读全；配了同步窗口则首轮全量、之后只取最近一段。"
					>
						<div className="grid gap-2 sm:grid-cols-3">
							<Label htmlFor="data-source-db-table" className="grid gap-1 text-xs font-normal text-muted-foreground">
								表名
								<Input
									id="data-source-db-table"
									value={config.database.table}
									onChange={(event) =>
										setConfig({ ...config, database: { ...config.database, table: event.target.value } })
									}
								/>
							</Label>
							<Label htmlFor="data-source-db-order" className="grid gap-1 text-xs font-normal text-muted-foreground">
								排序
								<Input
									id="data-source-db-order"
									placeholder="如 updated_at desc"
									value={config.database.orderBy ?? ""}
									onChange={(event) =>
										setConfig({ ...config, database: { ...config.database, orderBy: event.target.value } })
									}
								/>
							</Label>
							<Label
								htmlFor="data-source-db-window-column"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								时间列
								<Input
									id="data-source-db-window-column"
									placeholder="如 updated_at"
									value={config.database.windowColumn ?? ""}
									onChange={(event) =>
										setConfig({ ...config, database: { ...config.database, windowColumn: event.target.value } })
									}
								/>
							</Label>
							<Label
								htmlFor="data-source-db-key-column"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								唯一列
								<Input
									id="data-source-db-key-column"
									placeholder="如 id"
									value={config.database.keyColumn ?? ""}
									onChange={(event) =>
										setConfig({ ...config, database: { ...config.database, keyColumn: event.target.value } })
									}
								/>
							</Label>
							<Label
								htmlFor="data-source-db-window-minutes"
								className="grid gap-1 text-xs font-normal text-muted-foreground"
							>
								同步窗口（分钟）
								<Input
									id="data-source-db-window-minutes"
									type="number"
									min={0}
									max={43200}
									placeholder="0 表示全量"
									value={config.database.windowMinutes || ""}
									onChange={(event) =>
										setConfig({
											...config,
											database: { ...config.database, windowMinutes: Number(event.target.value) },
										})
									}
								/>
							</Label>
						</div>
						{databaseSQL(config.database, fields) ? (
							<div className="grid gap-1">
								<pre className="font-mono text-[11px] leading-4 whitespace-pre-wrap break-all text-muted-foreground">
									{databaseSQL(config.database, fields)}
								</pre>
								<p className="text-xs text-muted-foreground">
									首轮全量不带窗口条件；之后每轮换成最近一段窗口。实际按每页 2000 行分页读到末尾。
								</p>
							</div>
						) : null}
					</DetailRow>
				</>
			) : null}

			<section className="grid gap-2">
				<RuleGrid
					label="有效列"
					itemLabel="字段"
					template={
						type === "excel"
							? "grid-cols-[1.5rem_minmax(0,1fr)_1.5rem]"
							: "grid-cols-[1.5rem_minmax(0,1fr)_minmax(0,1fr)_1.5rem]"
					}
					header={type === "excel" ? [headerLabel] : [headerLabel, "中文名"]}
					showIndex
					rows={fields}
					create={emptyField}
					onChange={setFields}
					extra={
						type === "excel" ? (
							<Button variant="outline" size="sm" onClick={() => setHeaderImportOpen(true)}>
								<Upload className="size-3.5" />从 Excel 识别
							</Button>
						) : undefined
					}
					render={(field, set, _id, index) => {
						const n = index + 1;
						if (type === "http" || type === "database") {
							return [
								<Input
									key="k"
									aria-label={`字段 ${n} ${headerLabel}`}
									placeholder={type === "http" ? "属性名，如 name 或 meta.floor" : "列名，如 name"}
									className="h-8 font-mono"
									value={field.key}
									onChange={(event) => set({ ...field, key: event.target.value, keyEdited: true })}
								/>,
								<Input
									key="l"
									aria-label={`字段 ${n} 中文名`}
									placeholder={field.key || "可选，如 姓名"}
									className="h-8"
									value={field.label}
									onChange={(event) => set({ ...field, label: event.target.value })}
								/>,
							];
						}
						return [
							<Input
								key="h"
								aria-label={`字段 ${n} ${headerLabel}`}
								placeholder="如 房屋编码"
								className="h-8"
								value={field.label}
								onChange={(event) => {
									const label = event.target.value;
									set({ ...field, label, ...(field.keyEdited ? {} : { key: pinyinKey(label) }) });
								}}
							/>,
						];
					}}
				/>
				<p className="text-xs text-muted-foreground">
					{type === "http"
						? "JSON 字段要照接口返回的属性名写，嵌套用点号；中文名只用于界面展示，留空就显示字段名。"
						: type === "database"
							? "列名要照数据库里的列写；中文名只用于界面展示，留空就显示列名。"
							: "字段名就是导入后显示的名字,程序里的字段键按它自动转拼音生成。"}
				</p>
			</section>

			<section className="grid gap-2">
				<h3 className="text-sm font-medium">同步</h3>
				<div className="grid gap-2 sm:grid-cols-[10rem_minmax(0,1fr)]">
					<Label htmlFor="data-source-sync-mode" className="grid gap-1.5 text-xs font-normal text-muted-foreground">
						调度
						<Select
							value={config.schedule.mode}
							onValueChange={(value) =>
								setConfig({ ...config, schedule: { ...config.schedule, mode: value as SyncSchedule["mode"] } })
							}
						>
							<SelectTrigger id="data-source-sync-mode" aria-label="调度" className="w-full min-w-0">
								<SelectValue>{SCHEDULE_LABELS[config.schedule.mode]}</SelectValue>
							</SelectTrigger>
							<SelectContent alignItemWithTrigger={false} align="start">
								<SelectItem value="manual">手动 / 推送</SelectItem>
								<SelectItem value="interval">按间隔</SelectItem>
								<SelectItem value="cron">Cron</SelectItem>
							</SelectContent>
						</Select>
					</Label>
					{config.schedule.mode === "interval" ? (
						<Label htmlFor="data-source-sync-interval" className="grid gap-1 text-xs font-normal text-muted-foreground">
							间隔（秒）
							<Input
								id="data-source-sync-interval"
								type="number"
								min={60}
								max={86400}
								value={config.schedule.intervalSeconds ?? ""}
								onChange={(event) =>
									setConfig({
										...config,
										schedule: { ...config.schedule, intervalSeconds: Number(event.target.value) },
									})
								}
							/>
						</Label>
					) : null}
					{config.schedule.mode === "cron" ? (
						<Label htmlFor="data-source-sync-cron" className="grid gap-1 text-xs font-normal text-muted-foreground">
							Cron 表达式
							<Input
								id="data-source-sync-cron"
								placeholder="如 0 */2 * * *"
								className="font-mono text-xs"
								value={config.schedule.cron ?? ""}
								onChange={(event) =>
									setConfig({ ...config, schedule: { ...config.schedule, cron: event.target.value } })
								}
							/>
						</Label>
					) : null}
				</div>
				{type !== "excel" && config.schedule.mode !== "manual" ? (
					<p className="text-xs text-muted-foreground">
						{schedulePreview.isError ? (
							<span className="text-destructive">{toApiError(schedulePreview.error).message}</span>
						) : schedulePreview.data?.times?.length ? (
							<>
								接下来 5 次：
								<span className="font-mono">{schedulePreview.data.times.join(" · ")}</span>
							</>
						) : (
							"计算运行时间…"
						)}
					</p>
				) : null}
				<p className="text-xs text-muted-foreground">
					{type === "excel"
						? "Excel 数据源由人工导入工作簿，不参与自动同步。"
						: "按调度自动拉取；也可以由外部接口推送触发，或到详情里点「立即同步」。"}
				</p>
			</section>
		</DataEditorDialog>
	);
}

const SCHEDULE_LABELS: Record<SyncSchedule["mode"], string> = {
	manual: "手动 / 推送",
	interval: "按间隔",
	cron: "Cron",
};

const TYPE_LABELS: Record<SourceType, string> = {
	excel: "Excel 工作表",
	http: "接口",
	database: "数据库表",
};

/**
 * 数据源详情(只读)。
 *
 * 结构是「**怎么读 → 读哪些列**」:上面说清读法(Excel 位置 / 接口地址 / 库表连接),
 * 下面把有效列摊成一张表 —— 业务键与来源字段**并排对照**才对得上「这一列从哪来、写进哪个
 * JSON 字段」。旧版把每列拆成两行 DetailRow(键一行、表头一行),列一多就分不清谁配谁。
 */
function SourceDetails({ record }: { record: DataSource }) {
	const fields = record.config.fields;
	const type = record.sourceType;
	const headerLabel = HEADER_LABELS[type];
	const [syncOpen, setSyncOpen] = useState(false);
	const recentRuns = useQuery({ ...dataApi.syncRuns.list.queryOptions(record.id, 1, 3) });
	const recent = recentRuns.data?.rows ?? [];
	return (
		<>
			<div>
				<DetailRow label="对接方式">
					<Tag variant="outline" className="text-xs">
						{TYPE_LABELS[type] ?? type}
					</Tag>
				</DetailRow>
				<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
				{type === "excel" ? (
					<DetailRow label="读取位置">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<Tag variant="outline" className="font-mono text-xs">
								{record.config.excel?.sheet}
							</Tag>
							<span className="text-xs text-muted-foreground">
								表头第 {record.config.excel?.headerRow} 行 · 数据从第 {record.config.excel?.dataStartRow} 行起
							</span>
						</span>
					</DetailRow>
				) : null}
				{type === "http" && record.config.http ? (
					<DetailRow label="接口">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<Tag variant="outline" className="text-xs">
								{record.config.http.method || "GET"}
							</Tag>
							<span className="wrap-break-word font-mono text-xs">{record.config.http.url}</span>
							{record.config.http.rowsPath ? (
								<span className="text-xs text-muted-foreground">数据路径 {record.config.http.rowsPath}</span>
							) : null}
						</span>
					</DetailRow>
				) : null}
				{type === "database" && record.config.database ? (
					<DetailRow label="数据库">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<span className="font-mono text-xs">
								{record.config.database.user}@{record.config.database.host}:{record.config.database.port}/
								{record.config.database.name}
							</span>
							<Tag variant="outline" className="font-mono text-xs">
								{record.config.database.table}
							</Tag>
						</span>
					</DetailRow>
				) : null}
				{type !== "excel" ? (
					<DetailRow label="增量">
						{(() => {
							const minutes =
								type === "http" ? record.config.http?.windowMinutes : record.config.database?.windowMinutes;
							if (!minutes) {
								return <span className="text-xs text-muted-foreground">全量重灌</span>;
							}
							return (
								<span className="flex flex-wrap items-center gap-x-2 text-xs">
									<Tag variant="outline" className="text-xs">
										最近 {Math.round(minutes / 60)} 小时
									</Tag>
									<span className="font-mono text-muted-foreground">
										{type === "http"
											? `${record.config.http?.windowColumn} · 唯一列 ${record.config.http?.keyColumn}`
											: `${record.config.database?.windowColumn} · 唯一列 ${record.config.database?.keyColumn}`}
									</span>
								</span>
							);
						})()}
					</DetailRow>
				) : null}
				{(() => {
					const windowMinutes =
						type === "http" ? (record.config.http?.windowMinutes ?? 0) : (record.config.database?.windowMinutes ?? 0);
					if (!windowMinutes) return null;
					const column =
						type === "http" ? (record.config.http?.windowColumn ?? "") : (record.config.database?.windowColumn ?? "");
					const key =
						type === "http" ? (record.config.http?.keyColumn ?? "") : (record.config.database?.keyColumn ?? "");
					return (
						<DetailRow label="增量同步">
							<span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
								<Tag variant="outline" className="text-xs">
									最近 {windowMinutes >= 1440 ? `${Math.round(windowMinutes / 1440)} 天` : `${windowMinutes} 分钟`}
								</Tag>
								<span className="text-muted-foreground">
									时间列 <span className="font-mono">{column}</span> · 唯一列 <span className="font-mono">{key}</span>
								</span>
							</span>
						</DetailRow>
					);
				})()}
				<SourceSetupSteps source={record} />
				<DetailRow label="同步">
					<span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
						<Tag variant="outline" className="text-xs">
							{SCHEDULE_LABELS[record.config.schedule?.mode ?? "manual"]}
						</Tag>
						<span className="text-muted-foreground">
							{record.status !== 1 ? (
								"已停用，不再定时同步"
							) : record.nextSyncAt ? (
								<span className="flex flex-wrap items-center gap-1">
									下次 {formatLocalMinute(record.nextSyncAt)}
									<SyncCountdown at={record.nextSyncAt} />
								</span>
							) : (
								"仅手动或推送触发"
							)}
						</span>
						{record.lastSyncStatus ? <SyncStatusTag status={record.lastSyncStatus} /> : null}
						{record.lastSyncedAt ? (
							<span className="text-muted-foreground">最近 {record.lastSyncedAt}</span>
						) : (
							<span className="text-muted-foreground">还没有同步过</span>
						)}
					</span>
				</DetailRow>
				{record.lastSyncError ? <DetailRow label="同步失败">{record.lastSyncError}</DetailRow> : null}
				<DetailRow label={type === "excel" ? "建档记录" : "同步记录"}>
					<div className="grid gap-1">
						<div className="flex items-center justify-between gap-2">
							<span className="text-xs text-muted-foreground">最近 {recent.length} 条</span>
							<ActionIconButton label="更多同步记录" onClick={() => setSyncOpen(true)}>
								<MoreHorizontal className="size-3.5" />
							</ActionIconButton>
						</div>
						{recent.length ? (
							<div className="flex flex-wrap items-center gap-1.5 text-xs">
								{recent.map((run) => (
									<span
										key={run.id}
										className="inline-flex max-w-full items-center gap-1 whitespace-nowrap rounded border border-border/60 px-1.5 py-0.5"
										title={`${TRIGGER_LABELS[run.triggerKind] ?? run.triggerKind} · ${syncRunSummary(run)}`}
									>
										<SyncStatusTag status={run.runStatus} />
										<span className="text-muted-foreground">
											{run.startedAt ? formatLocalMinute(run.startedAt) : "—"}
										</span>
									</span>
								))}
							</div>
						) : (
							<span className="text-xs text-muted-foreground">还没有同步记录</span>
						)}
					</div>
				</DetailRow>
			</div>
			<SourceSyncDialog
				open={syncOpen}
				sourceId={record.id}
				sourceName={record.name}
				excel={type === "excel"}
				onClose={() => setSyncOpen(false)}
			/>
			<DetailRow label={`有效列（${fields.length} ${headerLabel}）`}>
				<div className="flex flex-wrap gap-1">
					{fields.map(({ key, label }) => (
						<Tag key={key} variant="outline" className="max-w-full" title={key}>
							<span className="max-w-56 truncate">{label || key}</span>
						</Tag>
					))}
				</div>
			</DetailRow>
		</>
	);
}

/** 清单里的倒计时共用一个 1 秒时钟:每行各起一个定时器没必要。 */
let clockNow = Date.now();
let clockTimer: ReturnType<typeof setInterval> | null = null;
const clockListeners = new Set<() => void>();

function subscribeClock(listener: () => void) {
	clockListeners.add(listener);
	if (!clockTimer) {
		clockTimer = setInterval(() => {
			clockNow = Date.now();
			for (const item of clockListeners) item();
		}, 1000);
	}
	return () => {
		clockListeners.delete(listener);
		if (!clockListeners.size && clockTimer) {
			clearInterval(clockTimer);
			clockTimer = null;
		}
	};
}

function useClock(): number {
	return useSyncExternalStore(
		subscribeClock,
		() => clockNow,
		() => clockNow,
	);
}

/** 距下次同步还有多久:超过 1 小时显示时分,否则分秒。 */
function formatCountdown(millis: number): string {
	const total = Math.ceil(millis / 1000);
	const pad = (value: number) => String(value).padStart(2, "0");
	const hours = Math.floor(total / 3600);
	const minutes = Math.floor((total % 3600) / 60);
	const seconds = total % 60;
	return hours > 0 ? `${hours}:${pad(minutes)}:${pad(seconds)}` : `${pad(minutes)}:${pad(seconds)}`;
}

function SyncCountdown({ at }: { at?: string }) {
	const now = useClock();
	if (!at) return <span className="text-xs text-muted-foreground">仅手动或推送</span>;
	const target = new Date(at).getTime();
	if (!Number.isFinite(target)) return <span className="text-xs text-muted-foreground">—</span>;
	const left = target - now;
	if (left <= 0) return <span className="text-xs text-hue-teal-fg">即将同步</span>;
	return (
		<span className="font-mono text-xs tabular-nums" title={`下次 ${formatLocalMinute(at)}`}>
			{formatCountdown(left)}
		</span>
	);
}

/** 取数到建档的四个步骤:已完成绿色,未完成红色。 */
function SourceSetupSteps({ source }: { source: DataSource }) {
	const raw = useQuery(dataApi.rawRecords.list.queryOptions({ sourceId: source.id, page: 1, pageSize: 1 }));
	const pipelines = useQuery(dataApi.pipelines.list.queryOptions({ sourceId: source.id, page: 1, pageSize: 100 }));
	const mappings = useQuery(dataApi.mappings.list.queryOptions({ page: 1, pageSize: 100 }));
	const runs = useQuery(dataApi.syncRuns.list.queryOptions(source.id, 1, 1));
	const rawRows = raw.data?.total ?? 0;
	const enabledPipelines = (pipelines.data?.rows ?? []).filter((row) => row.status === 1);
	const enabledIds = new Set(enabledPipelines.map((row) => row.id));
	const enabledMappings = (mappings.data?.rows ?? []).filter(
		(row) => row.status === 1 && enabledIds.has(row.pipelineId),
	);
	const lastRun = runs.data?.rows?.[0];
	const archived = Boolean(
		lastRun && lastRun.runStatus === "success" && (lastRun.createdSubjects ?? 0) + (lastRun.updatedSubjects ?? 0) > 0,
	);
	const steps = [
		{ key: "raw", label: "原始数据", done: rawRows > 0, hint: rawRows > 0 ? `${rawRows} 行` : "没有数据" },
		{
			key: "pipeline",
			label: "数据治理",
			done: enabledPipelines.length > 0,
			hint: enabledPipelines.length > 0 ? `${enabledPipelines.length} 个启用` : "未启用",
		},
		{
			key: "mapping",
			label: "数据映射",
			done: enabledMappings.length > 0,
			hint: enabledMappings.length > 0 ? `${enabledMappings.length} 个启用` : "未启用",
		},
		{
			key: "subject",
			label: "主体档案",
			done: archived,
			hint: archived ? "最近一次已写入" : "还没有写入",
		},
	];
	return (
		<DetailRow label="流程">
			<ol className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
				{steps.map((step, index) => (
					<li key={step.key} className="flex items-center gap-2">
						<span
							className={`rounded-full px-2 py-0.5 ${
								step.done ? "bg-hue-teal-soft text-hue-teal-fg" : "bg-destructive/10 text-destructive"
							}`}
						>
							{step.label} · {step.hint}
						</span>
						{index < steps.length - 1 ? <span className="text-muted-foreground">→</span> : null}
					</li>
				))}
			</ol>
		</DetailRow>
	);
}

export function SyncStatusTag({ status }: { status: string }) {
	const label = SYNC_STATUS_LABELS[status] ?? status;
	return (
		<Tag
			variant="outline"
			className={`px-1.5 text-xs ${
				status === "success" ? "text-hue-teal-fg" : status === "failed" ? "text-destructive" : "text-muted-foreground"
			}`}
		>
			{label}
		</Tag>
	);
}

const SYNC_STATUS_LABELS: Record<string, string> = {
	pending: "排队中",
	running: "同步中",
	success: "同步成功",
	failed: "同步失败",
};

export function DataSourcesPage({ openId }: { openId?: string }) {
	return (
		<DataResourcePage
			openId={openId}
			title="数据源"
			description="配置数据的对接方式：Excel 工作簿、HTTP 接口或数据库表，并指定要读取的列。"
			Icon={Database}
			permission="data_source"
			resource={dataApi.sources}
			getName={(row) => row.name}
			columns={[
				{
					key: "sourceType",
					label: "对接方式",
					render: (row) => TYPE_LABELS[row.sourceType] ?? row.sourceType,
				},
				{ key: "fields", label: "有效列", render: (row) => row.config.fields.length },
				{
					key: "nextSync",
					label: "下次同步",
					render: (row) =>
						row.status === 1 ? (
							<SyncCountdown at={row.nextSyncAt} />
						) : (
							<span className="text-xs text-muted-foreground">已停用</span>
						),
				},
				{
					key: "sync",
					label: "最近同步",
					render: (row) =>
						row.lastSyncStatus ? (
							<span className="flex items-center gap-1.5">
								<SyncStatusTag status={row.lastSyncStatus} />
								{row.lastSyncedAt ? <span className="text-xs text-muted-foreground">{row.lastSyncedAt}</span> : null}
							</span>
						) : (
							<span className="text-xs text-muted-foreground">未同步</span>
						),
				},
				{ key: "share", label: "共享", render: (row) => (row.share === 1 ? "已共享" : "私有") },
			]}
			Editor={SourceEditor}
			Details={SourceDetails}
			extraAction={(row) => (
				<SyncNowButton
					sourceId={row.id}
					label={row.sourceType === "excel" ? "建档" : "同步"}
					disabled={row.status !== 1}
				/>
			)}
		/>
	);
}

/** 行内「立即同步」:入队后由后台 worker 执行,关闭后刷新列表看到最新状态。 */
function SyncNowButton({ sourceId, label, disabled }: { sourceId: string; label: string; disabled?: boolean }) {
	const client = useQueryClient();
	const request = useMutation({
		...dataApi.syncRuns.request.mutationOptions(),
		onSuccess: () => {
			toast.success("已加入同步队列");
			void client.invalidateQueries({ queryKey: dataApi.sources.queryKey });
			void client.invalidateQueries({ queryKey: ["data-system", "/data-source-syncs"] });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	return (
		<ActionButton
			aria-label={`立即${label}`}
			disabled={disabled || request.isPending}
			onClick={() => request.mutate(sourceId)}
		>
			{request.isPending ? "排队中…" : label}
		</ActionButton>
	);
}
