import { useQuery } from "@tanstack/react-query";
import { CalendarClock } from "lucide-react";
import { InfoTooltip } from "#/components/modules/task-close/info-tooltip";
import { Checkbox } from "#/components/ui/checkbox";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonText } from "#/components/ui/skeleton";
import { toApiError } from "#/lib/api/error";
import { taskClose } from "#/lib/api/task-close";
import { PLACEHOLDER_EMPTY } from "#/lib/constants";
import {
	CADENCE_LABELS,
	CHANNEL_LABELS,
	type Channel,
	type ExecutorReminderRule,
	executorSummaryOf,
	MAX_DAYS_BEFORE,
	NODE_REMINDER_OPTIONS,
	type NodeReminderRule,
	nodeSummaryOf,
	REMINDER_CADENCES,
	REMINDER_CHANNELS,
	type ReminderCadence,
	type TaskReminderConfig,
} from "#/lib/task/reminder-spec";
import { formatLocalMinute } from "#/lib/time";

const CADENCE_ITEMS = REMINDER_CADENCES.map((value) => ({ value, label: CADENCE_LABELS[value] }));
/** 周几展示:与 `formatLocalMinute()` 同用本地时区,Date.getDay() 的 0 = 周日 */
const WEEKDAYS = ["周日", "周一", "周二", "周三", "周四", "周五", "周六"] as const;

/** `提醒时间` 两侧的控件间距统一 8px,别让"频率 / 时间 / 天数"看着像三件不相关的事 */
function FieldLabel({ htmlFor, children }: { htmlFor: string; children: React.ReactNode }) {
	return (
		<Label htmlFor={htmlFor} className="text-xs font-normal text-muted-foreground">
			{children}
		</Label>
	);
}

/**
 * 提醒方式多选(站内 / 邮件 / 短信…),两块提醒配置共用。
 *
 * - 纯受控展示组件:只按 `REMINDER_CHANNELS` 顺序增删勾选值,不做「至少选一项」校验;
 *   业务校验与试错提示留在调用方(两块的启用条件不同)。
 * - `idPrefix` 必传且两块配置要不同:Checkbox 的 `id` / `htmlFor` 靠它保持唯一,
 *   否则同一页两个 picker 点标签会串。
 * - `showLabel={false}` 用于空间紧张、外层已有图例的场景。
 */
export function ChannelPicker({
	idPrefix,
	value,
	onChange,
	disabled = false,
	showLabel = true,
}: {
	idPrefix: string;
	value: readonly Channel[];
	onChange: (channels: Channel[]) => void;
	disabled?: boolean;
	showLabel?: boolean;
}) {
	return (
		<div className="flex flex-wrap items-center gap-3 text-xs">
			{showLabel && <span className="text-xs text-muted-foreground">提醒方式</span>}
			{REMINDER_CHANNELS.map((channel) => (
				<label key={channel} htmlFor={`${idPrefix}-${channel}`} className="flex items-center gap-1.5">
					<Checkbox
						id={`${idPrefix}-${channel}`}
						disabled={disabled}
						checked={value.includes(channel)}
						onCheckedChange={(checked) =>
							onChange(checked ? [...value, channel] : value.filter((item) => item !== channel))
						}
					/>
					{CHANNEL_LABELS[channel]}
				</label>
			))}
		</div>
	);
}

/**
 * 提醒日期预览:频率那一行右侧一颗图标,**悬停 / 键盘 focus** 出前 5 次提醒的具体日期。
 *
 * 计算走服务端(`reminderRulePreview`)—— 节假日数据(2011–2027)不进客户端包,也保证与真正排期同一份代码。
 * 提醒关闭 / 没填截止时间时,图标置灰但**照样能悬停**(用 `aria-disabled` 而不是 `disabled`,
 * 否则鼠标事件不触发,用户就看不到"为什么不能预览")。
 */
function ReminderPreview({ rule, dueAt }: { rule: ExecutorReminderRule; dueAt: string | null }) {
	const reason = rule.cadence === "off" ? "截止提醒已关闭,先选一个频率。" : dueAt ? null : "先填上截止时间。";
	const query = useQuery(
		taskClose.reminderRulePreview.queryOptions({ executor: rule, dueAt: dueAt ?? "" }, { enabled: !reason }),
	);
	const preview = query.data;
	return (
		<InfoTooltip
			icon={<CalendarClock className="size-3.5" />}
			label="查看提醒日期"
			delay={120}
			triggerClassName="text-muted-foreground/75 transition-colors hover:text-foreground aria-disabled:cursor-not-allowed aria-disabled:text-muted-foreground/40 aria-disabled:hover:text-muted-foreground/40"
			triggerProps={{ "aria-disabled": reason ? true : undefined }}
			contentClassName="max-w-[19rem]"
		>
			{reason ? (
				<span>{reason}</span>
			) : (
				<div className="grid gap-0.5 text-left">
					{query.isPending ? <SkeletonText lines={1} className="w-28" /> : null}
					{query.isError ? <span className="text-destructive">读取失败：{toApiError(query.error).message}</span> : null}
					{preview && preview.total === 0 ? <span>这个窗口里没有可提醒的工作日。</span> : null}
					{preview?.times.map((time) => (
						<span key={time} className="tabular-nums">
							{formatLocalMinute(time)}
							<span className="ml-1 text-background/70">{WEEKDAYS[new Date(time).getDay()]}</span>
						</span>
					))}
					{preview && preview.total > preview.times.length ? (
						<span className="text-background/70">
							…共 {preview.total} 次,最后一次 {preview.last ? formatLocalMinute(preview.last) : PLACEHOLDER_EMPTY}
						</span>
					) : null}
					{preview?.known === false ? (
						<span className="text-background/70">该日期已超出内置节假日数据,只按周末判断。</span>
					) : null}
					<span className="text-background/70">周末与法定节假日不提醒(调休上班日照常)。</span>
				</div>
			)}
		</InfoTooltip>
	);
}

