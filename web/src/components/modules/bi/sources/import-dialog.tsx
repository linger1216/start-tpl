import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useId, useMemo, useState } from "react";
import { toast } from "sonner";

import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { SkeletonList } from "#/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import {
	biApi,
	type ImportableDatabaseSource,
	type ImportableRawSource,
	type ImportableSubject,
	type ImportDataSourceItem,
	type ImportDataSourceKind,
	type ImportDataSourceSkipped,
} from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { cn } from "#/lib/utils";
import { BiShareTag, sourceHostSummary } from "../shared";

const IMPORT_LIMIT_MAX = 50;

const EMPTY_DATABASES: ImportableDatabaseSource[] = [];
const EMPTY_RAW_SOURCES: ImportableRawSource[] = [];
const EMPTY_SUBJECTS: ImportableSubject[] = [];

const RAW_SOURCE_TYPE_LABELS: Record<string, string> = {
	excel: "Excel 工作表",
	http: "接口",
	database: "数据库表",
};

function parseImportKind(value: unknown): ImportDataSourceKind {
	if (value === "raw" || value === "subject") return value;
	return "database";
}

function databaseEngineLabel(value: string): string {
	const normalized = value.trim().toLowerCase();
	if (normalized === "mysql") return "MySQL";
	if (normalized === "postgresql" || normalized === "postgres") return "PostgreSQL";
	return value.trim() || "MySQL";
}

function rawSourceTypeLabel(value: string): string {
	return RAW_SOURCE_TYPE_LABELS[value] ?? (value || "未知类型");
}

function ImportRow({
	id,
	checkboxLabel,
	checked,
	imported,
	onCheckedChange,
	children,
}: {
	id: string;
	checkboxLabel: string;
	checked: boolean;
	imported: boolean;
	onCheckedChange: (checked: boolean) => void;
	children: ReactNode;
}) {
	return (
		<li className={cn("flex items-start gap-2.5 px-3 py-2.5", imported && "bg-muted/20")}>
			<Checkbox
				id={id}
				className="mt-0.5"
				aria-label={checkboxLabel}
				checked={checked}
				disabled={imported}
				onCheckedChange={(next) => onCheckedChange(next === true)}
			/>
			<label
				htmlFor={id}
				className={cn("flex min-w-0 flex-1 flex-col gap-1", imported ? "cursor-default" : "cursor-pointer")}
			>
				{children}
			</label>
			{imported ? (
				<Tag variant="outline" className="shrink-0 border-transparent bg-muted text-xs text-muted-foreground">
					已导入
				</Tag>
			) : null}
		</li>
	);
}

function importEmptyState(text: string) {
	return (
		<p className="rounded-md border border-dashed border-border px-3 py-4 text-xs leading-relaxed text-muted-foreground">
			{text}
		</p>
	);
}

/**
 * 从数据系统导入 BI 数据源。
 *
 * 三类资源（数据库连接 / 原始数据 / 主体档案）分页签勾选，已导入项禁用；
 * 提交成功后保留弹窗展示 skipped 的具体原因，关闭时由父级刷新列表与可导入缓存。
 */
