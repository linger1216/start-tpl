import { useQuery } from "@tanstack/react-query";
import { TaskFilePreviewDialog } from "#/components/modules/task-close/task-file-preview-dialog";
import { taskClose } from "#/lib/api/task-close";

/** Excel 模板上传后的在线预览；复用项目文件预览器的 XLSX 渲染链路。 */
export function TaskReportExcelTemplatePreview({
	fileId,
	fileName,
	open,
	onOpenChange,
}: {
	fileId: string;
	fileName: string;
	open: boolean;
	onOpenChange: (next: boolean) => void;
}) {
	const urlQuery = useQuery({
		...taskClose.reportFileUrl.queryOptions({ fileId }),
		enabled: open && Boolean(fileId),
	});
	const url = urlQuery.data?.url ?? null;
	const previewName = urlQuery.data?.originName ?? fileName;
	return (
		<TaskFilePreviewDialog
			open={open}
			onOpenChange={onOpenChange}
			url={url}
			fileId={fileId}
			name={previewName}
			title={fileName}
			description="Excel 工作簿模板预览"
			loading="正在加载预览…"
			error={urlQuery.isError ? "无法获取文件预览地址。" : undefined}
		/>
	);
}
