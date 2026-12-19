import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Copy, RefreshCw } from "lucide-react";
import { useState } from "react";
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
import { SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import { dataApi } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { SyncRunList } from "./sync-run-list";

/**
 * 同步面板:立即同步 / 同步记录 / 外部推送地址。
 *
 * 推送地址由「页面地址 + 数据源 id」拼出来,口令只在生成时显示一次 —— 服务端存的是原文,
 * 但读接口一律打码,所以复制只能靠刚生成的那一次。
 */
export function SourceSyncPanel({
	sourceId,
	sourceName,
	excel = false,
}: {
	sourceId: string;
	sourceName: string;
	/** Excel 源由人工导入,不参与同步。 */
	excel?: boolean;
}) {
	const client = useQueryClient();
	const canSync = useHasPerm("sys:data_source:sync");
	const canEdit = useHasPerm("sys:data_source:edit");
	const [issuedToken, setIssuedToken] = useState<string | null>(null);
	const [page, setPage] = useState(0);
	const pageSize = 10;
	const runs = useQuery({
		...dataApi.syncRuns.list.queryOptions(sourceId, page + 1, pageSize),
		refetchInterval: 5_000,
	});
	const request = useMutation({
		...dataApi.syncRuns.request.mutationOptions(),
		onSuccess: () => {
			toast.success("已加入同步队列");
			void client.invalidateQueries({ queryKey: ["data-system", "/data-source-syncs"] });
			void client.invalidateQueries({ queryKey: dataApi.sources.queryKey });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	const token = useMutation({
		...dataApi.syncRuns.token.mutationOptions(),
		onSuccess: (result) => {
			setIssuedToken(result.token);
			void client.invalidateQueries({ queryKey: dataApi.sources.queryKey });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});

	const rows = runs.data?.rows ?? [];
	const total = runs.data?.total ?? 0;
	const hookUrl = `${window.location.origin}/api/v1/data-source-syncs/${sourceId}`;

	return (
		<section className="grid gap-3">
			<div className="flex flex-wrap items-center justify-between gap-2">
				<h3 className="text-sm font-medium">同步记录</h3>
				<div className="flex items-center gap-2">
					<Button variant="outline" size="sm" onClick={() => void runs.refetch()}>
						<RefreshCw className="size-3.5" /> 刷新
					</Button>
					{canSync && !excel ? (
						<Button size="sm" disabled={request.isPending} onClick={() => request.mutate(sourceId)}>
							{request.isPending ? "提交中…" : "立即同步"}
						</Button>
					) : null}
				</div>
			</div>
			{runs.isPending ? <SkeletonList rows={3} avatar={false} /> : null}
			{runs.isError ? <p className="text-xs text-destructive">{toApiError(runs.error).message}</p> : null}
			{!runs.isPending && rows.length === 0 ? (
				<p className="text-xs text-muted-foreground">
					{excel
						? "Excel 数据源通过「导入数据」更新原始数据，不参与同步。"
						: "还没有同步记录 —— 点「立即同步」或等定时调度触发。"}
				</p>
			) : null}
			{rows.length > 0 ? (
				<div className="h-60 overflow-y-auto rounded-md border border-border/60 px-2">
					<SyncRunList runs={rows} />
				</div>
			) : null}
			{total > pageSize ? (
				<div className="flex items-center justify-end gap-2 text-xs text-muted-foreground">
					<span>
						第 {page + 1} / {Math.ceil(total / pageSize)} 页
					</span>
					<Button variant="outline" size="sm" disabled={page === 0} onClick={() => setPage((prev) => prev - 1)}>
						上一页
					</Button>
					<Button
						variant="outline"
						size="sm"
						disabled={(page + 1) * pageSize >= total}
						onClick={() => setPage((prev) => prev + 1)}
					>
						下一页
					</Button>
				</div>
			) : null}

			{canEdit && !excel ? (
				<div className="grid gap-2 rounded-md border border-border/60 p-3">
					<div className="flex flex-wrap items-center justify-between gap-2">
						<div>
							<h4 className="text-sm font-medium">外部推送地址</h4>
							<p className="text-xs text-muted-foreground">
								对方系统数据就绪时 POST 这个地址即可触发同步，口令放在请求头 X-Sync-Token。
							</p>
						</div>
						<Button
							variant="outline"
							size="sm"
							disabled={token.isPending}
							onClick={() => (issuedToken ? setIssuedToken(null) : token.mutate(sourceId))}
						>
							{token.isPending ? "获取中…" : issuedToken ? "隐藏口令" : "获取口令"}
						</Button>
					</div>
					<div className="grid gap-1 font-mono text-xs">
						<div className="flex items-center gap-2">
							<Tag variant="outline" className="px-1.5 text-xs">
								POST
							</Tag>
							<span className="truncate" title={hookUrl}>
								{hookUrl}
							</span>
							<Button
								variant="ghost"
								size="sm"
								onClick={() =>
									void navigator.clipboard.writeText(hookUrl).then(
										() => toast.success("推送地址已复制"),
										() => toast.error("复制失败,请手动选中复制"),
									)
								}
							>
								<Copy className="size-3.5" />
							</Button>
						</div>
						<div className="flex items-center gap-2">
							<Tag variant="outline" className="px-1.5 text-xs">
								X-Sync-Token
							</Tag>
							{issuedToken ? (
								<>
									<span className="wrap-break-word">{issuedToken}</span>
									<Button
										variant="ghost"
										size="sm"
										onClick={() =>
											void navigator.clipboard.writeText(issuedToken).then(
												() => toast.success("口令已复制"),
												() => toast.error("复制失败,请手动选中复制"),
											)
										}
									>
										<Copy className="size-3.5" />
									</Button>
								</>
							) : (
								<span className="text-muted-foreground">
									口令存在数据源配置里,第一次点「获取口令」会生成,之后取回同一个。
								</span>
							)}
						</div>
					</div>
				</div>
			) : null}

			<p className="text-xs text-muted-foreground">
				{excel
					? "Excel 数据源由人工导入工作簿，不参与自动同步。"
					: `「${sourceName}」的同步会按配置全量或增量更新原始数据，并执行已启用的数据治理与数据映射。`}
			</p>
		</section>
	);
}

/** 把同步面板包成弹窗,挂到数据源详情里。 */
export function SourceSyncDialog({
	open,
	sourceId,
	sourceName,
	excel = false,
	onClose,
}: {
	open: boolean;
	sourceId: string;
	sourceName: string;
	excel?: boolean;
	onClose: () => void;
}) {
	return (
		<Dialog open={open} onOpenChange={(next) => !next && onClose()}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-3xl`}>
				<DialogHeader>
					<DialogTitle>
						{excel ? "同步记录" : "同步"} · {sourceName}
					</DialogTitle>
					<DialogDescription>
						{excel ? "查看 Excel 数据源的历史同步记录。" : "手动触发一次原始数据同步，查看运行记录与外部推送地址。"}
					</DialogDescription>
				</DialogHeader>
				<DialogBody>
					<SourceSyncPanel sourceId={sourceId} sourceName={sourceName} excel={excel} />
				</DialogBody>
				<DialogFooter>
					<Button variant="outline" onClick={onClose}>
						关闭
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
