import { useNavigate } from "@tanstack/react-router";
import { BellRing, ClipboardList, Network, Trash2, User } from "lucide-react";
import { useEffect, useState } from "react";
import { CatalogCard } from "#/components/modules/data-system/catalog-card";
import { Avatar } from "#/components/ui/avatar";
import { Button } from "#/components/ui/button";
import { Tag } from "#/components/ui/tag.tsx";
import type { TaskCardItem } from "#/lib/api/task-close";
import { PLACEHOLDER_EMPTY } from "#/lib/constants";
import { priorityLabelOf, priorityToneOf, taskDeadlineState } from "#/lib/task/close-spec";
import { formatLocalDate, formatLocalMinute } from "#/lib/time";

/**
 * 任务卡片 —— 与数据系统目录卡片共用 CatalogCard 骨架:
 * 标题 + 图标 → 徽标 → 两行摘要 → 三项指标 → 页脚动作。
 * 「我的任务」列表与详情页「子任务」区使用同一张卡。
 */
function TaskCard({
	task,
	onRemove,
	removeLabel = "删除任务",
}: {
	task: TaskCardItem & { hasMyAction?: boolean };
	onRemove?: () => void;
	removeLabel?: string;
}) {
	const navigate = useNavigate();
	// 首次渲染保持服务端和客户端一致，挂载后再按本机时钟计算并定期刷新。
	const [now, setNow] = useState<number | null>(null);
	useEffect(() => {
		if (!task.dueAt) return;
		setNow(Date.now());
		const timer = window.setInterval(() => setNow(Date.now()), 60_000);
		return () => window.clearInterval(timer);
	}, [task.dueAt]);
	// 已进入结束状态:不再有期限压力,卡片上不显示「超期 / 临期」(服务端按 closed_at 判断)
	const deadline = now === null || task.terminal ? null : taskDeadlineState(task.dueAt, now);
	const executor = task.executorName ? (
		<span className="inline-flex min-w-0 items-center gap-1.5">
			<Avatar name={task.executorName} size="xs" aria-hidden />
			<span className="truncate">{task.executorName}</span>
		</span>
	) : (
		"待分派"
	);
	return (
		<CatalogCard
			className="min-h-60"
			title={task.name}
			icon={task.childCount > 0 ? Network : ClipboardList}
			ariaLabel={`打开任务「${task.name}」详情`}
			onOpen={() => void navigate({ to: "/task-close/$taskId", params: { taskId: task.id } })}
			badges={
				<>
					<Tag variant="outline">{task.statusLabel}</Tag>
					<Tag variant="outline" className={`border-transparent ${priorityToneOf(task.priority)}`}>
						{priorityLabelOf(task.priority)}
					</Tag>
					{deadline ? (
						<Tag
							variant="outline"
							className={
								deadline === "overdue"
									? "border-transparent bg-danger-soft text-danger-fg"
									: "border-transparent bg-warn-soft text-warn-fg"
							}
						>
							{deadline === "overdue" ? "超期" : "临期"}
						</Tag>
					) : null}
					{task.hasMyAction ? (
						<span className="inline-flex items-center gap-1 rounded-sm bg-primary/10 px-1.5 py-0.5 text-xs font-medium text-primary">
							<BellRing className="size-3" />
							待你处理
						</span>
					) : null}
				</>
			}
			summary={task.description.trim() || "（无描述）"}
			metrics={[
				{ label: "执行人", value: executor, title: task.executorName ?? "待分派" },
				{ label: "子任务", value: task.childCount > 0 ? `${task.childCount} 个` : "—" },
				{
					label: "截止",
					value: task.dueAt ? formatLocalDate(task.dueAt).slice(5) : "未设置",
					title: task.dueAt ? formatLocalDate(task.dueAt) : undefined,
				},
			]}
			footer={
				<span className="inline-flex min-w-0 items-center gap-1.5">
					<User className="size-3 shrink-0" />
					<span className="truncate">{task.creatorName ?? PLACEHOLDER_EMPTY}</span>
					<span aria-hidden>·</span>
					<span className="truncate">
						{task.dueAt ? `截止 ${formatLocalDate(task.dueAt)}` : `建于 ${formatLocalMinute(task.createdAt)}`}
					</span>
				</span>
			}
			actions={
				onRemove ? (
					<Button
						variant="ghost"
						size="icon-sm"
						className="size-7 text-muted-foreground hover:text-destructive"
						aria-label={`${removeLabel}:${task.name}`}
						title={removeLabel}
						onClick={onRemove}
					>
						<Trash2 className="size-3.5" aria-hidden />
					</Button>
				) : undefined
			}
		/>
	);
}

/**
 * 列表里的一个卡片格子:可删时页脚给删除按钮,否则整卡可点进详情。
 * 「我的任务」与详情页「子任务」区共用,保证两种页面同形。
 */
export function TaskCardTile({
	task,
	removeLabel = "删除任务",
	onRemove,
}: {
	task: TaskCardItem;
	removeLabel?: string;
	onRemove?: () => void;
}) {
	return <TaskCard task={task} removeLabel={removeLabel} onRemove={onRemove} />;
}
