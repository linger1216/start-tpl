import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AtSign, MessageSquare } from "lucide-react";
import { useMemo, useRef, useState } from "react";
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
import { MultiSelect, type MultiSelectOption } from "#/components/ui/multi-select";
import { SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { Textarea } from "#/components/ui/textarea";
import { useHasPerm } from "#/hooks/use-perms";
import { sessionQueryOptions } from "#/lib/api/auth";
import { biApi, type CommentItem } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { apiTables } from "#/lib/api/trpc-compat";
import { formatLocalMinute } from "#/lib/time";
import { type ShareTargetRef, shareTargetTypeLabel } from "./model";

const COMMENT_MAX_LENGTH = 2000;

type ReplyTarget = { rootId: string; authorId: string; authorName: string; nested: boolean };

function commentAuthorName(comment: CommentItem): string {
	return comment.user.name.trim() || comment.user.email.trim() || "未知用户";
}

/**
 * 评论弹窗:根评论 + 回复两层结构,支持回复、@ 提及与删除(自己的评论)。
 *
 * 弹窗本体不出滚动条:评论列表在内部区域滚动,输入区固定在底部;`parentId` 始终指向
 * 根评论(服务端只组装两层结构),对某条回复点「回复」时展示的是被回复人的姓名。
 */
export function BiCommentDialog({ target, onClose }: { target: ShareTargetRef; onClose: () => void }) {
	const queryClient = useQueryClient();
	const textareaRef = useRef<HTMLTextAreaElement>(null);
	const canAddComment = useHasPerm("sys:bi_comment:add");
	const canRemoveComment = useHasPerm("sys:bi_comment:remove");
	const sessionQuery = useQuery(sessionQueryOptions());
	const meId = sessionQuery.data?.id ?? null;

	const [content, setContent] = useState("");
	const [replyTarget, setReplyTarget] = useState<ReplyTarget | null>(null);
	const [mentionIds, setMentionIds] = useState<string[]>([]);
	const [mentionOpen, setMentionOpen] = useState(false);
	const [pendingDeleteId, setPendingDeleteId] = useState<string | null>(null);
	const [localError, setLocalError] = useState<string | null>(null);

	const commentsQuery = useQuery(
		biApi.comments.list.queryOptions({ targetType: target.targetType, targetId: target.targetId }),
	);
	const usersQuery = useQuery({ ...apiTables.user.list.queryOptions(), enabled: mentionOpen });

	const userOptions: MultiSelectOption[] = useMemo(
		() =>
			(usersQuery.data ?? [])
				.filter((user) => user.status === 1 && user.id !== meId)
				.map((user) => {
					const label = user.name?.trim() || user.email || "未命名用户";
					const email = user.email?.trim() ?? "";
					return { value: user.id, label, hint: email && email !== label ? email : undefined };
				}),
		[usersQuery.data, meId],
	);
	const mentionNameById = useMemo(
		() => new Map((usersQuery.data ?? []).map((user) => [user.id, user.name?.trim() || user.email || "未知用户"])),
		[usersQuery.data],
	);

	const createMutation = useMutation(
		biApi.comments.create.mutationOptions({
			onSuccess: async () => {
				await queryClient.invalidateQueries(biApi.comments.pathFilter());
			},
		}),
	);
	const removeMutation = useMutation(
		biApi.comments.remove.mutationOptions({
			onSuccess: async (_result, variables) => {
				await queryClient.invalidateQueries(biApi.comments.pathFilter());
				setPendingDeleteId(null);
				setReplyTarget((previous) => (previous?.rootId === variables.id ? null : previous));
				toast.success("已删除评论");
			},
			onError: (error) => {
				setPendingDeleteId(null);
				toastApiError(error);
			},
		}),
	);
	const inputLocked = createMutation.isPending || removeMutation.isPending;

	const comments = commentsQuery.data ?? [];
	const commentsError = commentsQuery.isError ? toApiError(commentsQuery.error).message : null;
	const submitError = localError ?? (createMutation.isError ? toApiError(createMutation.error).message : null);

	function startReply(rootId: string, authorId: string, authorName: string, nested: boolean) {
		setReplyTarget({ rootId, authorId, authorName, nested });
		setLocalError(null);
		createMutation.reset();
		textareaRef.current?.focus();
	}

	function submitComment() {
		if (createMutation.isPending || !canAddComment) return;
		setLocalError(null);
		const trimmed = content.trim();
		if (!trimmed) {
			setLocalError("请填写评论内容");
			return;
		}
		if (Array.from(trimmed).length > COMMENT_MAX_LENGTH) {
			setLocalError(`评论内容不能超过 ${COMMENT_MAX_LENGTH} 个字符`);
			return;
		}
		const replying = replyTarget !== null;
		const autoMentionIds =
			replyTarget?.nested && replyTarget.authorId && replyTarget.authorId !== meId ? [replyTarget.authorId] : [];
		const mentionPayload = Array.from(new Set([...mentionIds, ...autoMentionIds]));
		createMutation.mutate(
			{
				targetType: target.targetType,
				targetId: target.targetId,
				content: trimmed,
				...(replyTarget ? { parentId: replyTarget.rootId } : {}),
				...(mentionPayload.length > 0 ? { mentions: mentionPayload } : {}),
			},
			{
				onSuccess: () => {
					setContent("");
					setReplyTarget(null);
					setMentionIds([]);
					setMentionOpen(false);
					setLocalError(null);
					toast.success(replying ? "已发表回复" : "已发表评论");
				},
			},
		);
	}

	function renderCommentActions(comment: CommentItem, rootId: string, nested: boolean) {
		const deletable = canRemoveComment && Boolean(meId) && comment.user.id === meId;
		const confirming = pendingDeleteId === comment.id;
		const deleting = removeMutation.isPending && removeMutation.variables?.id === comment.id;
		return (
			<div className="flex flex-wrap items-center gap-3 pt-0.5">
				{canAddComment ? (
					<ActionButton
						disabled={inputLocked}
						onClick={() => startReply(rootId, comment.user.id, commentAuthorName(comment), nested)}
					>
						回复
					</ActionButton>
				) : null}
				{deletable ? (
					confirming ? (
						<>
							<span className="text-xs text-destructive">确认删除？</span>
							<ActionButton
								tone="danger"
								disabled={removeMutation.isPending}
								onClick={() => removeMutation.mutate({ id: comment.id })}
							>
								{deleting ? "删除中…" : "确认删除"}
							</ActionButton>
							<ActionButton disabled={removeMutation.isPending} onClick={() => setPendingDeleteId(null)}>
								取消
							</ActionButton>
						</>
					) : (
						<ActionButton tone="danger" disabled={inputLocked} onClick={() => setPendingDeleteId(comment.id)}>
							删除
						</ActionButton>
					)
				) : null}
			</div>
		);
	}

	function renderCommentBody(comment: CommentItem, rootId: string, nested: boolean) {
		const mentions = comment.mentions ?? [];
		return (
			<article key={comment.id} className="flex items-start gap-2.5">
				<Avatar name={commentAuthorName(comment)} size={nested ? "xs" : "sm"} />
				<div className="min-w-0 flex-1">
					<div className="flex flex-wrap items-baseline gap-2">
						<span className="text-sm font-medium text-foreground">{commentAuthorName(comment)}</span>
						<span className="text-xs tabular-nums text-muted-foreground">
							{formatLocalMinute(comment.createdAt) || "—"}
						</span>
						{meId && comment.user.id === meId ? (
							<Tag variant="outline" className="text-[11px] text-muted-foreground">
								我
							</Tag>
						) : null}
					</div>
					<p className="mt-0.5 text-sm leading-relaxed break-words whitespace-pre-wrap text-foreground">
						{comment.content}
					</p>
					{mentions.length > 0 ? (
						<div className="mt-1 flex flex-wrap gap-1">
							{mentions.map((mention) => (
								<Tag key={mention.id} variant="secondary" className="text-xs">
									@{mention.user.name.trim() || mention.user.email.trim() || "未知用户"}
								</Tag>
							))}
						</div>
					) : null}
					{renderCommentActions(comment, rootId, nested)}
				</div>
			</article>
		);
	}

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !inputLocked) onClose();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">评论 · {target.targetName.trim() || "资源"}</DialogTitle>
					<DialogDescription>
						查看并参与这条{shareTargetTypeLabel(target.targetType)}的讨论；回复与 @ 提及会向相关同事发送站内通知。
					</DialogDescription>
				</DialogHeader>

				<DialogBody className="flex min-h-0 flex-1 flex-col gap-3 pr-1">
					<div className="max-h-[46vh] min-h-32 flex-1 overflow-y-auto pr-1">
						{commentsQuery.isPending ? (
							<SkeletonList rows={3} />
						) : commentsError ? (
							<div className="space-y-2">
								<Alert variant="danger" title="读取评论失败">
									{commentsError}
								</Alert>
								<Button variant="outline" size="xs" onClick={() => void commentsQuery.refetch()}>
									重试
								</Button>
							</div>
						) : comments.length === 0 ? (
							<div className="flex min-h-36 flex-col items-center justify-center gap-1 rounded-md border border-dashed border-border px-4 py-6 text-center">
								<MessageSquare className="size-5 text-muted-foreground" aria-hidden />
								<p className="text-sm font-medium text-foreground">还没有评论</p>
								<p className="text-xs text-muted-foreground">写下第一条评论，或用「提及用户」@ 同事一起讨论。</p>
							</div>
						) : (
							<div className="divide-y divide-border">
								{comments.map((root) => {
									const replies = root.replies ?? [];
									return (
										<div key={root.id} className="py-3 first:pt-0 last:pb-0">
											{renderCommentBody(root, root.id, false)}
											{replies.length > 0 ? (
												<div className="mt-3 ml-8 space-y-3">
													{replies.map((reply) => renderCommentBody(reply, root.id, true))}
												</div>
											) : null}
										</div>
									);
								})}
							</div>
						)}
					</div>

					{canAddComment ? (
						<div className="shrink-0 space-y-2 border-t border-border pt-3">
							{replyTarget ? (
								<div className="flex flex-wrap items-center gap-2 rounded-md bg-muted/50 px-2.5 py-1.5">
									<span className="text-xs text-foreground">回复 @{replyTarget.authorName}</span>
									<ActionButton disabled={createMutation.isPending} onClick={() => setReplyTarget(null)}>
										取消回复
									</ActionButton>
								</div>
							) : null}

							{mentionOpen ? (
								<div className="rounded-md border border-border bg-card p-2">
									<MultiSelect
										options={userOptions}
										value={mentionIds}
										onChange={setMentionIds}
										placeholder="搜索姓名 / 邮箱…"
										emptyText={usersQuery.isError ? "用户列表读取失败" : "没有匹配的用户"}
										minHeight={88}
										maxHeight={160}
									/>
								</div>
							) : mentionIds.length > 0 ? (
								<div className="flex flex-wrap gap-1">
									{mentionIds.map((id) => (
										<Tag key={id} variant="secondary" className="text-xs">
											@{mentionNameById.get(id) ?? id}
										</Tag>
									))}
								</div>
							) : null}

							<Textarea
								ref={textareaRef}
								id="bi-comment-content"
								value={content}
								aria-label="评论内容"
								aria-invalid={Boolean(submitError)}
								placeholder={
									replyTarget ? `回复 @${replyTarget.authorName}…` : "写下评论；需要同事关注时用「提及用户」@ 对方…"
								}
								maxLength={COMMENT_MAX_LENGTH}
								rows={3}
								disabled={createMutation.isPending}
								className="min-h-20 max-h-40 text-sm"
								onChange={(event) => {
									setContent(event.target.value);
									setLocalError(null);
									createMutation.reset();
								}}
								onKeyDown={(event) => {
									if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
										event.preventDefault();
										submitComment();
									}
								}}
							/>

							<div className="flex flex-wrap items-center justify-between gap-2">
								<div className="flex flex-wrap items-center gap-2">
									<Button
										type="button"
										variant="outline"
										size="xs"
										aria-expanded={mentionOpen}
										onClick={() => setMentionOpen((open) => !open)}
									>
										<AtSign />
										提及用户{mentionIds.length > 0 ? ` · ${mentionIds.length}` : ""}
									</Button>
									<span className="text-xs tabular-nums text-muted-foreground">
										{Array.from(content).length} / {COMMENT_MAX_LENGTH}
									</span>
								</div>
								<span className="text-xs text-muted-foreground">Ctrl / ⌘ + Enter 发送</span>
							</div>

							{submitError ? (
								<Alert variant="danger" title="无法发表评论">
									{submitError}
								</Alert>
							) : null}
						</div>
					) : (
						<Alert variant="info">当前账号没有发表评论权限，可以先查看已有讨论。</Alert>
					)}
				</DialogBody>

				<DialogFooter>
					<Button type="button" variant="ghost" disabled={inputLocked} onClick={onClose}>
						关闭
					</Button>
					{canAddComment ? (
						<Button type="button" loading={createMutation.isPending} disabled={!content.trim()} onClick={submitComment}>
							{replyTarget ? "发表回复" : "发表评论"}
						</Button>
					) : null}
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
