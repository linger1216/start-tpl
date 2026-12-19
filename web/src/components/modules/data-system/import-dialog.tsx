import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";
import { FileDropzone } from "#/components/modules/shared/file-dropzone";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { Alert } from "#/components/ui/alert";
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
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "#/components/ui/table";
import { type DataPipeline, dataApi, type ImportPreview } from "#/lib/api/data-system";
import { toApiError, trpcErrorCode } from "#/lib/api/error";
import { fieldValueText } from "./editor-kit";
import { FieldProvenance } from "./provenance";

const previewPageSize = 20;

function PreviewTable<T>({
	title,
	rows,
	headings,
	renderRow,
}: {
	title: string;
	rows: T[];
	headings: string[];
	renderRow: (row: T, index: number) => ReactNode;
}) {
	const [page, setPage] = useState(1);
	const start = (page - 1) * previewPageSize;
	return (
		<section className="space-y-2">
			<h3 className="text-sm font-medium">
				{title}（{rows.length.toLocaleString()}）
			</h3>
			<div className="rounded-md border border-border">
				<Table>
					<TableHeader>
						<TableRow>
							{headings.map((heading) => (
								<TableHead key={heading}>{heading}</TableHead>
							))}
						</TableRow>
					</TableHeader>
					<TableBody>
						{rows.slice(start, start + previewPageSize).map((row, index) => renderRow(row, start + index))}
					</TableBody>
				</Table>
			</div>
			{rows.length > previewPageSize ? (
				<PaginationControl page={page} pageSize={previewPageSize} total={rows.length} onPageChange={setPage} />
			) : null}
		</section>
	);
}

function PreviewResults({ preview }: { preview: ImportPreview }) {
	const changes = preview.changes ?? [];
	const issues = preview.issues ?? [];
	const blocked = issues.filter((issue) => issue.blocking).length;
	return (
		<div className="space-y-4">
			<p className="text-sm text-muted-foreground" aria-live="polite">
				已读取 {preview.rowCount.toLocaleString()} 行，拟更新 {changes.length.toLocaleString()} 个字段。
			</p>
			{blocked ? <Alert variant="danger">有 {blocked} 个错误。请修正文件或治理配置后重新预览。</Alert> : null}
			{!blocked && !changes.length ? <Alert>当前没有可写入的字段变更。</Alert> : null}
			{changes.length ? (
				<PreviewTable
					title="拟变更"
					rows={changes}
					headings={["主体", "字段", "旧值", "新值", "来源"]}
					renderRow={(change) => (
						<TableRow key={JSON.stringify([change.subjectId, change.fieldKey])}>
							<TableCell className="max-w-40 whitespace-normal wrap-break-word">{change.subjectName}</TableCell>
							<TableCell className="max-w-36 whitespace-normal wrap-break-word">{change.fieldKey}</TableCell>
							<TableCell className="max-w-48 whitespace-normal wrap-break-word">
								{fieldValueText(change.beforePresent ? change.before : undefined)}
							</TableCell>
							<TableCell className="max-w-48 whitespace-normal wrap-break-word">
								{fieldValueText(change.value)}
							</TableCell>
							<TableCell className="max-w-56 whitespace-normal">
								<FieldProvenance source={change.source} />
							</TableCell>
						</TableRow>
					)}
				/>
			) : null}
			{issues.length ? (
				<PreviewTable
					title="校验与跳过明细"
					rows={issues}
					headings={["行号", "字段", "处理", "原因"]}
					renderRow={(issue, index) => (
						<TableRow key={`${issue.code}-${index}`}>
							<TableCell>{issue.row ?? "—"}</TableCell>
							<TableCell className="max-w-40 whitespace-normal wrap-break-word">{issue.fieldKey || "—"}</TableCell>
							<TableCell>{issue.blocking ? "禁止确认" : "已跳过"}</TableCell>
							<TableCell className="max-w-96 whitespace-normal wrap-break-word">{issue.message}</TableCell>
						</TableRow>
					)}
				/>
			) : null}
		</div>
	);
}

export function PipelineImportDialog({ pipeline, onClose }: { pipeline: DataPipeline; onClose: () => void }) {
	const client = useQueryClient();
	const [file, setFile] = useState<File | null>(null);
	const [preview, setPreview] = useState<ImportPreview | null>(null);
	const [previewNumber, setPreviewNumber] = useState(0);
	const [fileError, setFileError] = useState<string | null>(null);
	const requestPreview = useMutation({
		...dataApi.importPreview.mutationOptions(pipeline.id),
		onSuccess: (result) => {
			setPreview(result);
			setPreviewNumber((number) => number + 1);
		},
	});
	const confirm = useMutation({
		...dataApi.confirmImport.mutationOptions(pipeline.id),
		onSuccess: async (result) => {
			await client.invalidateQueries({ queryKey: dataApi.subjects.queryKey });
			const created = result.createdSubjects ?? 0;
			const updated = `已更新 ${result.updatedSubjects} 个主体的 ${result.updatedFields} 个字段`;
			toast.success(created > 0 ? `${updated}，新建 ${created} 份档案` : updated);
			onClose();
		},
		onError: (error) => {
			if (trpcErrorCode(error) === "CONFLICT") setPreview(null);
		},
	});
	const busy = requestPreview.isPending || confirm.isPending;
	const confirmError = confirm.isError ? toApiError(confirm.error) : null;
	const stalePreview = trpcErrorCode(confirm.error) === "CONFLICT";
	const error =
		fileError ?? (requestPreview.isError ? toApiError(requestPreview.error).message : confirmError?.message);

	function selectFile(next: File | null) {
		requestPreview.reset();
		confirm.reset();
		setPreview(null);
		setFileError(next && !/\.xlsx$/i.test(next.name) ? "请选择 .xlsx 工作簿" : null);
		setFile(next && /\.xlsx$/i.test(next.name) ? next : null);
	}

	return (
		<Dialog open onOpenChange={(open) => !open && !busy && onClose()}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-5xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle>导入 Excel · {pipeline.name}</DialogTitle>
					<DialogDescription>预览将使用此治理配置下的所有启用映射。确认后才写入主体档案。</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-4 pr-1">
					<FileDropzone
						accept=".xlsx"
						maxSizeMb={5}
						fileName={file?.name}
						disabled={busy}
						onFile={selectFile}
						onClear={() => selectFile(null)}
					/>
					{error ? (
						<div role="alert">
							<Alert variant={stalePreview ? "warn" : "danger"}>
								{stalePreview ? "配置或档案已变化，请重新预览当前文件。" : error}
							</Alert>
						</div>
					) : null}
					{preview ? <PreviewResults key={previewNumber} preview={preview} /> : null}
				</DialogBody>
				<DialogFooter className="gap-2">
					<Button variant="ghost" disabled={busy} onClick={onClose}>
						取消
					</Button>
					<Button
						variant="outline"
						disabled={!file || busy}
						onClick={() => {
							if (!file) return;
							confirm.reset();
							setPreview(null);
							requestPreview.mutate(file);
						}}
					>
						{requestPreview.isPending ? "预览中…" : preview || stalePreview ? "重新预览" : "预览变更"}
					</Button>
					<Button
						disabled={!file || !preview?.canConfirm || busy}
						onClick={() => {
							if (file && preview?.canConfirm) confirm.mutate({ file, digest: preview.digest });
						}}
					>
						{confirm.isPending ? "写入中…" : "确认写入"}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
