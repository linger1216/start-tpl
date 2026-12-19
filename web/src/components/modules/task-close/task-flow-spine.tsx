import { ArrowRight, Check, Lock, Paperclip, ReplyIcon, TriangleAlert } from "lucide-react";
import { useRef, useState } from "react";
import { AttachmentChip } from "#/components/modules/task-close/task-content-attachments";
import { MentionTextarea, type Participant, useMentionPicker } from "#/components/modules/task-close/task-mention";
import { useAttachmentUpload } from "#/components/modules/task-close/use-attachment-upload";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import type { WorkflowPayload, WorkflowStatus } from "#/lib/task/close-spec";
import { formatLocalMinute } from "#/lib/time";
import { cn } from "#/lib/utils";

/**
 * 流程脊 —— 这一页的**状态骨架**:把模板里的状态链横着铺开,标出「走过的 / 当前 / 未到」,
 * 走过的节点带首次到达时刻(右下盖脊档小方章),被驳回过的边在箭头上方挂小红章,
 * 当前节点始终为蓝色,锁定期额外显示锁图标。
 *
 * ⚠️ **这里不放动作**。状态类按钮(发起审批 / 改状态)按用户要求留在**记录头右上角**的动作组里
 * (见 `task-detail-page.tsx`)—— 脊只回答「走到哪了」。
 * 同一个入口别在两处各握一半,否则人会来回找。
 */
export function TaskFlowSpine({
	statuses,
	edges,
	current,
	visited,
	reachedAt,
	rejectedEdges,
	locked,
}: {
	statuses: WorkflowStatus[];
	edges?: WorkflowPayload["edges"];
	current: string;
	/** 走过的状态(含当前态,渲染时单独标出) */
	visited: Set<string>;
	/** 状态 value → 首次到达时刻(ISO);给走过的节点当注脚 */
	reachedAt: Map<string, string>;
	/** 被驳回过的边(`from->to`)—— 箭头上方挂小红章,"这一步被批回过"一眼可见 */
	rejectedEdges: Set<string>;
	/** 任务被未完成的审批动作锁住 —— 当前节点额外显示锁图标 */
	locked: boolean;
}) {
	const labelOf = (value: string) => statuses.find((status) => status.value === value)?.label ?? value;
	const adjacentKeys = new Set<string>();
	const shownRejected = new Set<string>();
	for (let index = 0; index < statuses.length - 1; index += 1) {
		const from = statuses[index].value;
		const to = statuses[index + 1].value;
		const key = `${from}->${to}`;
		const hasEdge = !edges || edges.some((edge) => edge.from === from && edge.to === to);
		if (hasEdge) {
			adjacentKeys.add(key);
			if (rejectedEdges.has(key)) shownRejected.add(key);
		}
	}
	const otherEdges = (edges ?? [])
		.map((edge) => ({
			key: `${edge.from}->${edge.to}`,
			from: edge.from,
			to: edge.to,
			rejected: rejectedEdges.has(`${edge.from}->${edge.to}`),
		}))
		.filter((edge) => !adjacentKeys.has(edge.key));
	const otherEdgeKeys = new Set(otherEdges.map((edge) => edge.key));
	const otherRejected = [...rejectedEdges].filter((key) => !shownRejected.has(key) && !otherEdgeKeys.has(key));
	return (
		<div className="grid gap-1.5">
			<ol className="ux flex flex-wrap items-start gap-x-2 gap-y-3">
				{statuses.map((status, index) => {
					const isCurrent = status.value === current;
					const isVisited = !isCurrent && visited.has(status.value);
					const at = reachedAt.get(status.value);
					const nextStatus = statuses[index + 1];
					const edgeKey = nextStatus ? `${status.value}->${nextStatus.value}` : "";
					const edgeRejected = edgeKey ? rejectedEdges.has(edgeKey) : false;
					const showArrow = edgeKey !== "" && adjacentKeys.has(edgeKey);
					return (
						<li key={status.value} className="flex items-start gap-x-2">
							<span
								data-state={isCurrent ? "current" : isVisited ? "done" : "todo"}
								className={cn(
									"u444-step relative inline-flex items-center gap-1.5 rounded-[10px] border px-2.5 py-1 text-sm",
									isCurrent
										? "border-primary/40 bg-primary/5 font-semibold text-primary"
										: isVisited
											? "border-success/30 bg-success-soft text-success-fg"
											: "border-dashed border-border text-muted-foreground",
								)}
								aria-current={isCurrent ? "step" : undefined}
							>
								<span className="u444-dot" aria-hidden="true">
									{isCurrent ? (
										locked ? (
											<Lock className="size-3" />
										) : (
											<span className="size-1.5 rounded-full bg-current" />
										)
									) : isVisited ? (
										<Check className="size-3" />
									) : (
										<span className="size-1.5 rounded-[2px] bg-border" />
									)}
								</span>
								{status.label}
								<span className="sr-only">
									{isCurrent ? (locked ? "当前状态，已锁定" : "当前状态") : isVisited ? "已到达" : "未到达"}
								</span>
								{at ? (
									<span className="text-xs tabular-nums text-muted-foreground">{formatLocalMinute(at)}</span>
								) : null}
								{edgeRejected ? <span className="sr-only">这一步的流转被驳回过</span> : null}
							</span>
							{showArrow ? (
								<span className="relative mt-2 inline-flex">
									<ArrowRight className="size-3.5 shrink-0 text-border" aria-hidden />
									{edgeRejected ? (
										/* 被驳回过的边:小红章挂在箭头上方,一眼可见"这一步被批回过";
										   视觉是 aria-hidden,读屏/触屏用户走 sr-only 文本(挂在 li 内,不靠 hover) */
										<span
											aria-hidden
											title="这条流转被驳回过"
											className="absolute -top-2.5 left-1/2 -translate-x-1/2 inline-flex size-2.5 rounded-[2px] border-[1.5px] border-seal/65 bg-seal/10"
										/>
									) : null}
								</span>
							) : null}
						</li>
					);
				})}
			</ol>
			{otherEdges.length > 0 ? (
				<ul className="flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground" aria-label="其他转移边">
					{otherEdges.map((edge) => (
						<li key={edge.key} className={cn("inline-flex items-center gap-1", edge.rejected && "text-destructive")}>
							{labelOf(edge.from)} → {labelOf(edge.to)}
							{edge.rejected ? " · 曾被驳回" : null}
						</li>
					))}
				</ul>
			) : null}
			{otherRejected.length > 0 ? (
				<ul className="flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground" aria-label="被驳回过的流转">
					{otherRejected.map((key) => {
						const [from, to] = key.split("->");
						return (
							<li key={key} className="inline-flex items-center gap-1">
								<span
									aria-hidden
									className="inline-flex size-2.5 rounded-[2px] border-[1.5px] border-seal/65 bg-seal/10"
								/>
								{labelOf(from)} → {labelOf(to)} 曾被驳回
							</li>
						);
					})}
				</ul>
			) : null}
		</div>
	);
}

