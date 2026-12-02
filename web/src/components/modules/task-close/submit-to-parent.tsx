import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CloudUpload } from "lucide-react";
import { toast } from "sonner";
import { Button } from "#/components/ui/button";
import { useTRPC } from "#/integrations/trpc/react";
import { toastApiError } from "#/lib/api/error";

/** 把本任务填报提交给父任务 —— 组合视图 / 编辑器 / Excel 文件三处共用。 */
export function useSubmitToParent(taskId: string) {
	const trpc = useTRPC();
	const client = useQueryClient();
	return useMutation(
		trpc.taskClose.reportSubmitToParent.mutationOptions({
			onSuccess: async () => {
				await Promise.all([
					client.invalidateQueries(trpc.taskClose.reportGet.queryFilter()),
					client.invalidateQueries(trpc.taskClose.logList.queryFilter({ taskId })),
				]);
				toast.success("已提交给父任务");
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
