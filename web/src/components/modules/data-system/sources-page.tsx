import { Database, Upload, X } from "lucide-react";
import { lazy, Suspense, useState } from "react";
import { toast } from "sonner";
import type { ExcelHeaderResult } from "#/components/modules/shared/excel-header-import-dialog";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Tag } from "#/components/ui/tag";
import { type DataSource, type DataSourceInput, dataApi, type SourceField } from "#/lib/api/data-system";
import { pinyinKey } from "#/lib/pinyin-key";
import { ConfigBasics, DataEditorDialog, type RuleRow, requiredText, ruleRow, uniqueText } from "./editor-kit";
import { type DataEditorProps, DataResourcePage } from "./resource-page";

const ExcelHeaderImportDialog = lazy(() =>
	import("#/components/modules/shared/excel-header-import-dialog").then((module) => ({
		default: module.ExcelHeaderImportDialog,
	})),
);

/** 编辑中的有效列:比后端的 SourceField 多一个「业务键是否被手改过」,决定要不要继续自动生成。 */
type SourceFieldDraft = SourceField & { keyEdited: boolean };

const emptyField = (): SourceFieldDraft => ({ key: "", header: "", required: false, keyEdited: false });

function SourceEditor({ initial, onSave, ...dialog }: DataEditorProps<DataSource, DataSourceInput>) {
	const [config, setConfig] = useState(() => ({
		name: initial?.name ?? "",
		share: initial?.share ?? 0,
		status: initial?.status ?? 1,
		sheet: initial?.config.sheet ?? "",
		headerRow: initial?.config.headerRow ?? 1,
		dataStartRow: initial?.config.dataStartRow ?? 2,
	}));
	const [fields, setFields] = useState<RuleRow<SourceFieldDraft>[]>(() =>
		(initial?.config.fields ?? []).map((field) => ruleRow({ ...field, keyEdited: Boolean(field.key) })),
	);
	const [headerImportOpen, setHeaderImportOpen] = useState(false);
	/** 从 Excel 识别的��工作簿里有哪些工作表;没识别过就为空,工作表退回手填。 */
	const [sheetNames, setSheetNames] = useState<string[]>([]);

	function saveSource() {
		const name = requiredText(config.name, "名称");
		const sheet = requiredText(config.sheet, "工作表名称");
		if (!Number.isInteger(config.headerRow) || config.headerRow < 1) throw new Error("表头行必须为正整数");
		if (!Number.isInteger(config.dataStartRow) || config.dataStartRow <= config.headerRow) {
			throw new Error("数据起始行要在表头行之后");
		}
		if (!fields.length) throw new Error("请添加至少一列有效字段");
		// 先按行点出空值(说清是第几个字段的哪一格),再做跨行查重。
		// 空值的行号必须比查重先报 —— 空串会成片"重复",报出来只会误导。
		const sourceFields = fields.map(({ data }, index) => {
			const n = index + 1;
			if (!data.header.trim()) throw new Error(`第 ${n} 个字段的 Excel 表头不能为空`);
			if (!data.key.trim()) throw new Error(`第 ${n} 个字段的业务键不能为空`);
			return {
				key: data.key.trim(),
				header: data.header.trim(),
				required: data.required ?? false,
			};
		});
		uniqueText(
			sourceFields.map(({ header }) => header),
			"Excel 表头",
		);
		uniqueText(
			sourceFields.map(({ key }) => key),
			"业务键",
		);
		onSave({
			name,
			sourceType: "excel",
			status: config.status,
			share: config.share,
			config: { sheet, headerRow: config.headerRow, dataStartRow: config.dataStartRow, fields: sourceFields },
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
			title={initial ? "编辑数据源-Excel" : "新建数据源-Excel"}
			description="按 Excel 表头配置要读取的列。业务键是档案的 JSON 字段名，默认由表头转拼音生成。"
			onSubmit={saveSource}
			aside={
				<Suspense fallback={null}>
					<ExcelHeaderImportDialog
						open={headerImportOpen}
						onOpenChange={setHeaderImportOpen}
						title="从 Excel 识别有效列"
						description="选择工作表和表头行（扫描前 200 行），按列名生成有效列并自动配上业务键；不会导入数据行。"
						onImport={applyHeaders}
					/>
				</Suspense>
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
								<SelectTrigger id="data-source-sheet" aria-label="工作表" className="w-full">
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
			<section className="grid gap-2">
				<div className="flex items-center justify-between gap-2">
					<h3 className="text-sm font-medium">有效列</h3>
					<div className="flex items-center gap-3">
						<Button variant="outline" size="sm" onClick={() => setHeaderImportOpen(true)}>
							<Upload className="size-3.5" />从 Excel 识别
						</Button>
						<ActionButton onClick={() => setFields((rows) => [...rows, ruleRow(emptyField())])}>新增字段</ActionButton>
					</div>
				</div>
				<div className="grid gap-y-1 rounded-md border border-border p-2">
					<div className="grid grid-cols-[1.5rem_minmax(0,1fr)_minmax(0,11rem)_5rem_1.5rem] items-center gap-2 px-1 text-xs font-medium tracking-[0.05em] text-muted-foreground">
						<span />
						<span>Excel 表头</span>
						<span>业务键</span>
						<span>必填</span>
						<span />
					</div>
					{fields.length === 0 ? (
						<p className="border-t border-border/60 px-1 pt-2 pb-1 text-xs text-muted-foreground">
							还没有有效列 —— 从 Excel 识别表头，或手动新增字段。
						</p>
					) : null}
					{fields.map((row, index) => {
						const field = row.data;
						const n = index + 1;
						const set = (next: SourceFieldDraft) =>
							setFields((rows) => rows.map((item) => (item.id === row.id ? { ...item, data: next } : item)));
						return (
							<div
								key={row.id}
								className="grid grid-cols-[1.5rem_minmax(0,1fr)_minmax(0,11rem)_5rem_1.5rem] items-center gap-2 border-t border-border/60 px-1 pt-1"
							>
								<span className="text-right text-xs text-muted-foreground tabular-nums">{n}</span>
								<Input
									aria-label={`字段 ${n} Excel 表头`}
									placeholder="如 房屋编码"
									className="h-8"
									value={field.header}
									onChange={(event) => {
										const header = event.target.value;
										set({ ...field, header, ...(field.keyEdited ? {} : { key: pinyinKey(header) }) });
									}}
								/>
								<Input
									aria-label={`字段 ${n} 业务键`}
									placeholder="自动生成,可修改"
									className="h-8 font-mono text-xs"
									value={field.key}
									onChange={(event) => set({ ...field, key: event.target.value, keyEdited: true })}
								/>
								<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
									<Checkbox
										aria-label={`字段 ${n} 必填`}
										checked={field.required ?? false}
										onCheckedChange={(required) => set({ ...field, required: required === true })}
									/>
									必填
								</span>
								<ActionIconButton
									label={`移除字段 ${n}`}
									tone="danger"
									onClick={() => setFields((rows) => rows.filter((item) => item.id !== row.id))}
								>
									<X className="size-3.5" />
								</ActionIconButton>
							</div>
						);
					})}
				</div>
				<p className="text-xs text-muted-foreground">
					业务键是主体档案里的 JSON 字段名，默认按表头转拼音下划线生成；手改过就不再跟随表头。
				</p>
			</section>
		</DataEditorDialog>
	);
}

/**
 * 数据源详情(只读)。
 *
 * 结构是「**怎么读 → 读哪些列**」:上面一行说清读取位置(工作表 / 表头行 / 数据起始行),
 * 下面把有效列摊成一张表 —— 业务键与 Excel 表头**并排对照**才对得上「这一列从哪来、写进哪个
 * JSON 字段」。旧版把每列拆成两行 DetailRow(键一行、表头一行),列一多就分不清谁配谁。
 */
function SourceDetails({ record }: { record: DataSource }) {
	const fields = record.config.fields;
	return (
		<>
			<div>
				<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
				<DetailRow label="读取位置">
					<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
						<Tag variant="outline" className="font-mono text-xs">
							{record.config.sheet}
						</Tag>
						<span className="text-xs text-muted-foreground">
							表头第 {record.config.headerRow} 行 · 数据从第 {record.config.dataStartRow} 行起
						</span>
					</span>
				</DetailRow>
			</div>
			<section className="space-y-1.5">
				<div className="flex items-center justify-between gap-2">
					<span className="text-xs font-medium text-muted-foreground">有效列（按 Excel 列序）</span>
					<Tag variant="secondary" className="tabular-nums text-xs">
						{fields.length} 列
					</Tag>
				</div>
				{fields.length === 0 ? (
					<p className="text-sm text-muted-foreground">(还没有有效列)</p>
				) : (
					<div className="overflow-hidden rounded-lg border border-border">
						{/*
						 * 表头 `sticky` 钉在滚动区顶部 —— 22 列的时候不钉住,往下滚就不知道
						 * 第 11 行那两个长串哪个是表头、哪个是键了。背景必须不透明(bg-muted 会被
						 * 行从底下透出来,所以用实色 `bg-card` + 上浮层级)。
						 */}
						<div className="sticky top-0 z-10 grid grid-cols-[2rem_minmax(0,1fr)_minmax(0,1fr)_3.5rem] items-center gap-2 border-b border-border bg-card px-2.5 py-1.5 text-xs font-medium tracking-[0.05em] text-muted-foreground">
							<span />
							<span>Excel 表头</span>
							<span>业务键</span>
							<span className="text-center">必填</span>
						</div>
						{fields.map(({ key, header, required }, index) => (
							<div
								key={key}
								className="grid grid-cols-[2rem_minmax(0,1fr)_minmax(0,1fr)_3.5rem] items-center gap-2 border-b border-border/60 px-2.5 py-1.5 text-sm transition-colors last:border-0 hover:bg-muted/40"
							>
								<span className="text-right text-xs text-muted-foreground tabular-nums">{index + 1}</span>
								<span className="truncate" title={header}>
									{header}
								</span>
								<span className="truncate font-mono text-xs text-muted-foreground" title={key}>
									{key}
								</span>
								<span className="flex justify-center">
									{required ? (
										<Tag variant="outline" className="px-1.5 text-xs">
											必填
										</Tag>
									) : (
										<span className="text-xs text-muted-foreground/60">—</span>
									)}
								</span>
							</div>
						))}
					</div>
				)}
			</section>
		</>
	);
}

export function DataSourcesPage() {
	return (
		<DataResourcePage
			title="数据源"
			description="配置 Excel 工作表、表头和要读取的有效列。"
			Icon={Database}
			permission="data_source"
			resource={dataApi.sources}
			getName={(row) => row.name}
			columns={[
				{ key: "sheet", label: "工作表", render: (row) => row.config.sheet },
				{ key: "fields", label: "有效列", render: (row) => row.config.fields.length },
				{ key: "share", label: "共享", render: (row) => (row.share === 1 ? "已共享" : "私有") },
			]}
			Editor={SourceEditor}
			Details={SourceDetails}
		/>
	);
}
