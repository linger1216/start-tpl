import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Database, FileSpreadsheet, Plug, RefreshCw, Upload } from "lucide-react";
import { lazy, Suspense, useState } from "react";
import { toast } from "sonner";
import type { ExcelHeaderResult } from "#/components/modules/shared/excel-header-import-dialog";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Tag } from "#/components/ui/tag";
import {
	type DatabaseCondition,
	type DatabaseSource,
	type DataSource,
	type DataSourceInput,
	dataApi,
	type HTTPSource,
	type SourceField,
	type SourceType,
	type SyncSchedule,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { pinyinKey } from "#/lib/pinyin-key";
import { formatLocalMinute } from "#/lib/time";
import { DetailTable, RowIndex } from "./detail-kit";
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

const ExcelHeaderImportDialog = lazy(() =>
	import("#/components/modules/shared/excel-header-import-dialog").then((module) => ({
		default: module.ExcelHeaderImportDialog,
	})),
);

/** 编辑中的有效列:比后端的 SourceField 多一个「业务键是否被手改过」,决定要不要继续自动生成。 */
type SourceFieldDraft = SourceField & { keyEdited: boolean };

const emptyField = (): SourceFieldDraft => ({ key: "", header: "", required: false, keyEdited: false });

const SOURCE_TYPES: Array<{ value: SourceType; label: string; hint: string; Icon: typeof Database }> = [
	{ value: "excel", label: "Excel 工作表", hint: "手工上传工作簿导入", Icon: FileSpreadsheet },
	{ value: "http", label: "接口", hint: "从 HTTP 接口拉取 JSON", Icon: Plug },
	{ value: "database", label: "数据库表", hint: "直接读业务库的一张表", Icon: Database },
];

/** 有效列的表头列名随对接方式变:同一个 `header` 字段在三种源里含义不同。 */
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
	limit: 2000,
	windowColumn: "",
	keyColumn: "",
	windowMinutes: 0,
});

const emptySchedule = (): SyncSchedule => ({ mode: "manual", intervalSeconds: 300, timezone: "Asia/Shanghai" });

