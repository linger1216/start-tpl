import { useMutation } from "@tanstack/react-query";
import { Download, FileDown, FileUp, Info, TriangleAlert, X } from "lucide-react";
import { useRef, useState } from "react";
import { toast } from "sonner";
import { InfoTooltip } from "#/components/modules/task-close/info-tooltip";
import { ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { toastApiError } from "#/lib/api/error";
import { taskClose } from "#/lib/api/task-close";
import { isRecord } from "#/lib/task/json";
import { downloadReportWorkbook } from "#/lib/task/report-download";
import { MAX_REPORT_FILE_BYTES, type TaskReportSchema } from "#/lib/task/report-spec";

/**
 * 一次导入的结果。
 *
 * 采用**整批语义**:只要有失败行,`ok` 恒为 0(整批不落值),`failed` 是校验问题条数。
 * 不按「成功几行 / 失败几行」部分导入 —— 半份数据比没有更难排查。
 */
type ImportOutcome = { ok: number; failed: number; messages: string[] };

/**
 * Excel 导入 / 导出 —— 两种视角共用一个组件:
 * - `taskId`:任务详情里的填报(可导出当前数据);
 * - `reportId`:建任务前先拿模板填数据(只能下载模版 + 导入)。
 *
 * **交互**:「下载模版」拿到单行中文表头的模版;「文件导入」直接开系统文件框,
 * 选完即解析 —— 通过就落值并报「成功 N 条 · 失败 M 条」,有失败行则整批不落值并列出原因。
 * 文件内容只在当前请求内解析,不落库。
 *
 */
export function TaskReportExcel({
	taskId,
	reportId,
	schema,
	canEdit,
	disabled = false,
	onImport,
}: {
	taskId?: string;
	reportId?: string;
	schema: TaskReportSchema;
	canEdit: boolean;
	/** 填报正在保存 / 有别的动作在跑时挡下导出与导入 */
	disabled?: boolean;
	/** 导入成功后把解析结果交给调用方;只读视图(父任务汇总)不传 */
	onImport?: (value: unknown) => void;
}) {
	const inputRef = useRef<HTMLInputElement>(null);
	const [outcome, setOutcome] = useState<ImportOutcome | null>(null);
	const [pendingImport, setPendingImport] = useState<{ value: unknown; rows: number } | null>(null);

	/** 服务端只认一个:任务视角或模板视角(调用点保证传了其中之一) */
	const source = taskId ? { taskId } : { reportId: reportId ?? "" };
	const download = useMutation(
		taskClose.reportExcelDownload.mutationOptions({
			onSuccess: (result, variables) =>
				downloadReportWorkbook(
					result.fileBase64,
					result.fileName ?? (variables.templateOnly ? "填报模板.xlsx" : "填报数据.xlsx"),
				),
			onError: toastApiError,
		}),
	);
	const preview = useMutation(
		taskClose.reportExcelPreview.mutationOptions({
			onSuccess: (result) => {
				const rows = Array.isArray(result.value) ? result.value.length : result.value ? 1 : 0;
				// 失败以「校验问题条数」为准:OBJECT 的 issue.row 恒为 null,不能据此反推失败行数
				const failed = result.issues.length;
				const messages = result.issues.slice(0, 5).map((issue) => {
					const field = schema.fields.find((item) => item.id === issue.field)?.label ?? issue.field;
					return `${issue.excelRow ? `第 ${issue.excelRow} 行 · ` : ""}${field}${field ? ":" : ""}${issue.message}`;
				});
				const emptyObject =
					schema.kind === "OBJECT" && isRecord(result.value) && Object.keys(result.value).length === 0;
				const emptyTable = schema.kind === "TABLE" && Array.isArray(result.value) && result.value.length === 0;
				if ((failed === 0 || failed === 1) && (emptyObject || emptyTable)) {
					setOutcome({ ok: 0, failed: 1, messages: ["文件里没有可导入的数据。"] });
					setPendingImport(null);
					return;
				}
				// 整批语义:有失败行时成功条数必须显示 0,否则用户会误以为部分数据已导入
				setOutcome({ ok: failed > 0 ? 0 : rows, failed, messages });
				setPendingImport(failed === 0 ? { value: result.value, rows } : null);
			},
			onError: (error) => {
				setOutcome(null);
				toastApiError(error);
			},
		}),
	);

	const chooseFile = async (file: File | undefined) => {
		if (!file) return;
		if (file.size > MAX_REPORT_FILE_BYTES) {
			toast.error("文件不能超过 5 MB");
			return;
		}
		const bytes = new Uint8Array(await file.arrayBuffer());
		let raw = "";
		// 分块拼二进制串:整份 `String.fromCharCode(...bytes)` 在 5 MB 文件上会超出参数个数上限
		for (let offset = 0; offset < bytes.length; offset += 32768)
			raw += String.fromCharCode(...bytes.subarray(offset, offset + 32768));
		setOutcome(null);
		setPendingImport(null);
		preview.mutate({ ...source, fileBase64: btoa(raw) });
	};

	const columnOrder = schema.fields.map((field) => field.label).join(" / ");

	return (
		<div className={"space-y-1.5"}>
			<div className="flex flex-wrap items-center">
				<Button
					variant="ghost"
					size="sm"
					aria-label={"下载模版"}
					title={"下载模版"}
					disabled={download.isPending || disabled}
					onClick={() => download.mutate({ ...source, templateOnly: true })}
				>
					<Download className="size-3.5" />
					下载模版
				</Button>
				{taskId ? (
					<Button
						variant="ghost"
						size="sm"
						aria-label={"导出当前填报"}
						title={"导出填报"}
						disabled={download.isPending || disabled}
						onClick={() => download.mutate({ taskId, templateOnly: false })}
					>
						<FileDown className="size-3.5" />
						导出填报
					</Button>
				) : null}
				{canEdit ? (
					<Button
						variant="ghost"
						size="sm"
						aria-label={preview.isPending ? "解析中…" : "文件导入"}
						title={preview.isPending ? "解析中…" : "文件导入"}
						disabled={disabled || preview.isPending}
						onClick={() => inputRef.current?.click()}
					>
						<FileUp className="size-3.5" />
						{preview.isPending ? "解析中…" : "文件导入"}
					</Button>
				) : null}
				<Input
					ref={inputRef}
					type="file"
					accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
					className="hidden"
					onChange={(event) => {
						void chooseFile(event.target.files?.[0]);
						// 清空 value,否则连续选同一个文件不会触发 change
						event.target.value = "";
					}}
				/>
				{/* 列顺序用 info 图标承载:常驻一行太占位置 */}
				{schema.fields.length > 0 ? (
					<InfoTooltip
						icon={<Info className="size-3.5" />}
						label="列顺序"
						align="start"
						triggerClassName="inline-flex size-6 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-hover hover:text-foreground"
						contentClassName="max-w-72"
					>
						<span className="text-xs">列顺序:{columnOrder}</span>
					</InfoTooltip>
				) : null}
			</div>
			{outcome ? (
				<div className="relative space-y-1 rounded-md border border-border bg-secondary/40 p-2.5 pr-8 text-xs">
					{/* 导入结果是一次性反馈:给个 ×,看完就能收掉(不然常驻在界面上很吵) */}
					<ActionIconButton label="关闭导入结果" onClick={() => setOutcome(null)} className="absolute top-1 right-1">
						<X className="size-3" />
					</ActionIconButton>
					<div className="font-medium text-foreground">
						成功 <span className="text-success-fg">{outcome.ok}</span> 条 · 失败{" "}
						<span className={outcome.failed > 0 ? "text-danger" : "text-muted-foreground"}>{outcome.failed}</span> 条
					</div>
					{outcome.messages.map((message) => (
						<p key={message} className="flex items-start gap-1 text-danger">
							<TriangleAlert className="mt-0.5 size-3 shrink-0" />
							<span>{message}</span>
						</p>
					))}
					{outcome.failed > 0 ? <p className="text-muted-foreground">改好文件再选一次。</p> : null}
					{pendingImport ? (
						<div className="flex flex-wrap items-center gap-2 pt-1">
							<span className="text-muted-foreground">确认用这份导入结果替换当前内容？</span>
							<Button
								size="sm"
								disabled={disabled}
								onClick={() => {
									onImport?.(pendingImport.value);
									setOutcome({ ok: pendingImport.rows, failed: 0, messages: [] });
									setPendingImport(null);
								}}
							>
								确认导入
							</Button>
							<Button
								size="sm"
								variant="ghost"
								onClick={() => {
									setPendingImport(null);
									setOutcome(null);
								}}
							>
								取消
							</Button>
						</div>
					) : null}
				</div>
			) : null}
		</div>
	);
}
