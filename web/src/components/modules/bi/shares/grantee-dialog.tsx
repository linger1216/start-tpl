import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Avatar } from "#/components/ui/avatar";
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
import { SkeletonList } from "#/components/ui/skeleton";
import { biApi } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { formatLocalMinute } from "#/lib/time";
import type { ShareTargetRef } from "./model";
import { SharePermissionTag } from "./shared";

/**
 * 接收人管理弹窗:列出目标资源的直接接收人,并支持按人撤销授权。
 *
 * 撤销采用行内二次确认(不再叠一层弹窗);撤销成功后分享列表与接收人列表一起刷新。
 */
export function BiShareGranteeDialog({
	target,
	canRemove,
	onClose,
}: {
	target: ShareTargetRef;
	canRemove: boolean;
	onClose: () => void;
}) {
	const queryClient = useQueryClient();
	const [pendingUserId, setPendingUserId] = useState<string | null>(null);

	const granteesQuery = useQuery(
		biApi.shares.grantees.queryOptions({ targetType: target.targetType, targetId: target.targetId }),
	);
	const revokeMutation = useMutation(
		biApi.shares.revokeGrant.mutationOptions({
			onSuccess: async () => {
				await queryClient.invalidateQueries(biApi.shares.pathFilter());
				setPendingUserId(null);
				toast.success("已撤销该接收人的授权");
			},
			onError: (error) => {
				setPendingUserId(null);
				toastApiError(error);
			},
		}),
	);

	const grantees = granteesQuery.data ?? [];
	const errorMessage = granteesQuery.isError ? toApiError(granteesQuery.error).message : null;

	function revokeGrantFor(granteeUserId: string) {
		revokeMutation.mutate({
			targetType: target.targetType,
			targetId: target.targetId,
			toUserId: granteeUserId,
		});
	}

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !revokeMutation.isPending) onClose();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">接收人管理 · {target.targetName.trim() || "资源"}</DialogTitle>
					<DialogDescription>
						仅列出直接接收人。撤销后对方将无法继续访问该资源，其转发的子分享也会一并失效。
					</DialogDescription>
				</DialogHeader>

				<DialogBody className="flex min-h-0 flex-1 flex-col gap-3 pr-1">
					{granteesQuery.isPending ? (
						<SkeletonList rows={4} />
					) : errorMessage ? (
						<div className="space-y-2">
							<Alert variant="danger" title="读取接收人失败">
								{errorMessage}
							</Alert>
							<Button variant="outline" size="xs" onClick={() => void granteesQuery.refetch()}>
								重试
							</Button>
						</div>
					) : grantees.length === 0 ? (
						<div className="flex min-h-36 flex-col items-center justify-center gap-1 rounded-md border border-dashed border-border px-4 py-6 text-center">
							<p className="text-sm font-medium text-foreground">还没有直接接收人</p>
							<p className="text-xs text-muted-foreground">通过「发起分享」把该资源分享给同事，接收人会出现在这里。</p>
						</div>
					) : (
						<>
							<p className="text-xs text-muted-foreground">
								共 <span className="font-medium tabular-nums text-foreground">{grantees.length}</span> 位直接接收人
							</p>
							<ul className="divide-y divide-border rounded-xl border border-border">
								{grantees.map((grantee) => {
									const displayName = grantee.userName?.trim() || grantee.userEmail?.trim() || "未命名用户";
									const confirming = pendingUserId === grantee.userId;
									const revoking = revokeMutation.isPending && revokeMutation.variables?.toUserId === grantee.userId;
									return (
										<li key={grantee.shareId} className="flex flex-wrap items-center gap-3 px-3 py-2.5">
											<Avatar name={displayName} size="sm" />
											<div className="min-w-0 flex-1">
												<p className="truncate text-sm font-medium text-foreground" title={displayName}>
													{displayName}
												</p>
												<p className="truncate text-xs text-muted-foreground" title={grantee.userEmail || "未填写邮箱"}>
													{grantee.userEmail || "未填写邮箱"}
												</p>
											</div>
											<SharePermissionTag value={grantee.permission} />
											<span className="text-xs tabular-nums text-muted-foreground">
												{formatLocalMinute(grantee.createdAt) || "—"}
											</span>
											{canRemove ? (
												confirming ? (
													<div className="flex items-center gap-3">
														<span className="text-xs text-destructive">确认撤销？</span>
														<ActionButton
															tone="danger"
															disabled={revokeMutation.isPending}
															onClick={() => revokeGrantFor(grantee.userId)}
														>
															{revoking ? "撤销中…" : "确认撤销"}
														</ActionButton>
														<ActionButton disabled={revokeMutation.isPending} onClick={() => setPendingUserId(null)}>
															取消
														</ActionButton>
													</div>
												) : (
													<ActionButton
														tone="danger"
														disabled={revokeMutation.isPending}
														onClick={() => setPendingUserId(grantee.userId)}
													>
														撤销授权
													</ActionButton>
												)
											) : null}
										</li>
									);
								})}
							</ul>
						</>
					)}
				</DialogBody>

				<DialogFooter>
					<Button type="button" variant="ghost" disabled={revokeMutation.isPending} onClick={onClose}>
						关闭
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