const emptyCondition = (): DatabaseCondition => ({ column: "", operator: "=", value: "" });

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
	const [conditions, setConditions] = useState<RuleRow<DatabaseCondition>[]>(() =>
		(initial?.config.database?.conditions ?? []).map((item) => ruleRow(item)),
	);
	const [headerImportOpen, setHeaderImportOpen] = useState(false);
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
			if (!data.header.trim()) throw new Error(`第 ${n} 个字段的${headerLabel}不能为空`);
			if (!data.key.trim()) throw new Error(`第 ${n} 个字段的业务键不能为空`);
			return {
				key: data.key.trim(),
				header: data.header.trim(),
				required: data.required ?? false,
			};
		});
		uniqueText(
			sourceFields.map(({ header }) => header),
			headerLabel,
		);
		uniqueText(
			sourceFields.map(({ key }) => key),
			"业务键",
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
				...(type === "database"
					? { database: { ...config.database, conditions: conditions.map(({ data }) => data) } }
					: {}),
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
			return { key, header, required: false, keyEdited: false };
		});
		const detectedHeaders = new Set(headers);
		const kept = fields.filter((row) => !detectedHeaders.has(row.data.header.trim()));
		for (const row of kept) used.add(row.data.key);
		setFields([...detected.map(ruleRow), ...kept]);
		setConfig((current) => ({
			...current,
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

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑数据源" : "新建数据源"}
			description="选一种对接方式，再配置要读取的列。业务键是档案里的 JSON 字段名，默认由字段名转拼音生成。"
			onSubmit={saveSource}
			aside={
				type === "excel" ? (
					<Suspense fallback={null}>
						<ExcelHeaderImportDialog
							open={headerImportOpen}
							onOpenChange={setHeaderImportOpen}
							title="从 Excel 识别有效列"
							description="选择工作表和表头行（扫描前 200 行），按列名生成有效列并自动配上业务键；不会导入数据行。"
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
				<DetailRow label="接口" hint="服务端按调度或推送触发时拉取；响应是 JSON 数组，或按数据路径取到数组。">
					<div className="grid gap-2 sm:grid-cols-[5.5rem_minmax(0,1fr)]">
						<Label htmlFor="data-source-method" className="grid gap-1 text-xs font-normal text-muted-foreground">
							方法
							<Select
								value={config.http.method}
								onValueChange={(value) => setConfig({ ...config, http: { ...config.http, method: value ?? "GET" } })}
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
						<Label htmlFor="data-source-url" className="grid gap-1 text-xs font-normal text-muted-foreground">
							地址
							<Input
								id="data-source-url"
								placeholder="https://example.com/api/rows"
								value={config.http.url}
								onChange={(event) => setConfig({ ...config, http: { ...config.http, url: event.target.value } })}
							/>
						</Label>
						<Label htmlFor="data-source-rows-path" className="grid gap-1 text-xs font-normal text-muted-foreground">
							数据路径
							<Input
								id="data-source-rows-path"
								placeholder="data.rows，留空表示响应本身是数组"
								value={config.http.rowsPath ?? ""}
								onChange={(event) => setConfig({ ...config, http: { ...config.http, rowsPath: event.target.value } })}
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
						<Label htmlFor="data-source-page-param" className="grid gap-1 text-xs font-normal text-muted-foreground">
							页码参数
							<Input
								id="data-source-page-param"
								placeholder="如 page，留空表示不分页"
								value={config.http.pageParam ?? ""}
								onChange={(event) => setConfig({ ...config, http: { ...config.http, pageParam: event.target.value } })}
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
								placeholder="如 updatedAt"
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
								onChange={(event) => setConfig({ ...config, http: { ...config.http, keyColumn: event.target.value } })}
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
			) : null}

			{type === "database" ? (
				<DetailRow label="数据库" hint="只读拉取一张表；筛选条件按列组合，不接收裸 SQL。">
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
						<Label htmlFor="data-source-db-password" className="grid gap-1 text-xs font-normal text-muted-foreground">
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
						<Label htmlFor="data-source-db-limit" className="grid gap-1 text-xs font-normal text-muted-foreground">
							最多取行数
							<Input
								id="data-source-db-limit"
								type="number"
								min={1}
								max={50000}
								value={config.database.limit || ""}
								onChange={(event) =>
									setConfig({ ...config, database: { ...config.database, limit: Number(event.target.value) } })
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
						<Label htmlFor="data-source-db-key-column" className="grid gap-1 text-xs font-normal text-muted-foreground">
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
									setConfig({ ...config, database: { ...config.database, windowMinutes: Number(event.target.value) } })
								}
							/>
						</Label>
					</div>
				</DetailRow>
			) : null}

			{type === "database" ? (
				<section className="grid gap-2">
					<RuleGrid
						label="筛选条件"
						itemLabel="条件"
						template="grid-cols-[minmax(0,1fr)_6.5rem_minmax(0,1fr)_1.5rem]"
						header={["列名", "运算符", "值", ""]}
						rows={conditions}
						create={emptyCondition}
						onChange={setConditions}
						render={(condition, set, _id, index) => {
							const n = index + 1;
							const operandFree = condition.operator === "is_null" || condition.operator === "is_not_null";
							return [
								<Input
									key="c"
									aria-label={`条件 ${n} 列名`}
									placeholder="如 status"
									className="h-8 font-mono text-xs"
									value={condition.column}
									onChange={(event) => set({ ...condition, column: event.target.value })}
								/>,
								<Select
									key="o"
									value={condition.operator}
									onValueChange={(value) => set({ ...condition, operator: value ?? "=" })}
								>
									<SelectTrigger aria-label={`条件 ${n} 运算符`} className="w-full min-w-0" size="sm">
										<SelectValue>{condition.operator}</SelectValue>
									</SelectTrigger>
									<SelectContent alignItemWithTrigger={false} align="start">
										{CONDITION_OPERATORS.map((operator) => (
											<SelectItem key={operator} value={operator}>
												{operator}
											</SelectItem>
										))}
									</SelectContent>
								</Select>,
								<Input
									key="v"
									aria-label={`条件 ${n} 值`}
									placeholder={operandFree ? "不需要值" : "多个值用逗号分隔"}
									className="h-8"
									disabled={operandFree}
									value={operandFree ? "" : (condition.value ?? "")}
									onChange={(event) => set({ ...condition, value: event.target.value })}
								/>,
								<span key="t" />,
							];
						}}
						extra={
							<div className="flex items-center gap-2 text-xs text-muted-foreground">
								<span>条件关系</span>
								<Select
									value={config.database.match ?? "and"}
									onValueChange={(value) =>
										setConfig({ ...config, database: { ...config.database, match: value as "and" | "or" } })
									}
								>
									<SelectTrigger aria-label="条件关系" className="w-24 min-w-0" size="sm">
										<SelectValue>{(config.database.match ?? "and") === "or" ? "任一满足" : "全部满足"}</SelectValue>
									</SelectTrigger>
									<SelectContent alignItemWithTrigger={false} align="start">
										<SelectItem value="and">全部满足</SelectItem>
										<SelectItem value="or">任一满足</SelectItem>
									</SelectContent>
								</Select>
							</div>
						}
					/>
				</section>
			) : null}

			<section className="grid gap-2">
				<RuleGrid
					label="有效列"
					itemLabel="字段"
					template="grid-cols-[1.5rem_minmax(0,1fr)_minmax(0,11rem)_5rem_1.5rem]"
					header={[headerLabel, "业务键", "必填"]}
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
						return [
							<Input
								key="h"
								aria-label={`字段 ${n} ${headerLabel}`}
								placeholder={type === "http" ? "如 data.name 或 name" : type === "database" ? "如 name" : "如 房屋编码"}
								className="h-8"
								value={field.header}
								onChange={(event) => {
									const header = event.target.value;
									set({ ...field, header, ...(field.keyEdited ? {} : { key: pinyinKey(header) }) });
								}}
							/>,
							<Input
								key="k"
								aria-label={`字段 ${n} 业务键`}
								placeholder="自动生成,可修改"
								className="h-8 font-mono text-xs"
								value={field.key}
								onChange={(event) => set({ ...field, key: event.target.value, keyEdited: true })}
							/>,
							<span key="r" className="flex items-center gap-1.5 text-xs text-muted-foreground">
								<Checkbox
									aria-label={`字段 ${n} 必填`}
									checked={field.required ?? false}
									onCheckedChange={(required) => set({ ...field, required: required === true })}
								/>
								必填
							</span>,
						];
					}}
				/>
				<p className="text-xs text-muted-foreground">
					业务键是主体档案里的 JSON 字段名，默认按{headerLabel}转拼音下划线生成；手改过就不再跟随。
				</p>
			</section>

			<section className="grid gap-2">
				<h3 className="text-sm font-medium">同步</h3>
				<div className="grid gap-2 sm:grid-cols-[7rem_minmax(0,1fr)]">
					<Label htmlFor="data-source-sync-mode" className="grid gap-1 text-xs font-normal text-muted-foreground">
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
					{config.schedule.mode !== "manual" ? (
						<Label htmlFor="data-source-sync-tz" className="grid gap-1 text-xs font-normal text-muted-foreground">
							时区
							<Input
								id="data-source-sync-tz"
								placeholder="Asia/Shanghai"
								value={config.schedule.timezone ?? ""}
								onChange={(event) =>
									setConfig({ ...config, schedule: { ...config.schedule, timezone: event.target.value } })
								}
							/>
						</Label>
					) : null}
				</div>
				<p className="text-xs text-muted-foreground">
					{type === "excel"
						? "Excel 数据源由人工导入工作簿，不参与自动同步。"
						: "按调度自动拉取；也可以由外部接口推送触发，或到详情里点「立即同步」。"}
				</p>
			</section>
		</DataEditorDialog>
	);
}

