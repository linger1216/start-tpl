import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowDownToLine, FileDown, Plus } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { DICT_EXCEL_COLUMNS } from "#/components/modules/settings/dictionary/excel";
import { USER_IMPORT_FIELDS } from "#/components/modules/settings/users/excel";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "#/components/ui/card";
import { DetailRow } from "#/components/ui/detail-row";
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
import { RefreshButton } from "#/components/ui/refresh-button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import { EXPORT_RESOURCE_LABELS, type ExportResource, type ExportTask, exportTaskApi } from "#/lib/api/admin";
import { toastApiError } from "#/lib/api/error";
import { writeTemplate } from "#/lib/excel";
import { formatBytes } from "#/lib/format";
import { formatLocalMinute } from "#/lib/time";

const RESOURCE_OPTIONS = (Object.keys(EXPORT_RESOURCE_LABELS) as ExportResource[]).map((key) => ({
	value: key,
	label: EXPORT_RESOURCE_LABELS[key],
}));

const IMPORT_TEMPLATES = [
	{
		key: "users",
		name: "用户导入模板",
		description: "一行 = 一个账号；姓名、邮箱、初始密码为必填，角色 / 部门用顿号分隔。",
		fields: USER_IMPORT_FIELDS.map((field) => ({ key: field.key, label: field.label, width: field.width })),
		fileName: "用户导入模板",
	},
	{
		key: "dicts",
		name: "字典导入模板",
		description: "一行 = 一个字典项；字典编码相同的行会归到同一个字典，已有取值跳过。",
		fields: DICT_EXCEL_COLUMNS.map((field) => ({ key: field.key, label: field.label, width: field.width })),
		fileName: "字典导入模板",
	},
];

const STATUS_META: Record<ExportTask["taskStatus"], { label: string; className: string }> = {
	success: { label: "已完成", className: "border-transparent bg-success-soft text-success-fg" },
	failed: { label: "失败", className: "border-transparent bg-destructive/10 text-destructive" },
};