/**
 * 任务提醒设置 —— 两块,都是"一行设完 + 一句人话":
 *
 * - **执行人截止提醒**:频率(关闭 / 每天 / 每周)+ 时间点 + 提前几天(窗口),只在**工作日**提醒;
 * - **节点处理人未查看提醒**:未查看超过 X 时长提醒一次。
 *
 * 规则形状在 `lib/task/reminder-spec.ts`;工作日展开与排期由服务端计算,这里只做交互。
 */
export function TaskReminderConfigEditor({
	value,
	onChange,
	dueAt = null,
}: {
	value: TaskReminderConfig;
	onChange: (value: TaskReminderConfig) => void;
	/** 截止时间(ISO);预览要拿它算日期,没填就只能提示"先填截止时间" */
	dueAt?: string | null;
}) {
	const { executor, node } = value;
	const setExecutor = (next: Partial<ExecutorReminderRule>) =>
		onChange({ ...value, executor: { ...executor, ...next } });
	const setNode = (next: Partial<NodeReminderRule>) => onChange({ ...value, node: { ...node, ...next } });
	const executorOff = executor.cadence === "off";
	const nodeOff = node.afterMinutes === null;
	return (
		<div className="grid gap-3">
			<div className="grid gap-1.5">
				<div className="flex items-center justify-between gap-2">
					<Label className="text-xs font-medium text-muted-foreground">执行人截止提醒</Label>
					<ReminderPreview rule={executor} dueAt={dueAt} />
				</div>
				<div className="flex flex-wrap items-center gap-2">
					<Select
						value={executor.cadence}
						items={CADENCE_ITEMS}
						onValueChange={(next) => setExecutor({ cadence: next as ReminderCadence })}
					>
						<SelectTrigger className="h-7 w-32" aria-label="提醒频率">
							<SelectValue />
						</SelectTrigger>
						<SelectContent>
							{CADENCE_ITEMS.map((item) => (
								<SelectItem key={item.value} value={item.value}>
									{item.label}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
					<FieldLabel htmlFor="reminder-executor-time">提醒时间</FieldLabel>
					<Input
						id="reminder-executor-time"
						type="time"
						aria-label="提醒时间"
						className="h-7 w-28"
						value={executor.time}
						disabled={executorOff}
						onChange={(event) => setExecutor({ time: event.target.value || "09:00" })}
					/>
					<FieldLabel htmlFor="reminder-executor-days">提前</FieldLabel>
					<Input
						id="reminder-executor-days"
						type="number"
						min={1}
						max={MAX_DAYS_BEFORE}
						aria-label="提前天数"
						className="h-7 w-20"
						value={executor.daysBefore}
						disabled={executorOff}
						onChange={(event) =>
							setExecutor({
								daysBefore: Math.min(MAX_DAYS_BEFORE, Math.max(1, Math.floor(Number(event.target.value) || 1))),
							})
						}
					/>
					<span className="text-xs text-muted-foreground">天</span>
				</div>
				<ChannelPicker
					idPrefix="reminder-executor"
					value={executor.channels}
					onChange={(channels) => setExecutor({ channels })}
				/>
				<p className="text-xs text-muted-foreground">{executorSummaryOf(executor)}</p>
				{!executorOff && executor.channels.length === 0 && (
					<p className="text-xs text-destructive">请至少选择一种提醒方式。</p>
				)}
			</div>

			<div className="grid gap-1.5 border-t border-dashed border-border pt-3">
				<Label className="text-xs font-medium text-muted-foreground">节点处理人未查看提醒</Label>
				<div className="flex flex-wrap items-center gap-2">
					<Select
						value={node.afterMinutes === null ? "" : String(node.afterMinutes)}
						items={NODE_REMINDER_OPTIONS}
						onValueChange={(next) => setNode({ afterMinutes: next ? Number(next) : null })}
					>
						<SelectTrigger className="h-7 w-32" aria-label="未查看时长">
							<SelectValue />
						</SelectTrigger>
						<SelectContent>
							{NODE_REMINDER_OPTIONS.map((item) => (
								<SelectItem key={item.value} value={item.value}>
									{item.label}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
					<span className="text-xs text-muted-foreground">未查看超过这个时长仍没动过 → 提醒一次</span>
				</div>
				<ChannelPicker idPrefix="reminder-node" value={node.channels} onChange={(channels) => setNode({ channels })} />
				<p className="text-xs text-muted-foreground">{nodeSummaryOf(node)}</p>
				{!nodeOff && node.channels.length === 0 && <p className="text-xs text-destructive">请至少选择一种提醒方式。</p>}
			</div>
		</div>
	);
}
