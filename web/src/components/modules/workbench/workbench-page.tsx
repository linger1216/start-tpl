import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { BellRing, CalendarClock, CalendarX, ChevronRight, ClipboardList, Inbox, LayoutGrid } from "lucide-react";
import { NAV_ICON_MAP, navToneOf } from "#/components/layout/nav-config";
import { useNavNodes } from "#/components/layout/nav-data";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { useNoticeOpen } from "#/components/modules/notice/use-notice-open";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { AsyncState } from "#/components/modules/task-close/async-state";
import { Banner } from "#/components/ui/banner";
import { Button } from "#/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "#/components/ui/card";
import { SkeletonCards } from "#/components/ui/skeleton";
import { taskClose } from "#/lib/api/task-close";
import { useTRPC } from "#/lib/api/trpc-compat";
import { noticeLevelOf } from "#/lib/notice-levels";
import { formatLocalMinute } from "#/lib/time";
import { cn } from "#/lib/utils";

/**
 * 工作台 —— 登录后的落地页。
 *
 * 只放「今天要做什么」:待办指标、最近任务、最新通知、模块入口。
 * 数据全部来自既有接口,不另做后端聚合。
 */
export function WorkbenchPage() {
	const trpc = useTRPC();
	const queryClient = useQueryClient();
	const nodes = useNavNodes();
	const taskQuery = useQuery(taskClose.taskList.queryOptions({ mine: true, page: 1, pageSize: 6 }));
	const noticeQuery = useQuery(trpc.notice.list.queryOptions({ limit: 5 }));
	const openNotice = useNoticeOpen(() => {
		void queryClient.invalidateQueries(trpc.notice.pathFilter());
	});

	const unreadNotice = noticeQuery.data?.items.find((item) => !item.read);

	const stats = taskQuery.data?.stats;
	const statsItems: StatItem[] = [
		{
			key: "pending",
			label: "待我处理",
			value: stats?.pendingMine ?? "—",
			description: "有审批 / 征询正轮到我",
			Icon: BellRing,
			tone: "bg-hue-amber-soft text-hue-amber-fg",
			unit: "个",
		},
		{
			key: "dueSoon",
			label: "7 天内到期",
			value: stats?.dueSoon ?? "—",
			description: "设了截止时间且未结束",
			Icon: CalendarClock,
			tone: "bg-warn-soft text-warn-fg",
			unit: "个",
		},
		{
			key: "overdue",
			label: "已到期",
			value: stats?.overdue ?? "—",
			description: "截止时间已过且未结束",
			Icon: CalendarX,
			tone: "bg-danger-soft text-danger-fg",
			unit: "个",
		},
	];

	const entries = nodes.filter((node) => node.path && node.path !== "/").slice(0, 6);

	return (
		<PageFrame>
			<PageHeader title="工作台" description="待办、最近任务与最新通知。更多功能在左侧菜单。" />

			{unreadNotice ? (
				<Banner
					key={unreadNotice.id}
					variant={noticeLevelOf(unreadNotice.level).value}
					title={unreadNotice.title}
					action={
						<Button size="xs" variant="outline" onClick={() => void openNotice(unreadNotice)}>
							{unreadNotice.path ? "查看" : "标为已读"}
						</Button>
					}
				>
					{unreadNotice.body || `你有 ${noticeQuery.data?.unread ?? 0} 条未读通知。`}
				</Banner>
			) : null}

			{taskQuery.isPending ? <SkeletonCards count={3} /> : <StatCards items={statsItems} />}

			<div className="grid items-start gap-4 lg:grid-cols-2">
				<Card className="min-w-0 overflow-visible">
					<CardHeader>
						<div className="flex items-center justify-between gap-2">
							<CardTitle className="flex items-center gap-2">
								<span className="grid size-6 place-items-center rounded-md bg-hue-blue-soft text-hue-blue-fg">
									<ClipboardList className="size-3.5" aria-hidden />
								</span>
								最近任务
							</CardTitle>
							<Link to="/task-close" className="text-xs text-primary hover:underline">
								全部任务
							</Link>
						</div>
					</CardHeader>
					<CardContent>
						<AsyncState
							inline
							pending={taskQuery.isPending}
							error={taskQuery.error}
							isFetching={taskQuery.isFetching}
							onRetry={() => void taskQuery.refetch()}
							empty={
								taskQuery.data?.items.length === 0 ? (
									<p className="py-8 text-center text-sm text-muted-foreground">还没有与你相关的任务。</p>
								) : undefined
							}
						>
							<ul className="divide-y divide-border">
								{(taskQuery.data?.items ?? []).map((task) => (
									<li key={task.id}>
										<Link
											to="/task-close/$taskId"
											params={{ taskId: task.id }}
											className="flex items-center gap-3 py-2.5 text-sm transition-colors duration-150 hover:text-primary"
										>
											<span className="min-w-0 flex-1 truncate">{task.name}</span>
											<span className="shrink-0 text-xs text-muted-foreground">{task.statusLabel}</span>
											<span className="w-32 shrink-0 text-right text-xs tabular-nums text-muted-foreground">
												{formatLocalMinute(task.dueAt) || "无截止"}
											</span>
											<ChevronRight className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
										</Link>
									</li>
								))}
							</ul>
						</AsyncState>
					</CardContent>
				</Card>

				<Card className="min-w-0 overflow-visible">
					<CardHeader>
						<div className="flex items-center justify-between gap-2">
							<CardTitle className="flex items-center gap-2">
								<span className="grid size-6 place-items-center rounded-md bg-hue-amber-soft text-hue-amber-fg">
									<Inbox className="size-3.5" aria-hidden />
								</span>
								最新通知
							</CardTitle>
							<Link to="/notices" className="text-xs text-primary hover:underline">
								全部通知
							</Link>
						</div>
					</CardHeader>
					<CardContent>
						<AsyncState
							inline
							pending={noticeQuery.isPending}
							error={noticeQuery.error}
							isFetching={noticeQuery.isFetching}
							onRetry={() => void noticeQuery.refetch()}
							empty={
								noticeQuery.data?.items.length === 0 ? (
									<p className="py-8 text-center text-sm text-muted-foreground">暂时没有通知。</p>
								) : undefined
							}
						>
							<ul className="divide-y divide-border">
								{(noticeQuery.data?.items ?? []).map((notice) => (
									<li key={notice.id} className="flex items-center gap-2 py-2.5 text-sm">
										<span
											aria-hidden
											className={
												notice.read
													? "size-1.5 shrink-0 rounded-full bg-transparent"
													: "size-1.5 shrink-0 rounded-full bg-primary"
											}
										/>
										<span className="min-w-0 flex-1 truncate">{notice.title}</span>
										<span className="shrink-0 text-xs tabular-nums text-muted-foreground">
											{formatLocalMinute(notice.createTime)}
										</span>
									</li>
								))}
							</ul>
						</AsyncState>
					</CardContent>
				</Card>
			</div>

			<Card>
				<CardHeader>
					<CardTitle className="flex items-center gap-2">
						<span className="grid size-6 place-items-center rounded-md bg-hue-teal-soft text-hue-teal-fg">
							<LayoutGrid className="size-3.5" aria-hidden />
						</span>
						快捷入口
					</CardTitle>
				</CardHeader>
				<CardContent>
					<div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
						{entries.map((node) => {
							const EntryIcon = NAV_ICON_MAP[node.icon] ?? LayoutGrid;
							const tone = navToneOf(node.path);
							return (
								<Link
									key={node.path}
									to={node.path}
									className="flex items-center gap-2.5 rounded-md border border-border px-3 py-2 text-sm transition-colors duration-150 hover:border-border-strong hover:text-primary"
								>
									<span className={cn("grid size-7 shrink-0 place-items-center rounded-md", tone.tile)}>
										<EntryIcon className="size-3.5" aria-hidden />
									</span>
									<span className="min-w-0 flex-1 truncate">{node.name}</span>
									<ChevronRight className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
								</Link>
							);
						})}
					</div>
				</CardContent>
			</Card>
		</PageFrame>
	);
}
