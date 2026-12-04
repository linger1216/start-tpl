import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CloudUpload } from "lucide-react";
import { toast } from "sonner";
import { Button } from "#/components/ui/button";
import { toastApiError } from "#/lib/api/error";
import { taskClose } from "#/lib/api/task-close";

/**
 * 把本任务填报提交给父任务 —— 组合视图 / 编辑器 / Excel 文件三处共用。
 *
 * `successMessage` 可自定义提示文案:结构化填报按「行」、Excel 工作簿按「份」,
 * 量词由调用方按 `pushed` 数量拼。
 */
export function useSubmitToParent(successMessage?: (pushed: number) => string) {
	const client = useQueryClient();
	return useMutation(
		taskClose.reportSubmitToParent.mutationOptions({
			onSuccess: async ({ pushed }) => {
				await client.invalidateQueries(taskClose.pathFilter());
				toast.success(successMessage ? successMessage(pushed) : "已提交给父任务");
			},
			onError: toastApiError,
		}),
	);
}

/** 「提交给父任务」按钮 —— 禁用条件各调用点自己算。 */
export function SubmitToParentButton({
	pending,
	disabled,
	onClick,
}: {
	pending: boolean;
	disabled?: boolean;
	onClick: () => void;
}) {
	return (
		<Button variant="ghost" size="sm" disabled={pending || disabled} onClick={onClick}>
			<CloudUpload className="size-3.5" />
			{pending ? "提交中…" : "提交给父任务"}
		</Button>
	);
}