export function BiDataSourceImportDialog({ onClose }: { onClose: () => void }) {
	const queryClient = useQueryClient();
	const idBase = useId();
	const [activeKind, setActiveKind] = useState<ImportDataSourceKind>("database");
	const [search, setSearch] = useState("");
	const [selected, setSelected] = useState<Record<ImportDataSourceKind, string[]>>({
		database: [],
		raw: [],
		subject: [],
	});
	const [skipped, setSkipped] = useState<ImportDataSourceSkipped[]>([]);

	const importableQuery = useQuery(biApi.dataSources.importable.queryOptions());
	const databases = importableQuery.data?.databases ?? EMPTY_DATABASES;
	const rawSources = importableQuery.data?.rawSources ?? EMPTY_RAW_SOURCES;
	const subjects = importableQuery.data?.subjects ?? EMPTY_SUBJECTS;

	const keyword = search.trim().toLowerCase();
	const filteredDatabases = useMemo(
		() => (keyword ? databases.filter((item) => item.name.toLowerCase().includes(keyword)) : databases),
		[databases, keyword],
	);
	const filteredRawSources = useMemo(
		() => (keyword ? rawSources.filter((item) => item.name.toLowerCase().includes(keyword)) : rawSources),
		[rawSources, keyword],
	);
	const filteredSubjects = useMemo(
		() =>
			keyword
				? subjects.filter(
						(item) => item.name.toLowerCase().includes(keyword) || item.code.toLowerCase().includes(keyword),
					)
				: subjects,
		[subjects, keyword],
	);

	const activeSelectableIds = useMemo(() => {
		if (activeKind === "database") {
			return databases.filter((item) => !item.imported).map((item) => item.sourceId);
		}
		if (activeKind === "raw") {
			return rawSources.filter((item) => !item.imported).map((item) => item.sourceId);
		}
		return subjects.filter((item) => !item.imported).map((item) => item.code);
	}, [activeKind, databases, rawSources, subjects]);

	const nameByRefId = useMemo(() => {
		const lookup = new Map<string, string>();
		for (const item of databases) lookup.set(item.sourceId, item.name);
		for (const item of rawSources) lookup.set(item.sourceId, item.name);
		for (const item of subjects) lookup.set(item.code, item.name);
		return lookup;
	}, [databases, rawSources, subjects]);

	const skippedEntries = useMemo(() => {
		const seen = new Map<string, number>();
		return skipped.map((item) => {
			const base = `${item.refId}-${item.reason}`;
			const occurrence = (seen.get(base) ?? 0) + 1;
			seen.set(base, occurrence);
			return { ...item, key: `${base}-${occurrence}` };
		});
	}, [skipped]);

	const selectedCount = selected.database.length + selected.raw.length + selected.subject.length;
	const activeSelected = selected[activeKind];
	const activeAllSelected =
		activeSelectableIds.length > 0 && activeSelectableIds.every((id) => activeSelected.includes(id));
	const activeEmptyText =
		activeKind === "database"
			? "数据系统里没有可导入的数据库连接。请先在「数据系统 · 数据源」创建数据库连接，并确保由你创建或已共享给你。"
			: activeKind === "raw"
				? "数据系统里没有可导入的原始数据源。请先在「数据系统 · 数据源」完成原始数据源的字段配置。"
				: "数据系统里没有启用中的主体档案类型。请先在「数据系统 · 主体档案」创建主体类型。";

	const importMutation = useMutation(
		biApi.dataSources.import.mutationOptions({
			onSuccess: async (result) => {
				setSkipped(result.skipped);
				setSelected({ database: [], raw: [], subject: [] });
				if (result.rows.length > 0) {
					toast.success(`已导入 ${result.rows.length} 个数据源`, {
						description: result.skipped.length > 0 ? `另有 ${result.skipped.length} 项被跳过，原因见弹窗。` : undefined,
					});
				} else if (result.skipped.length > 0) {
					toast.warning("没有导入任何数据源", { description: "所选资源均被跳过，原因见弹窗。" });
				} else {
					toast.warning("没有导入任何数据源");
				}
				await queryClient.invalidateQueries({
					queryKey: biApi.dataSources.importable.queryOptions().queryKey,
				});
				if (result.skipped.length === 0) onClose();
			},
		}),
	);

	function toggleImportItem(kind: ImportDataSourceKind, refId: string, on: boolean) {
		setSelected((previous) => {
			const current = previous[kind];
			if (on) {
				if (current.includes(refId)) return previous;
				return { ...previous, [kind]: [...current, refId] };
			}
			return { ...previous, [kind]: current.filter((id) => id !== refId) };
		});
	}

	function selectActiveKindAll(on: boolean) {
		setSelected((previous) => ({
			...previous,
			[activeKind]: on ? [...activeSelectableIds] : [],
		}));
	}

	function submitImport() {
		if (importMutation.isPending) return;
		if (selectedCount === 0 || selectedCount > IMPORT_LIMIT_MAX) return;
		const items: ImportDataSourceItem[] = [
			...selected.database.map((refId) => ({ kind: "database" as const, refId })),
			...selected.raw.map((refId) => ({ kind: "raw" as const, refId })),
			...selected.subject.map((refId) => ({ kind: "subject" as const, refId })),
		];
		setSkipped([]);
		importMutation.mutate({ items });
	}

	const importError = importMutation.isError ? toApiError(importMutation.error).message : null;

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !importMutation.isPending) onClose();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-3xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">从数据系统导入</DialogTitle>
					<DialogDescription>
						选择数据系统中已有的数据库连接、原始数据或主体档案，导入后作为 BI
						数据源使用。已导入的资源不可重复选择，单次最多导入
						{IMPORT_LIMIT_MAX} 项。
					</DialogDescription>
				</DialogHeader>

				<DialogBody className="flex flex-col gap-3 pr-1">
					{skipped.length > 0 ? (
						<Alert variant="warn" title={`已跳过 ${skipped.length} 项`}>
							<ul className="space-y-1 text-xs leading-relaxed">
								{skippedEntries.map((item) => (
									<li key={item.key}>
										{nameByRefId.get(item.refId) ?? item.refId}：{item.reason}
									</li>
								))}
							</ul>
						</Alert>
					) : null}

					{importableQuery.isPending ? (
						<SkeletonList rows={5} avatar={false} />
					) : importableQuery.isError ? (
						<Alert variant="danger" title="读取可导入资源失败">
							{toApiError(importableQuery.error).message}
							<div className="mt-2">
								<Button
									type="button"
									variant="outline"
									size="sm"
									loading={importableQuery.isFetching}
									onClick={() => void importableQuery.refetch()}
								>
									重试
								</Button>
							</div>
						</Alert>
					) : (
						<Tabs
							variant="card"
							value={activeKind}
							onValueChange={(next) => setActiveKind(parseImportKind(next))}
							className="gap-3"
						>
							<TabsList className="shrink-0">
								<TabsTrigger value="database" count={databases.length}>
									数据库连接
								</TabsTrigger>
								<TabsTrigger value="raw" count={rawSources.length}>
									原始数据
								</TabsTrigger>
								<TabsTrigger value="subject" count={subjects.length}>
									主体档案
								</TabsTrigger>
							</TabsList>

							<div className="flex flex-wrap items-center gap-2">
								<Input
									aria-label="按名称搜索可导入资源"
									value={search}
									placeholder="按名称搜索…"
									className="h-8 min-w-0 sm:max-w-64"
									onChange={(event) => setSearch(event.target.value)}
								/>
								<ActionButton
									disabled={activeSelectableIds.length === 0 || activeAllSelected}
									onClick={() => selectActiveKindAll(true)}
								>
									全选当前
								</ActionButton>
								<ActionButton disabled={activeSelected.length === 0} onClick={() => selectActiveKindAll(false)}>
									取消全选
								</ActionButton>
								<span className="text-xs tabular-nums text-muted-foreground sm:ml-auto">
									本类可导入 {activeSelectableIds.length} 项
								</span>
							</div>

							<TabsContent value="database">
								{databases.length === 0 ? (
									importEmptyState(activeEmptyText)
								) : filteredDatabases.length === 0 ? (
									importEmptyState(`没有匹配「${search.trim()}」的数据库连接，换个关键词或清空搜索。`)
								) : (
									<ul className="divide-y divide-border rounded-md border border-border bg-card">
										{filteredDatabases.map((item, index) => {
											const rowId = `${idBase}-database-${index}`;
											return (
												<ImportRow
													key={item.sourceId}
													id={rowId}
													checkboxLabel={`选择数据库连接 ${item.name}`}
													checked={selected.database.includes(item.sourceId)}
													imported={item.imported}
													onCheckedChange={(on) => toggleImportItem("database", item.sourceId, on)}
												>
													<span className="flex flex-wrap items-center gap-1.5">
														<span className="truncate text-sm font-medium text-foreground">{item.name}</span>
														<Tag variant="outline" className="text-xs">
															{databaseEngineLabel(item.engine)}
														</Tag>
														<BiShareTag share={item.share} />
													</span>
													<span className="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
														<span className="font-mono">{sourceHostSummary(item.host, item.port, item.database)}</span>
														<span>
															用户名 <span className="font-mono">{item.username || "—"}</span>
														</span>
													</span>
												</ImportRow>
											);
										})}
									</ul>
								)}
							</TabsContent>

							<TabsContent value="raw">
								{rawSources.length === 0 ? (
									importEmptyState(activeEmptyText)
								) : filteredRawSources.length === 0 ? (
									importEmptyState(`没有匹配「${search.trim()}」的原始数据源，换个关键词或清空搜索。`)
								) : (
									<ul className="divide-y divide-border rounded-md border border-border bg-card">
										{filteredRawSources.map((item, index) => {
											const rowId = `${idBase}-raw-${index}`;
											return (
												<ImportRow
													key={item.sourceId}
													id={rowId}
													checkboxLabel={`选择原始数据 ${item.name}`}
													checked={selected.raw.includes(item.sourceId)}
													imported={item.imported}
													onCheckedChange={(on) => toggleImportItem("raw", item.sourceId, on)}
												>
													<span className="flex flex-wrap items-center gap-1.5">
														<span className="truncate text-sm font-medium text-foreground">{item.name}</span>
														<Tag variant="outline" className="text-xs">
															{rawSourceTypeLabel(item.sourceType)}
														</Tag>
													</span>
													<span className="text-xs tabular-nums text-muted-foreground">
														{item.fieldCount} 个字段 · {item.rowCount} 行
													</span>
												</ImportRow>
											);
										})}
									</ul>
								)}
							</TabsContent>

							<TabsContent value="subject">
								{subjects.length === 0 ? (
									importEmptyState(activeEmptyText)
								) : filteredSubjects.length === 0 ? (
									importEmptyState(`没有匹配「${search.trim()}」的主体档案，换个关键词或清空搜索。`)
								) : (
									<ul className="divide-y divide-border rounded-md border border-border bg-card">
										{filteredSubjects.map((item, index) => {
											const rowId = `${idBase}-subject-${index}`;
											return (
												<ImportRow
													key={item.code}
													id={rowId}
													checkboxLabel={`选择主体档案 ${item.name}`}
													checked={selected.subject.includes(item.code)}
													imported={item.imported}
													onCheckedChange={(on) => toggleImportItem("subject", item.code, on)}
												>
													<span className="flex flex-wrap items-center gap-1.5">
														<span className="truncate text-sm font-medium text-foreground">{item.name}</span>
														<Tag variant="outline" className="font-mono text-xs">
															{item.code}
														</Tag>
													</span>
													<span className="text-xs tabular-nums text-muted-foreground">
														{item.fieldCount} 个字段 · {item.rowCount} 行
													</span>
												</ImportRow>
											);
										})}
									</ul>
								)}
							</TabsContent>
						</Tabs>
					)}
				</DialogBody>

				{importError ? (
					<Alert variant="danger" title="导入失败" className="mx-1 mt-2 shrink-0">
						{importError}
					</Alert>
				) : null}

				<DialogFooter>
					<span
						className={cn(
							"text-xs tabular-nums sm:mr-auto sm:self-center",
							selectedCount > IMPORT_LIMIT_MAX ? "text-warn-fg" : "text-muted-foreground",
						)}
					>
						已选 {selectedCount} 项{selectedCount > IMPORT_LIMIT_MAX ? `，单次最多导入 ${IMPORT_LIMIT_MAX} 项` : null}
					</span>
					<Button type="button" variant="ghost" disabled={importMutation.isPending} onClick={onClose}>
						取消
					</Button>
					<Button
						type="button"
						loading={importMutation.isPending}
						disabled={selectedCount === 0 || selectedCount > IMPORT_LIMIT_MAX}
						onClick={submitImport}
					>
						导入所选
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