/** 设置 ▸ 导入导出：导入模板下载中心 + 异步导出任务中心。 */
export function SettingsTransferPage() {
	const queryClient = useQueryClient();
	const canExport = useHasPerm("sys:transfer:export");
	const canRemove = useHasPerm("sys:transfer:remove");
	const [keyword, setKeyword] = useState("");
	const [createOpen, setCreateOpen] = useState(false);
	const [form, setForm] = useState<{ name: string; resource: ExportResource; filterKeyword: string }>({
		name: "",
		resource: "users",
		filterKeyword: "",
	});
	const [deleting, setDeleting] = useState<ExportTask | null>(null);
	const [downloadingId, setDownloadingId] = useState<string | null>(null);

	const listQuery = useQuery(
		exportTaskApi.page.queryOptions({ keyword: keyword.trim() || undefined, page: 1, pageSize: 50 }),
	);
	const rows = listQuery.data?.rows ?? [];
	const invalidate = () => queryClient.invalidateQueries(exportTaskApi.pathFilter());

	const create = useMutation({
		...exportTaskApi.create.mutationOptions(),
		onSuccess: async (task) => {
			await invalidate();
			if (task.taskStatus === "failed") {
				toast.error("导出失败", { description: task.errorMessage || "请检查对象存储配置" });
			} else {
				toast.success("导出文件已生成");
			}
			setCreateOpen(false);
		},
		onError: toastApiError,
	});
	const remove = useMutation({
		...exportTaskApi.remove.mutationOptions(),
		onSuccess: async () => {
			await invalidate();
			toast.success("导出任务已删除");
			setDeleting(null);
		},
		onError: toastApiError,
	});
	const download = useMutation({
		...exportTaskApi.download.mutationOptions(),
		onMutate: (id) => setDownloadingId(id),
		onSettled: () => setDownloadingId(null),
		onSuccess: (data) => {
			const anchor = document.createElement("a");
			anchor.href = data.url;
			anchor.rel = "noreferrer";
			anchor.click();
		},
		onError: toastApiError,
	});

	async function downloadImportTemplate(template: (typeof IMPORT_TEMPLATES)[number]) {
		try {
			await writeTemplate({
				columns: template.fields,
				fileName: template.fileName,
				sheetName: "模板",
			});
		} catch (error) {
			toast.error("模板下载失败", { description: error instanceof Error ? error.message : String(error) });
		}
	}

	function openCreate() {
		const defaultName = `${EXPORT_RESOURCE_LABELS[form.resource]}导出-${new Date().toLocaleDateString("zh-CN")}`;
		setForm({ name: defaultName, resource: form.resource, filterKeyword: "" });
		setCreateOpen(true);
	}

	function submitCreate() {
		if (!form.name.trim()) {
			toast.error("请填写任务名称");
			return;
		}
		const filters: Record<string, string> = {};
		if (form.resource === "logs" && form.filterKeyword.trim()) filters.keyword = form.filterKeyword.trim();
		create.mutate({ name: form.name.trim(), resource: form.resource, filters });
	}

	return (
		<PageFrame>
			<PageHeader
				title="导入导出"
				description="统一下载各模块的 Excel 导入模板，并在这里发起 / 跟踪异步导出任务；导出文件落在对象存储，完成后可随时下载。"
				actions={<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />}
			/>

			<Card className="p-4">
				<CardHeader className="p-0">
					<CardTitle className="flex items-center gap-2">
						<FileDown className="size-4 text-hue-teal-fg" /> 导入模板下载中心
					</CardTitle>
				</CardHeader>
				<CardContent className="grid gap-3 p-0 pt-3 md:grid-cols-2">
					{IMPORT_TEMPLATES.map((template) => (
						<div
							key={template.key}
							className="flex items-center justify-between gap-3 rounded-md border border-border px-3 py-3"
						>
							<div className="min-w-0 space-y-1">
								<p className="text-sm font-medium">{template.name}</p>
								<p className="text-xs leading-relaxed text-muted-foreground">{template.description}</p>
								<p className="text-xs text-muted-foreground">
									{template.fields.length} 列 · {template.fields.map((field) => field.label).join(" / ")}
								</p>
							</div>
							<Button size="sm" variant="outline" onClick={() => void downloadImportTemplate(template)}>
								<ArrowDownToLine className="size-3.5" /> 下载
							</Button>
						</div>
					))}
				</CardContent>
			</Card>

			<Card className="p-4">
				<CardHeader className="flex flex-row items-center justify-between gap-3 p-0">
					<CardTitle className="flex items-center gap-2">
						<ArrowDownToLine className="size-4 text-hue-blue-fg" /> 导出任务中心
					</CardTitle>
					<div className="flex flex-wrap items-center gap-2">
						<Input
							value={keyword}
							onChange={(event) => setKeyword(event.target.value)}
							placeholder="搜索任务名称 / 资源…"
							className="h-8 w-44 text-xs"
						/>
						{canExport ? (
							<Button size="sm" onClick={openCreate}>
								<Plus className="size-3.5" /> 新建导出
							</Button>
						) : null}
					</div>
				</CardHeader>
				<CardContent className="space-y-3 p-0 pt-3">
					{listQuery.isPending ? (
						<SkeletonList rows={4} avatar={false} />
					) : rows.length === 0 ? (
						<div className="rounded-md border border-dashed border-border px-4 py-10 text-center text-sm text-muted-foreground">
							还没有导出任务
						</div>
					) : (
						<div className="divide-y divide-border rounded-md border border-border">
							{rows.map((task) => {
								const meta = STATUS_META[task.taskStatus];
								return (
									<div key={task.id} className="flex items-start justify-between gap-4 px-3 py-3">
										<div className="min-w-0 space-y-1">
											<div className="flex flex-wrap items-center gap-2">
												<span className="text-sm font-medium">{task.name}</span>
												<Tag className={meta.className}>{meta.label}</Tag>
												<Tag variant="outline" className="text-xs">
													{EXPORT_RESOURCE_LABELS[task.resource]}
												</Tag>
											</div>
											<p className="text-xs text-muted-foreground">
												{task.createdAt ? `创建于 ${formatLocalMinute(task.createdAt)}` : ""}
												{task.fileName ? ` · ${task.fileName}` : ""}
												{task.fileSize > 0 ? ` · ${formatBytes(task.fileSize)}` : ""}
											</p>
											{task.errorMessage ? <p className="text-xs text-destructive">{task.errorMessage}</p> : null}
										</div>
										<div className="flex shrink-0 items-center gap-2">
											{task.taskStatus === "success" ? (
												<Button
													size="xs"
													variant="outline"
													loading={downloadingId === task.id}
													onClick={() => download.mutate(task.id)}
												>
													下载
												</Button>
											) : null}
											{canRemove ? (
												<ActionButton tone="danger" onClick={() => setDeleting(task)}>
													删除
												</ActionButton>
											) : null}
										</div>
									</div>
								);
							})}
						</div>
					)}
				</CardContent>
			</Card>

			<Dialog open={createOpen} onOpenChange={(next) => (create.isPending ? undefined : setCreateOpen(next))}>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-lg`}>
					<DialogHeader>
						<DialogTitle>新建导出任务</DialogTitle>
						<DialogDescription>后台生成 Excel 并存入对象存储；可离开页面稍后回来下载。</DialogDescription>
					</DialogHeader>
					<DialogBody className="space-y-2">
						<DetailRow label="导出资源" align="center">
							<Select
								items={RESOURCE_OPTIONS}
								value={form.resource}
								onValueChange={(value) =>
									setForm({
										...form,
										resource: value as ExportResource,
										name: `${EXPORT_RESOURCE_LABELS[value as ExportResource]}导出-${new Date().toLocaleDateString("zh-CN")}`,
									})
								}
							>
								<SelectTrigger size="sm" className="w-full">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{RESOURCE_OPTIONS.map((item) => (
										<SelectItem key={item.value} value={item.value}>
											{item.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</DetailRow>
						<DetailRow label="任务名称" align="center">
							<Input
								value={form.name}
								onChange={(event) => setForm({ ...form, name: event.target.value })}
								className="h-8 text-xs"
							/>
						</DetailRow>
						{form.resource === "logs" ? (
							<DetailRow label="日志关键字" align="center" hint="留空导出最近审计日志（最多 5000 条）">
								<Input
									value={form.filterKeyword}
									onChange={(event) => setForm({ ...form, filterKeyword: event.target.value })}
									className="h-8 text-xs"
								/>
							</DetailRow>
						) : null}
					</DialogBody>
					<DialogFooter>
						<Button variant="ghost" onClick={() => setCreateOpen(false)} disabled={create.isPending}>
							取消
						</Button>
						<Button onClick={submitCreate} loading={create.isPending}>
							创建任务
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>

			<ConfirmDialog
				open={deleting !== null}
				onOpenChange={(next) => (next ? undefined : setDeleting(null))}
				title="删除导出任务"
				description={`确定删除「${deleting?.name ?? ""}」及其导出文件吗？`}
				isPending={remove.isPending}
				onConfirm={() => deleting && remove.mutate(deleting.id)}
			/>
		</PageFrame>
	);
}
