import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { BellRing, Pencil, Plus, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { ActionIconButton } from "#/components/ui/action-button";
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
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import { Textarea } from "#/components/ui/textarea";
import { useHasPerm } from "#/hooks/use-perms";
import { type NoticeTemplate, type NoticeTemplateInput, noticeTemplateApi } from "#/lib/api/admin";
import { toastApiError } from "#/lib/api/error";
import { NOTICE_LEVELS, noticeLevelOf } from "#/lib/notice-levels";

const NOTICE_LEVEL_OPTIONS = NOTICE_LEVELS.map((item) => {
	const Icon = item.Icon;
	return { value: item.value, label: item.label, icon: <Icon className={item.tone} /> };
});

import { NOTICE_BODY_MAX, NOTIFICATION_TITLE_MAX } from "#/lib/notification-status";

const EMPTY_FORM: NoticeTemplateInput = {
	code: "",
	name: "",
	title: "",
	body: "",
	path: "",
	level: "info",
	remark: "",
	status: 1,
};

/** 通知模板管理：维护公告 / 站内信模板，供发通知时快速填充。 */
export function NoticeTemplatesPage() {
	const queryClient = useQueryClient();
	const canAdd = useHasPerm("sys:notice_template:add");
	const canEdit = useHasPerm("sys:notice_template:edit");
	const canRemove = useHasPerm("sys:notice_template:remove");
	const [keyword, setKeyword] = useState("");
	const [formOpen, setFormOpen] = useState(false);
	const [editing, setEditing] = useState<NoticeTemplate | null>(null);
	const [form, setForm] = useState<NoticeTemplateInput>(EMPTY_FORM);
	const [deleting, setDeleting] = useState<NoticeTemplate | null>(null);

	const listQuery = useQuery(noticeTemplateApi.list.queryOptions({ keyword: keyword.trim() || undefined }));
	const rows = listQuery.data ?? [];
	const invalidate = () => queryClient.invalidateQueries(noticeTemplateApi.pathFilter());

	const save = useMutation({
		...noticeTemplateApi.create.mutationOptions(),
		onSuccess: async () => {
			await invalidate();
			toast.success("模板已创建");
			setFormOpen(false);
		},
		onError: toastApiError,
	});
	const update = useMutation({
		...noticeTemplateApi.update.mutationOptions(),
		onSuccess: async () => {
			await invalidate();
			toast.success("模板已保存");
			setFormOpen(false);
		},
		onError: toastApiError,
	});
	const remove = useMutation({
		...noticeTemplateApi.remove.mutationOptions(),
		onSuccess: async () => {
			await invalidate();
			toast.success("模板已删除");
			setDeleting(null);
		},
		onError: toastApiError,
	});

	useEffect(() => {
		if (!formOpen) return;
		if (editing) {
			setForm({
				code: editing.code,
				name: editing.name,
				title: editing.title,
				body: editing.body,
				path: editing.path,
				level: editing.level,
				remark: editing.remark,
				status: editing.status,
			});
		} else {
			setForm(EMPTY_FORM);
		}
	}, [formOpen, editing]);

	function openCreate() {
		setEditing(null);
		setForm(EMPTY_FORM);
		setFormOpen(true);
	}
	function openEdit(row: NoticeTemplate) {
		setEditing(row);
		setFormOpen(true);
	}
	function submit() {
		if (!form.code.trim() || !form.name.trim() || !form.title.trim()) {
			toast.error("模板编码、名称和标题不能为空");
			return;
		}
		const payload = { ...form, code: form.code.trim(), name: form.name.trim(), title: form.title.trim() };
		if (editing) update.mutate({ id: editing.id, input: payload });
		else save.mutate(payload);
	}

	return (
		<PageFrame>
			<PageHeader
				title="通知模板"
				description="维护公告 / 站内信模板；在「我的通知 ▸ 发通知」里选择模板即可填充标题、正文、跳转路径与类型。"
				actions={
					<div className="flex items-center gap-2">
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<Button size="sm" onClick={openCreate}>
								<Plus className="size-3.5" /> 新增模板
							</Button>
						) : null}
					</div>
				}
			/>

			<Card className="p-4">
				<CardHeader className="p-0">
					<CardTitle className="flex items-center gap-2">
						<BellRing className="size-4 text-hue-blue-fg" /> 模板清单
					</CardTitle>
				</CardHeader>
				<CardContent className="space-y-3 p-0 pt-3">
					<Input
						value={keyword}
						onChange={(event) => setKeyword(event.target.value)}
						placeholder="搜索编码 / 名称 / 标题…"
						className="h-8 max-w-sm text-xs"
					/>
					{listQuery.isPending ? (
						<SkeletonList rows={4} avatar={false} />
					) : rows.length === 0 ? (
						<div className="rounded-md border border-dashed border-border px-4 py-10 text-center text-sm text-muted-foreground">
							还没有通知模板
						</div>
					) : (
						<div className="divide-y divide-border rounded-md border border-border">
							{rows.map((row) => (
								<div key={row.id} className="flex items-start justify-between gap-4 px-3 py-3">
									<div className="min-w-0 space-y-1">
										<div className="flex flex-wrap items-center gap-2">
											<span className="text-sm font-medium">{row.name}</span>
											<Tag variant="outline" className="font-mono text-xs">
												{row.code}
											</Tag>
											<Tag variant="secondary" className="text-xs">
												{noticeLevelOf(row.level).label}
											</Tag>
											{row.status === 1 ? null : (
												<Tag variant="outline" className="text-xs text-muted-foreground">
													已停用
												</Tag>
											)}
										</div>
										<p className="truncate text-xs text-muted-foreground">
											{row.title}
											{row.path ? ` · ${row.path}` : ""}
										</p>
									</div>
									<div className="flex shrink-0 items-center gap-1">
										{canEdit ? (
											<ActionIconButton label="编辑模板" onClick={() => openEdit(row)}>
												<Pencil className="size-3.5" />
											</ActionIconButton>
										) : null}
										{canRemove ? (
											<ActionIconButton label="删除模板" tone="danger" onClick={() => setDeleting(row)}>
												<Trash2 className="size-3.5" />
											</ActionIconButton>
										) : null}
									</div>
								</div>
							))}
						</div>
					)}
				</CardContent>
			</Card>

			<Dialog
				open={formOpen}
				onOpenChange={(next) => (save.isPending || update.isPending ? undefined : setFormOpen(next))}
			>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
					<DialogHeader>
						<DialogTitle>{editing ? "编辑通知模板" : "新增通知模板"}</DialogTitle>
						<DialogDescription>模板只保存预填内容，不会直接发送通知。</DialogDescription>
					</DialogHeader>
					<DialogBody className="space-y-1">
						<DetailRow label="模板编码" align="center">
							<Input
								value={form.code}
								onChange={(event) => setForm({ ...form, code: event.target.value })}
								placeholder="如 task_due_reminder"
								className="h-8 font-mono text-xs"
							/>
						</DetailRow>
						<DetailRow label="模板名称" align="center">
							<Input
								value={form.name}
								onChange={(event) => setForm({ ...form, name: event.target.value })}
								placeholder="给管理员看的名称"
								className="h-8 text-xs"
							/>
						</DetailRow>
						<DetailRow label="通知标题" align="center">
							<Input
								value={form.title}
								maxLength={NOTIFICATION_TITLE_MAX}
								onChange={(event) => setForm({ ...form, title: event.target.value })}
								className="h-8 text-xs"
							/>
						</DetailRow>
						<DetailRow label="正文">
							<Textarea
								value={form.body}
								maxLength={NOTICE_BODY_MAX}
								onChange={(event) => setForm({ ...form, body: event.target.value })}
								rows={3}
								className="min-h-16 text-xs"
							/>
						</DetailRow>
						<DetailRow label="跳转路径" align="center">
							<Input
								value={form.path}
								onChange={(event) => setForm({ ...form, path: event.target.value })}
								placeholder="/task-close"
								className="h-8 font-mono text-xs"
							/>
						</DetailRow>
						<DetailRow label="通知类型" align="center">
							<Select
								items={NOTICE_LEVEL_OPTIONS}
								value={form.level}
								onValueChange={(value) => setForm({ ...form, level: value as NoticeTemplateInput["level"] })}
							>
								<SelectTrigger size="sm" className="w-full">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{NOTICE_LEVELS.map((item) => (
										<SelectItem key={item.value} value={item.value}>
											{item.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</DetailRow>
						<DetailRow label="备注" align="center">
							<Input
								value={form.remark}
								onChange={(event) => setForm({ ...form, remark: event.target.value })}
								className="h-8 text-xs"
							/>
						</DetailRow>
						<DetailRow label="启用" align="center">
							<Switch
								checked={form.status === 1}
								onCheckedChange={(checked) => setForm({ ...form, status: checked ? 1 : 0 })}
							/>
						</DetailRow>
					</DialogBody>
					<DialogFooter>
						<Button variant="ghost" onClick={() => setFormOpen(false)} disabled={save.isPending || update.isPending}>
							取消
						</Button>
						<Button onClick={submit} loading={save.isPending || update.isPending}>
							保存
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>

			<ConfirmDialog
				open={deleting !== null}
				onOpenChange={(next) => (next ? undefined : setDeleting(null))}
				title="删除通知模板"
				description={`确定删除「${deleting?.name ?? ""}」吗？`}
				isPending={remove.isPending}
				onConfirm={() => deleting && remove.mutate(deleting.id)}
			/>
		</PageFrame>
	);
}
