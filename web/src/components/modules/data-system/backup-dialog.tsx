import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AlertTriangle, Download, Upload } from "lucide-react";
import { type ReactNode, useMemo, useState } from "react";
import { toast } from "sonner";
import { FileDropzone } from "#/components/modules/shared/file-dropzone";
import { Button } from "#/components/ui/button";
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
import { Radio, RadioGroup } from "#/components/ui/radio-group";
import { SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import type { RestoreOutcome } from "#/lib/api/data-backup";
import { restoreBackup } from "#/lib/api/data-backup";
import { dataApi } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import {
	type BackupScope,
	backupFileName,
	buildBackup,
	parseBackup,
	planRestore,
	type RestorePlanItem,
	restoreKindLabels,
} from "#/lib/data-system/backup";

const scopeLabels: Record<BackupScope, { label: string; hint: string }> = {
	chain: { label: "治理全链路配置", hint: "数据源读取配置 + 治理流程 + 数据映射" },
	pipeline: { label: "只治理流程", hint: "仅治理流程;不含数据源与数据映射" },
};

function downloadJson(text: string, name: string) {
	const url = URL.createObjectURL(new Blob([text], { type: "application/json" }));
	const link = document.createElement("a");
	link.href = url;
	link.download = name;
	link.click();
	URL.revokeObjectURL(url);
}

function CountLine({ label, value }: { label: string; value: ReactNode }) {
	return (
		<span className="flex items-baseline gap-1.5">
			<span className="text-muted-foreground">{label}</span>
			<span className="font-medium tabular-nums text-foreground">{value}</span>
		</span>
	);
}

/** 导出:选范围 → 拉取配置 → 下载 JSON。数据源只带被治理流程引用的那些。 */
export function BackupExportDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
	const [scope, setScope] = useState<BackupScope>("chain");
	const sources = useQuery({ ...dataApi.sources.all.queryOptions({}), enabled: open });
	const pipelines = useQuery({ ...dataApi.pipelines.all.queryOptions({}), enabled: open });
	const mappings = useQuery({ ...dataApi.mappings.all.queryOptions({}), enabled: open });
	const loading = sources.isFetching || pipelines.isFetching || mappings.isFetching;
	const error = sources.error ?? pipelines.error ?? mappings.error;
	const backup = useMemo(
		() =>
			sources.data && pipelines.data && mappings.data
				? buildBackup({ scope, sources: sources.data, pipelines: pipelines.data, mappings: mappings.data })
				: null,
		[scope, sources.data, pipelines.data, mappings.data],
	);

	return (
		<Dialog open={open} onOpenChange={(next) => (next ? undefined : onClose())}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-lg`}>
				<DialogHeader>
					<DialogTitle>导出治理配置</DialogTitle>
					<DialogDescription>备份成 JSON 文件,可在另一套环境里导入恢复。</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-4">
					<RadioGroup value={scope} onValueChange={(value) => setScope(value as BackupScope)}>
						{(Object.keys(scopeLabels) as BackupScope[]).map((key) => (
							<Radio key={key} value={key}>
								<span className="font-medium">{scopeLabels[key].label}</span>
								<span className="text-xs text-muted-foreground">{scopeLabels[key].hint}</span>
							</Radio>
						))}
					</RadioGroup>
					{error ? (
						<p role="alert" className="text-sm text-destructive">
							{toApiError(error).message}
						</p>
					) : (
						<div className="flex flex-wrap gap-x-4 gap-y-1 rounded-md border border-border bg-secondary/40 px-3 py-2 text-sm">
							<CountLine label="数据源" value={backup ? backup.sources.length : "—"} />
							<CountLine label="治理流程" value={backup ? backup.pipelines.length : "—"} />
							<CountLine label="数据映射" value={backup ? backup.mappings.length : "—"} />
						</div>
					)}
					<p className="text-xs leading-relaxed text-muted-foreground">
						仅导出 Excel 数据源及其治理与映射;接口与数据库源不进备份。主体档案、原始数据行与 Excel
						文件不在备份范围内,恢复后仍要重新导入。
					</p>
				</DialogBody>
				<DialogFooter>
					<Button variant="ghost" onClick={onClose}>
						取消
					</Button>
					<Button
						disabled={!backup || loading}
						onClick={() => {
							if (!backup) return;
							downloadJson(JSON.stringify(backup, null, 2), backupFileName(scope));
							toast.success("已导出治理配置");
							onClose();
						}}
					>
						<Download className="size-3.5" /> {loading ? "读取中…" : "下载 JSON"}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

function ActionTag({ action }: { action: RestorePlanItem["action"] }) {
	if (action === "create") return <Tag variant="secondary">新建</Tag>;
	if (action === "update") return <Tag variant="outline">覆盖</Tag>;
	return <Tag variant="destructive">跳过</Tag>;
}

const outcomeLabels: Record<RestoreOutcome["status"], string> = {
	created: "已新建",
	updated: "已覆盖",
	skipped: "已跳过",
	failed: "失败",
};

/** 导入:选文件 → 解析 + 预演 → 确认覆盖 → 逐项结果。 */
export function BackupImportDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
	const client = useQueryClient();
	const [text, setText] = useState<string | null>(null);
	const [fileName, setFileName] = useState<string | null>(null);
	const sources = useQuery({ ...dataApi.sources.all.queryOptions({}), enabled: open && Boolean(text) });
	const pipelines = useQuery({ ...dataApi.pipelines.all.queryOptions({}), enabled: open && Boolean(text) });
	const mappings = useQuery({ ...dataApi.mappings.all.queryOptions({}), enabled: open && Boolean(text) });
	const existing = useMemo(
		() =>
			sources.data && pipelines.data && mappings.data
				? { sources: sources.data, pipelines: pipelines.data, mappings: mappings.data }
				: null,
		[sources.data, pipelines.data, mappings.data],
	);
	const parsed = useMemo(() => {
		if (!text) return null;
		try {
			return { backup: parseBackup(text), error: null };
		} catch (error) {
			return { backup: null, error: error instanceof Error ? error.message : String(error) };
		}
	}, [text]);
	const existingError = sources.error ?? pipelines.error ?? mappings.error;
	const existingLoading = Boolean(parsed?.backup) && !existing && !existingError;
	const plan = useMemo(
		() => (parsed?.backup && existing ? planRestore(parsed.backup, existing) : []),
		[parsed, existing],
	);
	const counts = {
		create: plan.filter((item) => item.action === "create").length,
		update: plan.filter((item) => item.action === "update").length,
		blocked: plan.filter((item) => item.action === "blocked").length,
	};
	const restore = useMutation({
		mutationFn: async () => {
			if (!parsed?.backup) throw new Error("请先选择备份文件");
			return restoreBackup(parsed.backup);
		},
	});

	const reset = () => {
		setText(null);
		setFileName(null);
		restore.reset();
	};
	const close = () => {
		reset();
		onClose();
	};

	return (
		<Dialog open={open} onOpenChange={(next) => (next ? undefined : close())}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-xl`}>
				<DialogHeader>
					<DialogTitle>导入治理配置</DialogTitle>
					<DialogDescription>选择此前导出的 JSON;同名记录会被覆盖,失败的条目单独列出。</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-3">
					<FileDropzone
						accept=".json,application/json"
						maxSizeMb={5}
						fileName={fileName}
						label="把治理配置 JSON 拖到这里,或点击选择"
						onFile={async (file) => {
							restore.reset();
							setFileName(file.name);
							setText(await file.text());
						}}
						onClear={() => {
							setFileName(null);
							setText(null);
						}}
					/>
					{parsed?.error ? (
						<p role="alert" className="text-sm text-destructive">
							{parsed.error}
						</p>
					) : null}
					{existingError ? (
						<div role="alert" className="flex flex-wrap items-center gap-2 text-sm text-destructive">
							<span>读取现有配置失败：{toApiError(existingError).message}</span>
							<Button
								size="sm"
								variant="outline"
								onClick={() => {
									if (sources.isError) void sources.refetch();
									if (pipelines.isError) void pipelines.refetch();
									if (mappings.isError) void mappings.refetch();
								}}
							>
								重试
							</Button>
						</div>
					) : null}
					{existingLoading && !existingError ? <SkeletonList rows={3} avatar={false} /> : null}
					{parsed?.backup && existing && !restore.data ? (
						<div className="flex flex-wrap items-center gap-x-4 gap-y-1 rounded-md border border-border bg-secondary/40 px-3 py-2 text-sm">
							<CountLine label="新建" value={counts.create} />
							<CountLine label="覆盖" value={counts.update} />
							{counts.blocked > 0 ? (
								<span className="flex items-center gap-1 text-destructive">
									<AlertTriangle className="size-3.5" /> 跳过 {counts.blocked}
								</span>
							) : null}
							<span className="ml-auto text-xs text-muted-foreground">导出时间 {parsed.backup.exportedAt || "—"}</span>
						</div>
					) : null}
					{plan.length > 0 && !restore.data ? (
						<ul className="max-h-48 space-y-1 overflow-y-auto">
							{plan.map((item) => (
								<li
									key={`${item.kind}:${item.name}`}
									className="flex items-center gap-2 rounded border border-border/60 px-2 py-1 text-sm"
								>
									<ActionTag action={item.action} />
									<span className="text-xs text-muted-foreground">{restoreKindLabels[item.kind]}</span>
									<span className="min-w-0 flex-1 truncate" title={item.name}>
										{item.name}
									</span>
									{item.reason ? <span className="text-xs text-destructive">{item.reason}</span> : null}
								</li>
							))}
						</ul>
					) : null}
					{restore.data ? (
						<div className="rounded-md border border-border bg-secondary/40 px-3 py-2 text-sm">
							<CountLine
								label="结果"
								value={`新建 ${restore.data.filter((item) => item.status === "created").length} · 覆盖 ${
									restore.data.filter((item) => item.status === "updated").length
								} · 失败 ${restore.data.filter((item) => item.status === "failed").length} · 跳过 ${
									restore.data.filter((item) => item.status === "skipped").length
								}`}
							/>
						</div>
					) : null}
					{restore.data ? (
						<ul className="max-h-48 space-y-1 overflow-y-auto">
							{restore.data.map((item) => (
								<li
									key={`${item.kind}:${item.name}`}
									className="flex items-center gap-2 rounded border border-border/60 px-2 py-1 text-sm"
								>
									<Tag variant={item.status === "failed" ? "destructive" : "secondary"}>
										{outcomeLabels[item.status]}
									</Tag>
									<span className="text-xs text-muted-foreground">{restoreKindLabels[item.kind]}</span>
									<span className="min-w-0 flex-1 truncate" title={item.name}>
										{item.name}
									</span>
									{item.message ? <span className="text-xs text-destructive">{item.message}</span> : null}
								</li>
							))}
						</ul>
					) : null}
				</DialogBody>
				<DialogFooter>
					<Button variant={restore.data ? "default" : "ghost"} onClick={close}>
						{restore.data ? "完成" : "取消"}
					</Button>
					{restore.data ? null : (
						<Button
							disabled={
								!parsed?.backup || existingLoading || Boolean(existingError) || plan.length === 0 || restore.isPending
							}
							onClick={() =>
								restore.mutate(undefined, {
									onSuccess: (outcomes) => {
										const failed = outcomes.filter((item) => item.status === "failed").length;
										const skipped = outcomes.filter((item) => item.status === "skipped").length;
										const done = outcomes.length - failed - skipped;
										// 引用缺失被跳过不算失败;只有服务端真的拒写才用错误提示。
										if (failed === 0 && skipped === 0) toast.success(`已恢复 ${done} 项配置`);
										else if (failed === 0) toast.success(`已恢复 ${done} 项配置，跳过 ${skipped} 项`);
										else toast.error(`恢复 ${done} 项，失败 ${failed} 项，跳过 ${skipped} 项`);
										void client.invalidateQueries();
									},
									onError: (error) => toast.error(toApiError(error).message),
								})
							}
						>
							<Upload className="size-3.5" /> {restore.isPending ? "恢复中…" : "确认恢复"}
						</Button>
					)}
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