/** 动作条里的一条待办 —— 文案由页面拼(页面才有状态 label) */
type TodoItem = {
	id: string;
	/** 一句话,如「甲 发起 进行中 → 待核验」;征询是「甲 发起征询」 */
	title: string;
	/** **征询**不摊通过 / 驳回,只出「回复」(意见落成评论) */
	consult: boolean;
};

/** 待上传的回复附件(选完即传,与评论区同一 `useFileUpload` 链路) */
type ReplyFile = { id: string; name: string };
const MAX_REPLY_FILES = 10;

/**
 * 「轮到你了」动作条 —— 横向一条,就地处理指给**我**的动作。
 *
 * 两种形态(`todo.consult` 分流,同一处理入口不两处握半截):
 *  - **审批**(用户说"审批"):「通过 / 驳回」,驳回要走弹窗填原因;
 *  - **征询**:只有「回复」—— 意见 + 附件就地展开一个小输入行,提交后**意见直接落成一条评论**,
 *    动作即算处理完(征询不是审批,"通过"这个说法在这里没有意义)。
 */
export function TaskTodoStrip({
	items,
	busy,
	replyBusy,
	participants,
	onApprove,
	onReject,
	onReply,
	onView,
}: {
	items: TodoItem[];
	busy: boolean;
	replyBusy: boolean;
	/** @提及选单的候选(创建者 + 成员,去掉回复人自己;由页面给 **服务端名册**) */
	participants: readonly Participant[] | undefined;
	onApprove: (id: string) => void;
	onReject: (id: string) => void;
	onReply: (id: string, content: string, attachments: string[], mentionIds: string[], onDone: () => void) => void;
	onView: (id: string) => Promise<void>;
}) {
	const fileRef = useRef<HTMLInputElement | null>(null);
	const textRef = useRef<HTMLTextAreaElement | null>(null);
	const [replyFor, setReplyFor] = useState<string | null>(null);
	const [text, setText] = useState("");
	const [files, setFiles] = useState<ReplyFile[]>([]);
	const { uploading, pick: pickReplyFiles } = useAttachmentUpload({
		limit: MAX_REPLY_FILES,
		existing: () => files.length,
		onRows: (rows) => setFiles((prev) => [...prev, ...rows.map((row) => ({ id: row.id, name: row.originName }))]),
		resetInput: () => {
			if (fileRef.current) fileRef.current.value = "";
		},
	});
	// 选单状态挂在**回复行是否打开**上:切换待办/关闭时把 @词 的踪迹一并清掉
	const mention = useMentionPicker(participants, setText, textRef);

	/** 动手之前顺手把"已查看"打上(未查看提醒按它去重),失败不拦动作 */
	function markViewed(id: string) {
		void onView(id).catch(() => undefined);
	}

	if (items.length === 0) return null;

	function clearReply() {
		setReplyFor(null);
		setText("");
		setFiles([]);
		mention.reset();
	}

	function openReply(id: string) {
		if (uploading) return;
		if (replyFor === id) {
			clearReply();
			return;
		}
		setReplyFor(id);
		setText("");
		setFiles([]);
		mention.reset();
		requestAnimationFrame(() => textRef.current?.focus());
	}

	function submitReply(id: string) {
		if (!text.trim() || uploading || replyBusy) return;
		// 提交失败时保留输入与附件，只在成功后清空关闭。
		onReply(
			id,
			text.trim(),
			files.map((file) => file.id),
			mention.mentionIds,
			clearReply,
		);
	}

	return (
		<section className="grid gap-2 rounded-card border border-warn/30 bg-warn-soft px-3.5 py-3">
			<div className="flex flex-wrap items-center gap-1.5 text-xs font-semibold tracking-wide text-warn-fg">
				<TriangleAlert className="size-3.5 shrink-0" aria-hidden />
				轮到你了 · {items.length} 项
			</div>
			<ul className="grid gap-2">
				{items.map((item) => (
					<li key={item.id} className="grid gap-1.5 text-sm">
						<div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
							<span className="inline-flex items-center gap-1.5">
								{/* 进这条 strip 的都是轮到我且还没结的 —— 状态只有一个值,不做成字段 */}
								<span className="inline-flex h-[18px] items-center rounded bg-warn-fg/10 px-1.5 text-xs font-semibold text-warn-fg">
									待答复
								</span>
								<span className="text-foreground">{item.title}</span>
							</span>
							{!item.consult ? (
								<span className="inline-flex items-center gap-2">
									{/* 通过 / 驳回都走弹窗:理由与常用原因在弹窗里填,不在这儿直接落到不可逆动作 */}
									<Button
										variant="outline"
										size="sm"
										disabled={busy}
										onClick={() => {
											markViewed(item.id);
											onApprove(item.id);
										}}
									>
										通过
									</Button>
									<ActionButton
										tone="danger"
										disabled={busy}
										onClick={() => {
											markViewed(item.id);
											onReject(item.id);
										}}
									>
										驳回
									</ActionButton>
								</span>
							) : null}
							{item.consult ? (
								<Button
									size="sm"
									variant="outline"
									disabled={replyBusy || uploading}
									onClick={() => {
										markViewed(item.id);
										openReply(item.id);
									}}
								>
									<ReplyIcon className="size-3.5" />
									回复
								</Button>
							) : null}
						</div>
						{/* 征询的回复就一行:意见 + 附件 → 提交后意见落成一条评论,动作即结 */}
						{item.consult && replyFor === item.id ? (
							<div className="rounded-md border border-border bg-card focus-within:ring-2 focus-within:ring-ring/40">
								<MentionTextarea
									value={text}
									onChange={setText}
									mention={mention}
									textRef={textRef}
									rows={2}
									placeholder="把意见写在这里,发表后进评论区…(可用 @ 提及成员)"
									ariaLabel="回复意见"
									className="block w-full resize-none bg-transparent px-3 py-2 text-sm leading-relaxed placeholder:text-muted-foreground"
								/>
								{files.length > 0 ? (
									<div className="flex flex-wrap gap-1.5 px-3 pt-2">
										{files.map((file) => (
											<AttachmentChip
												key={file.id}
												file={file}
												onRemove={(id) => setFiles((prev) => prev.filter((row) => row.id !== id))}
											/>
										))}
									</div>
								) : null}
								<div className="flex flex-wrap items-center justify-between gap-2 px-3 py-2">
									<span className="inline-flex min-w-0 flex-1 items-center gap-1.5 text-xs text-muted-foreground">
										<Paperclip className="size-3.5 shrink-0" aria-hidden />
										<input
											ref={fileRef}
											type="file"
											multiple
											className="min-w-0 flex-1 text-xs text-muted-foreground file:mr-2 file:cursor-pointer file:rounded-md file:border-0 file:bg-muted file:px-2 file:py-0.5 file:text-xs hover:file:bg-muted/70"
											aria-label="选择回复附件"
											onChange={(event) => void pickReplyFiles(event.target.files)}
										/>
										{uploading ? "上传中…" : null}
									</span>
									<span className="ml-auto inline-flex shrink-0 items-center gap-2">
										<Button size="sm" variant="ghost" disabled={replyBusy || uploading} onClick={clearReply}>
											取消
										</Button>
										<Button
											size="sm"
											disabled={replyBusy || uploading || text.trim().length === 0}
											onClick={() => submitReply(item.id)}
										>
											{replyBusy ? "发表中…" : "发表"}
										</Button>
									</span>
								</div>
							</div>
						) : null}
					</li>
				))}
			</ul>
		</section>
	);
}
