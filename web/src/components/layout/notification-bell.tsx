import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Bell } from "lucide-react";
import { useState } from "react";
import { useNoticeOpen, useNoticeReadAll } from "#/components/modules/notice/use-notice-open";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { SkeletonList } from "#/components/ui/skeleton";
import { useTRPC } from "#/lib/api/trpc-compat";
import { noticeLevelOf } from "#/lib/notice-levels";
import { formatLocalMinute } from "#/lib/time";
import { useNoticeSse } from "#/lib/use-notice-sse";
import { cn } from "#/lib/utils";

/**
 * 顶栏通知铃铛 —— 未读数 + 点开看最近 10 条 + **点一条就标记已读并跳到它指的页面**。
 *
 * 三条刻意的精简:
 *  · 面板只放最近 10 条,完整台账在 `/notices`;
 *  · **一次请求拿列表和未读数**(`notice.list` 同时返回两样),铃铛不需要两个往返;
 *  · **点击先标已读再跳**,所以数字立刻减 1;`path` 失效时给一句提示而不是白屏。
 *
 * 形态与右端的用户菜单**同一个组件、同一个 `align="end"`** —— 顶栏的两个下拉天然同形;
 * 触发器用 `render={<Button/>}` 复用标准按钮样式(`user-switcher` 同款写法)。
 */

export function NotificationBell() {
	const trpc = useTRPC();
	const queryClient = useQueryClient();
	const [open, setOpen] = useState(false);
	const invalidate = () => queryClient.invalidateQueries(trpc.notice.pathFilter());
	const openNotice = useNoticeOpen(invalidate);

	// 60 秒轮询兜底,SSE 到达时立即刷新。
	const listQuery = useQuery({ ...trpc.notice.list.queryOptions(), refetchInterval: 60_000 });

	// 订阅 SSE:有新通知就直接 invalidate 缓存,轮询周期里也能秒级收到。
	useNoticeSse();

	const readAllMutation = useNoticeReadAll(invalidate);

	const items = listQuery.data?.items ?? [];
	const unread = listQuery.data?.unread ?? 0;
	const pending = readAllMutation.isPending;

	/** 点一条:收起下拉(铃铛独有),其余交给 `openNotice` */
	function handleClick(item: (typeof items)[number]) {
		setOpen(false);
		void openNotice(item);
	}

	return (
		<DropdownMenu open={open} onOpenChange={setOpen}>
			<DropdownMenuTrigger
				render={
					<Button
						variant="ghost"
						size="icon"
						aria-label="通知"
						title="通知"
						className="relative size-8 rounded-[11px]"
					/>
				}
			>
				<Bell className="size-4" />
				{unread > 0 ? (
					// 未读用**品牌色**而不是告警红:未读不是告警(告警语义只留给 success/warn/danger)
					<span className="absolute -top-0.5 -right-0.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-primary px-1 text-xs leading-none font-medium text-primary-foreground tabular-nums">
						{unread > 9 ? "9+" : unread}
					</span>
				) : null}
			</DropdownMenuTrigger>

			<DropdownMenuContent align="end" className="w-80 p-0">
				<div className="flex items-center justify-between border-b border-border px-3 py-2.5">
					<span className="text-sm font-medium text-foreground">通知</span>
					{/* ⚠️ **常驻**:以前只在有未读时渲染,结果"全部已读"会突然消失 —— 用户以为没这个功能(实测反馈) */}
					<ActionButton disabled={pending || unread === 0} onClick={() => readAllMutation.mutate()}>
						全部已读
					</ActionButton>
				</div>

				{listQuery.isPending ? (
					<SkeletonList rows={4} avatar={false} className="px-3" />
				) : items.length === 0 ? (
					<div className="px-3 py-8 text-center text-xs text-muted-foreground">暂无通知</div>
				) : (
					<div className="max-h-[60vh] overflow-auto p-1">
						{items.map((item) => {
							const { Icon, tone } = noticeLevelOf(item.level);
							return (
								<DropdownMenuItem
									key={item.id}
									onClick={() => void handleClick(item)}
									className="flex cursor-pointer items-start gap-2.5 px-2.5 py-2"
								>
									<span
										className={cn(
											"mt-0.5 grid size-6 shrink-0 place-items-center rounded-md transition-colors duration-150 ease-brand",
											item.read ? "bg-secondary/70" : "bg-primary/10",
										)}
									>
										<Icon className={`size-3.5 ${tone}`} />
									</span>
									<span className="min-w-0 flex-1">
										<span className="flex items-center gap-1.5">
											<span
												className={
													item.read
														? "min-w-0 flex-1 truncate text-xs text-muted-foreground"
														: "min-w-0 flex-1 truncate text-sm font-medium text-foreground"
												}
											>
												{item.title}
											</span>
											{!item.read ? <span aria-hidden className="size-1.5 shrink-0 rounded-full bg-primary" /> : null}
										</span>
										{item.body ? (
											<span className="mt-0.5 line-clamp-2 block text-xs leading-relaxed text-muted-foreground">
												{item.body}
											</span>
										) : null}
										<span className="mt-0.5 block text-xs text-muted-foreground tabular-nums">
											{formatLocalMinute(item.createTime)}
											{item.path ? " · 点击跳转" : ""}
										</span>
									</span>
								</DropdownMenuItem>
							);
						})}
					</div>
				)}

				<DropdownMenuSeparator className="my-0" />
				<div className="px-3 py-2 text-center text-xs text-muted-foreground">只显示最近 10 条</div>
			</DropdownMenuContent>
		</DropdownMenu>
	);
}
