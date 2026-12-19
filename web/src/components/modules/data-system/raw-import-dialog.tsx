import { useMutation } from "@tanstack/react-query";
import { Download, FileSpreadsheet } from "lucide-react";
import { type CSSProperties, useState } from "react";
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
import { type DataSource, dataApi } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { writeTemplate } from "#/lib/excel";
import { cn } from "#/lib/utils";

/**
 * 导入原始数据的 Excel 对话框。
 *
 * **覆盖还是追加由用户当场选** —— 没有全局默认:整体更新台账用覆盖,分批导入用追加。
 * 选好的模式随文件一起提交,后端在一个事务里落库。
 */
export function RawImportDialog({
	source,
	onClose,
	onDone,
}: {
	source: DataSource;
	onClose: () => void;
	onDone: () => void;
}) {
	const [file, setFile] = useState<File | null>(null);
	const [replace, setReplace] = useState(true);
	const [error, setError] = useState<string | null>(null);
	const [progress, setProgress] = useState(0);
	/** 下载模板:表头就是数据源的有效列,并落在配置的「表头行」上。 */
	async function downloadTemplate() {
		await writeTemplate({
			columns: source.config.fields.map((field) => ({ key: field.key, label: field.label, width: 20 })),
			fileName: `${source.name}-导入模板`,
			sheetName: source.config.excel?.sheet ?? "",
			headerRow: source.config.excel?.headerRow ?? 1,
		});
	}

	const upload = useMutation({
		...dataApi.rawImport.mutationOptions(),
		onSuccess: (result) => {
			toast.success(
				result.replaced > 0
					? `已覆盖 ${result.replaced} 行，导入 ${result.inserted} 行`
					: `已导入 ${result.inserted} 行`,
			);
			onDone();
			onClose();
		},
		onError: (caught) => setError(toApiError(caught).message),
	});

	function startImport() {
		if (!file || upload.isPending) return;
		setError(null);
		setProgress(0);
		upload.mutate({ sourceId: source.id, file, replace, onProgress: setProgress });
	}

	const uploadPercent = Math.min(100, Math.max(0, progress));
	const uploadFailed = !upload.isPending && Boolean(error);
	const uploadDone = upload.isPending && uploadPercent >= 100;
	const showProgress = upload.isPending || uploadFailed;
	const progressStyle = { "--p": uploadPercent / 100 } as CSSProperties;
	const uploadTitle = uploadFailed
		? "导入失败"
		: uploadPercent === 0
			? "正在读取 Excel…"
			: uploadPercent >= 100
				? "服务端正在导入…"
				: "正在上传 Excel…";

	return (
		<Dialog open onOpenChange={(open) => !open && !upload.isPending && onClose()}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-lg`}>
				<DialogHeader className="shrink-0">
					<DialogTitle>导入原始数据</DialogTitle>
					<DialogDescription>
						按「{source.name}」的配置读入 {source.config.excel?.sheet} 工作表的每一行，不做治理。
					</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-4 pr-1">
					<div className="flex items-center justify-between gap-2">
						<span className="text-xs font-medium text-muted-foreground">Excel 文件</span>
						<Button type="button" variant="ghost" size="sm" onClick={downloadTemplate}>
							<Download className="size-3.5" /> 下载模板
						</Button>
					</div>
					<FileDropzone
						onFile={(picked) => {
							setError(null);
							setProgress(0);
							setFile(picked);
						}}
						fileName={file?.name ?? null}
						onClear={() => {
							setFile(null);
							setError(null);
							setProgress(0);
						}}
						accept=".xlsx"
						maxSizeMb={50}
						icon={<FileSpreadsheet className="size-5" />}
					/>
					<div className="space-y-2">
						<span className="text-xs font-medium text-muted-foreground">导入方式</span>
						<div className="grid gap-2 sm:grid-cols-2">
							<ModeCard
								active={replace}
								title="覆盖"
								description="先清空该数据源已有的原始数据，再写入本文件。"
								onClick={() => setReplace(true)}
							/>
							<ModeCard
								active={!replace}
								title="追加"
								description="保留已有数据，把本文件的行追加到后面。"
								onClick={() => setReplace(false)}
							/>
						</div>
					</div>
					<p className="text-xs text-muted-foreground">
						文件里的表头行要与数据源配置一致（第 {source.config.excel?.headerRow} 行）。
					</p>
					{showProgress ? (
						<section
							className={cn("ux u075 u075-inline", uploadDone && "is-done", uploadFailed && "is-bad")}
							aria-label="导入进度"
						>
							<div className="u075-pan">
								<div className="u075-hd">
									<span className="u075-ring" style={progressStyle} aria-hidden="true">
										<svg viewBox="0 0 38 38" aria-hidden="true">
											<circle className="t" cx="19" cy="19" r="16" />
											<circle className="p" cx="19" cy="19" r="16" pathLength="100" />
										</svg>
										<i>
											<svg viewBox="0 0 18 18" aria-hidden="true">
												<path d="M4 9.4l3.2 3.2L14 5.6" />
											</svg>
										</i>
									</span>
									<span className="u075-ht" aria-live="polite">
										<b>{uploadTitle}</b>
										<small>{file?.name ? `${file.name} · ${uploadPercent}%` : `${uploadPercent}%`}</small>
									</span>
								</div>
								<div className="u075-body">
									<ul>
										<li className={cn("u075-f", uploadDone && "ok", uploadFailed && "bad")}>
											<span className="u075-ic" aria-hidden="true">
												XLSX
											</span>
											<span className="u075-fx">
												<b>
													<span>{file?.name ?? "Excel 文件"}</span>
													<small>
														{uploadFailed ? `失败 · ${uploadPercent}%` : uploadDone ? "已上传" : `${uploadPercent}%`}
													</small>
												</b>
												<span
													className="u075-bar"
													role="progressbar"
													aria-label="导入进度"
													aria-valuemin={0}
													aria-valuemax={100}
													aria-valuenow={uploadPercent}
													style={progressStyle}
												>
													<i />
												</span>
											</span>
											<span className="u075-st">
												{uploadFailed ? (
													<button type="button" className="u075-retry" aria-label="重试导入" onClick={startImport}>
														<svg viewBox="0 0 16 16" aria-hidden="true">
															<path d="M13 8a5 5 0 1 1-1.5-3.6M13 2.5v2.5h-2.5" />
														</svg>
													</button>
												) : (
													<svg viewBox="0 0 18 18" aria-hidden="true">
														<path d="M4 9.4l3.2 3.2L14 5.6" />
													</svg>
												)}
											</span>
										</li>
									</ul>
								</div>
							</div>
						</section>
					) : null}
					{error ? (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					) : null}
				</DialogBody>
				<DialogFooter>
					<Button variant="ghost" onClick={onClose} disabled={upload.isPending}>
						取消
					</Button>
					<Button disabled={!file || upload.isPending} onClick={startImport}>
						{upload.isPending
							? uploadPercent >= 100
								? "服务端处理中…"
								: `上传中 ${uploadPercent}%`
							: uploadFailed
								? "重试导入"
								: "开始导入"}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

function ModeCard({
	active,
	title,
	description,
	onClick,
}: {
	active: boolean;
	title: string;
	description: string;
	onClick: () => void;
}) {
	return (
		<button
			type="button"
			onClick={onClick}
			aria-pressed={active}
			className={cn(
				"rounded-md border p-3 text-left transition-colors",
				active
					? "border-primary/45 bg-primary/5 ring-1 ring-primary/15"
					: "border-border hover:border-border-strong hover:bg-muted/40",
			)}
		>
			<span className="block text-sm font-medium">{title}</span>
			<span className="mt-0.5 block text-xs text-muted-foreground">{description}</span>
		</button>
	);
}
