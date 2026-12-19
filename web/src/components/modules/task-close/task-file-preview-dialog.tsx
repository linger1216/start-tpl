import { ExternalLink } from "lucide-react";
import type { ReactNode } from "react";
import { TaskFileViewer } from "#/components/modules/task-close/task-file-viewer";
import { Button, buttonVariants } from "#/components/ui/button";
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
import { SkeletonPreview } from "#/components/ui/skeleton";

/**
 * 任务文件在线预览弹窗(壳组件)。
 *
 * 职责边界:这里**不取地址、不判文件类型**,只负责标题 / 加载态 / 关闭与「新标签打开」:
 * - `url` 由调用方查询后传入,`loading` / `error` 也由调用方提供,避免组件内部再绑一套请求;
 * - 按后缀分流(PDF / 图片 / 视频 / Office…)的是 `TaskFileViewer`。
 *
 * 入参:
 * - `open` / `onOpenChange`:受控显隐;
 * - `url`:可预览地址;`null` 时显示 `error` 或 `loading`;
 * - `fileId`:传给预览器做实例 key,换文件时强制重挂;
 * - `name`:文件名,预览器据此判类型;
 * - `title` / `description` / `footerExtra`:头部与底部插槽;
 * - `loading` / `error`:取地址过程的文案。
 *
 * 高度**必须定死**:预览器根节点自带 `height:100%`,用 `max-h` 撑开的父级会让它塌成 0 高。
 */
export function TaskFilePreviewDialog({
	open,
	onOpenChange,
	url,
	fileId,
	name,
	title,
	description,
	loading,
	error,
	footerExtra,
}: {
	open: boolean;
	onOpenChange: (next: boolean) => void;
	url: string | null;
	fileId: string;
	name: string;
	title: string;
	description?: ReactNode;
	loading: string;
	error?: string;
	footerExtra?: ReactNode;
}) {
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent className={`${DIALOG_FIT} h-[85vh] sm:max-w-3xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="wrap-break-word">{title}</DialogTitle>
					<DialogDescription>{description}</DialogDescription>
				</DialogHeader>
				<DialogBody className="min-h-40">
					{url ? (
						<TaskFileViewer fileId={fileId} url={url} name={name} />
					) : error ? (
						<p className="text-sm text-muted-foreground">{error}</p>
					) : (
						<output className="block h-full" aria-label={loading}>
							<SkeletonPreview className="h-full" />
						</output>
					)}
				</DialogBody>
				<DialogFooter className="gap-2">
					<Button variant="ghost" onClick={() => onOpenChange(false)}>
						关闭
					</Button>
					{url ? (
						<a href={url} target="_blank" rel="noreferrer" className={buttonVariants({ variant: "outline" })}>
							<ExternalLink className="size-3.5" />
							新标签打开
						</a>
					) : null}
					{footerExtra}
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