const CONDITION_OPERATORS = ["=", "!=", ">", ">=", "<", "<=", "in", "not_in", "like", "is_null", "is_not_null"];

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
							{record.config.database.conditions?.length ? (
								<span className="text-xs text-muted-foreground">
									{record.config.database.conditions.length} 个筛选条件
								</span>
							) : null}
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
				<DetailRow label="同步">
					<span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
						<Tag variant="outline" className="text-xs">
							{SCHEDULE_LABELS[record.config.schedule?.mode ?? "manual"]}
						</Tag>
						<span className="text-muted-foreground">
							{record.nextSyncAt ? `下次 ${formatLocalMinute(record.nextSyncAt)}` : "仅手动或推送触发"}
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
				{type !== "excel" ? (
					<DetailRow label="同步动作">
						<Button variant="outline" size="sm" onClick={() => setSyncOpen(true)}>
							<RefreshCw className="size-3.5" /> 同步记录与推送地址
						</Button>
					</DetailRow>
				) : null}
			</div>
			{type !== "excel" ? (
				<SourceSyncDialog
					open={syncOpen}
					sourceId={record.id}
					sourceName={record.name}
					onClose={() => setSyncOpen(false)}
				/>
			) : null}
			<DetailTable
				title={`有效列（按${headerLabel}顺序）`}
				count={fields.length}
				countLabel="列"
				template="grid-cols-[2rem_minmax(0,1fr)_minmax(0,1fr)_3.5rem]"
				header={[
					"",
					headerLabel,
					"业务键",
					<span key="r" className="block text-center">
						必填
					</span>,
				]}
				rows={fields.map(({ key, header, required }, index) => ({
					key,
					cells: [
						<RowIndex key="i" index={index} />,
						<span key="h" className="truncate" title={header}>
							{header}
						</span>,
						<span key="k" className="truncate font-mono text-xs text-muted-foreground" title={key}>
							{key}
						</span>,
						<span key="r" className="flex justify-center">
							{required ? (
								<Tag variant="outline" className="px-1.5 text-xs">
									必填
								</Tag>
							) : (
								<span className="text-xs text-muted-foreground/60">—</span>
							)}
						</span>,
					],
				}))}
			/>
		</>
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
					key: "sync",
					label: "最近同步",
					render: (row) =>
						row.sourceType === "excel" ? (
							<span className="text-xs text-muted-foreground/60">—</span>
						) : row.lastSyncStatus ? (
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
			extraAction={(row) => (row.sourceType === "excel" ? null : <SyncNowButton sourceId={row.id} />)}
		/>
	);
}

/** 行内「立即同步」:入队后由后台 worker 执行,关闭后刷新列表看到最新状态。 */
function SyncNowButton({ sourceId }: { sourceId: string }) {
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
		<ActionButton aria-label="立即同步" disabled={request.isPending} onClick={() => request.mutate(sourceId)}>
			{request.isPending ? "同步中…" : "同步"}
		</ActionButton>
	);
}
