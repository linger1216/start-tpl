import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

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
import { Tag } from "#/components/ui/tag";
import { userSecurityApi } from "#/lib/api/admin";
import { toastApiError } from "#/lib/api/error";
import { formatLocalMinute } from "#/lib/time";
import type { UserRow } from "./table";

/** 管理员视角：查看某个用户的登录设备、风险提示，支持单设备/全部强制下线。 */
export function UserSessionsDialog({ user, onClose }: { user: UserRow | null; onClose: () => void }) {
	const queryClient = useQueryClient();
	const sessionsQuery = useQuery(userSecurityApi.sessions.queryOptions(user?.id ?? ""));
	const revokeAll = useMutation({
		...userSecurityApi.revokeAll.mutationOptions(),
		onSuccess: async (data) => {
			await sessionsQuery.refetch();
			await queryClient.invalidateQueries({ queryKey: ["user"] });
			toast.success(`已强制下线 ${data.removed} 个设备`);
		},
		onError: toastApiError,
	});
	const revokeOne = useMutation({
		...userSecurityApi.revokeOne.mutationOptions(),
		onSuccess: async () => {
			await sessionsQuery.refetch();
			toast.success("设备已下线");
		},
		onError: toastApiError,
	});
	const rows = sessionsQuery.data ?? [];

	return (
		<Dialog open={user !== null} onOpenChange={(next) => (next ? undefined : onClose())}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader>
					<DialogTitle>登录设备 · {user?.name ?? ""}</DialogTitle>
					<DialogDescription>
						查看该账号当前有效会话；风险标记根据多 IP 同时在线、外链令牌、来源未知等规则给出。
					</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-2">
					{sessionsQuery.isPending ? (
						<p className="py-6 text-center text-xs text-muted-foreground">加载登录设备…</p>
					) : rows.length === 0 ? (
						<p className="py-6 text-center text-xs text-muted-foreground">当前没有有效会话</p>
					) : (
						rows.map((device) => (
							<div
								key={device.id}
								className="flex items-start justify-between gap-3 rounded-md border border-border px-3 py-2"
							>
								<div className="min-w-0 space-y-1">
									<div className="flex flex-wrap items-center gap-2">
										<span className="text-sm font-medium">{device.ip || "未知 IP"}</span>
										<Tag
											variant={
												device.riskLevel === "high"
													? "destructive"
													: device.riskLevel === "medium"
														? "outline"
														: "secondary"
											}
											className="text-xs"
										>
											{device.riskLevel === "high" ? "高风险" : device.riskLevel === "medium" ? "中风险" : "低风险"}
										</Tag>
									</div>
									<p className="truncate text-xs text-muted-foreground">{device.userAgent || "未知设备"}</p>
									<p className="text-xs text-muted-foreground">
										{device.createdAt ? formatLocalMinute(device.createdAt) : "—"} ·{" "}
										{device.riskReasons.join("、") || "无异常"}
									</p>
								</div>
								<Button
									size="xs"
									variant="outline"
									disabled={revokeOne.isPending}
									onClick={() => user && revokeOne.mutate({ userId: user.id, sessionId: device.id })}
								>
									下线
								</Button>
							</div>
						))
					)}
				</DialogBody>
				<DialogFooter>
					<Button
						variant="outline"
						disabled={!user || revokeAll.isPending || rows.length === 0}
						onClick={() => user && revokeAll.mutate(user.id)}
					>
						强制下线全部设备
					</Button>
					<Button variant="ghost" onClick={onClose}>
						关闭
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
