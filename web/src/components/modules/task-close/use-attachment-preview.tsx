import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Download } from "lucide-react";
import { useState } from "react";
import { TaskFilePreviewDialog } from "#/components/modules/task-close/task-file-preview-dialog";
import { Button } from "#/components/ui/button";
import { toastApiError } from "#/lib/api/error";
import { taskClose } from "#/lib/api/task-close";
import { formatBytes } from "#/lib/format";
import type { TaskAttachment } from "#/lib/task/payload";

/**
 * 任务附件的预览 / 下载弹窗。
 *
 * 地址**现签**(`taskClose.attachmentUrl`,只放行挂在本任务上的文件),拿到地址后
 * 一律交给 FileViewer 按后缀分流(Office / PDF / 图片 / 文本 / 压缩包……),
 * 不支持的类型它自己给提示,这里再兜一层「新标签打开 / 下载」。
 * 下载走 `download:true` 的预签名地址(带 `Content-Disposition`,按原始文件名存盘)。
 */
function TaskAttachmentPreview({
	taskId,
	attachment,
	open,
	onOpenChange,
}: {
	taskId: string;
	attachment: TaskAttachment | null;
	open: boolean;
	onOpenChange: (next: boolean) => void;
}) {
	const queryClient = useQueryClient();
	const [downloading, setDownloading] = useState(false);
	const fileId = attachment?.id ?? "";
	const urlOptions = (next: { fileId: string; download?: boolean }) =>
		taskClose.attachmentUrl.queryOptions({ taskId, ...next });

	const urlQuery = useQuery({
		...urlOptions({ fileId }),
		enabled: open && Boolean(attachment),
	});
	const url = urlQuery.data?.url ?? null;
	async function download() {
		if (!attachment) return;
		setDownloading(true);
		try {
			const result = await queryClient.fetchQuery(urlOptions({ fileId: attachment.id, download: true }));
			const anchor = document.createElement("a");
			anchor.href = result.url;
			anchor.rel = "noreferrer";
			anchor.click();
		} catch (error) {
			toastApiError(error);
		} finally {
			setDownloading(false);
		}
	}

	return (
		<TaskFilePreviewDialog
			open={open}
			onOpenChange={onOpenChange}
			url={url}
			fileId={attachment?.id ?? ""}
			name={attachment?.name ?? ""}
			title={attachment?.name ?? "附件"}
			description={attachment && Number.isFinite(attachment.size) ? formatBytes(attachment.size) : ""}
			loading="正在取地址…"
			error={urlQuery.isError ? "取不到地址。" : undefined}
			footerExtra={
				<Button disabled={downloading || !attachment} onClick={() => void download()}>
					<Download className="size-3.5" />
					{downloading ? "准备中…" : "下载"}
				</Button>
			}
		/>
	);
}

/**
 * 附件预览弹窗的**成套件** —— 状态机 + 弹窗本身,一处给全。
 *
 * 之前只收编了状态机(`value` / `open` / `preview` / `onOpenChange`),弹窗还得每个调用点各写一遍
 * `taskId` / `attachment` / `open` / `onOpenChange` 四个 prop(5 处逐字相同)。现在 hook 直接吐出
 * 可渲染的 `dialog`,调用点只写 `{preview.dialog}`。
 *
 * `taskId` 为空 → 不渲染弹窗(只读预览签不出地址,也没有可点的附件)。
 */
export function useAttachmentPreview<T extends TaskAttachment>(taskId?: string) {
	const [value, setValue] = useState<T | null>(null);
	const open = value !== null;
	const onOpenChange = (next: boolean) => {
		if (!next) setValue(null);
	};
	return {
		/** 正在预览的附件(`null` = 没开) */
		value,
		/** 打开某个附件的预览 */
		preview: (next: T) => setValue(next),
		/** 预览弹窗 —— 直接渲染它 */
		dialog: taskId ? (
			<TaskAttachmentPreview taskId={taskId} attachment={value} open={open} onOpenChange={onOpenChange} />
		) : null,
	};
}
