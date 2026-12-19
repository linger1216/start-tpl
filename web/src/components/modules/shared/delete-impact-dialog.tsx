import { ShieldAlert } from "lucide-react";
import { useEffect, useMemo, useState } from "react";

import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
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
import { LongPressDeleteButton } from "#/components/ui/long-press-delete-button";
import { Radio, RadioGroup } from "#/components/ui/radio-group";
import { SkeletonList } from "#/components/ui/skeleton";
import { DELETE_IMPACT_ACTION_LABELS, DELETE_IMPACT_KIND_PATHS, type DeleteImpact } from "#/lib/api/data-system";

export type DeleteImpactDialogProps = {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	title: string;
	description?: string;
	impact?: DeleteImpact;
	loading?: boolean;
	error?: string | null;
	onRetry?: () => void;
	pending?: boolean;
	pendingText?: string;
	/** 危险删除改用「长按 1.2 秒」按钮,防误触 */
	longPress?: boolean;
	onConfirm: (options: { force: boolean; choice: string }) => void;
};

/**
 * 危险删除确认弹窗:先列阻塞引用与连带影响,管理员可选处理方式并二次确认。
 * 普通删除(无引用)不强制额外勾选;阻塞项没有可选强制方式时确认按钮禁用。
 */
export function DeleteImpactDialog({
	open,
	onOpenChange,
	title,
	description = "删除前先确认引用关系与影响范围。",
	impact,
	loading = false,
	error,
	onRetry,
	pending = false,
	pendingText = "删除中…",
	longPress = false,
	onConfirm,
}: DeleteImpactDialogProps) {
	const [choice, setChoice] = useState("keep");
	const [ack, setAck] = useState(false);
	useEffect(() => {
		if (open) {
			setChoice("keep");
			setAck(false);
		}
	}, [open]);

	const blockers = impact?.blockers ?? [];
	const effects = impact?.effects ?? [];
	const choices = impact?.choices ?? [];
	const hasBlockers = blockers.length > 0;
	const selectedChoice = useMemo(() => choices.find((item) => item.key === choice), [choices, choice]);
	const forced = hasBlockers && choice !== "keep";
	const canConfirm =
		!loading && !error && Boolean(impact) && (!hasBlockers || (forced && (selectedChoice ? ack : false)));
	const pendingLabel = forced ? "强制删除中…" : pendingText;

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!next && pending) return;
				onOpenChange(next);
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-lg`}>
				<DialogHeader>
					<DialogTitle className="flex items-center gap-2">
						<ShieldAlert className="size-4 text-destructive" />
						{title}
					</DialogTitle>
					<DialogDescription>{description}</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-4">
					{loading ? (
						<SkeletonList rows={3} avatar={false} />
					) : error ? (
						<div className="space-y-3">
							<Alert variant="danger" title="无法检查引用关系">
								{error}
							</Alert>
							{onRetry ? (
								<Button size="sm" variant="outline" onClick={onRetry}>
									重新检查
								</Button>
							) : null}
						</div>
					) : impact ? (
						<>
							{hasBlockers ? (
								<section className="space-y-2">
									<h3 className="text-xs font-semibold tracking-wide text-muted-foreground">需要先处理</h3>
									<div className="space-y-2">
										{blockers.map((group) => (
											<div
												key={`${group.kind}-${group.message}`}
												className="rounded-md border border-warn/30 bg-warn-soft/50 px-3 py-2"
											>
												<div className="flex items-start justify-between gap-2">
													<p className="text-sm font-medium text-foreground">
														{group.label} · {group.count}
													</p>
													{DELETE_IMPACT_KIND_PATHS[group.kind] ? (
														<a
															href={DELETE_IMPACT_KIND_PATHS[group.kind]}
															className="shrink-0 text-xs text-primary underline-offset-2 hover:underline"
														>
															去处理
														</a>
													) : null}
												</div>
												{group.message ? <p className="mt-1 text-xs text-muted-foreground">{group.message}</p> : null}
												{group.items?.length ? (
													<ul className="mt-1.5 space-y-0.5 text-xs text-muted-foreground">
														{group.items.map((item) => (
															<li key={item.id} className="truncate">
																{item.name || item.id}
															</li>
														))}
														{group.count > (group.items?.length ?? 0) ? (
															<li>… 还有 {group.count - group.items.length} 项</li>
														) : null}
													</ul>
												) : null}
											</div>
										))}
									</div>
								</section>
							) : null}

							{effects.length > 0 ? (
								<section className="space-y-2">
									<h3 className="text-xs font-semibold tracking-wide text-muted-foreground">删除后影响</h3>
									<ul className="divide-y divide-border rounded-md border border-border">
										{effects.map((effect) => (
											<li
												key={`${effect.kind}-${effect.action}`}
												className="flex items-center justify-between gap-3 px-3 py-2 text-sm"
											>
												<span className="text-foreground">{effect.label}</span>
												<span className="shrink-0 text-xs text-muted-foreground">
													{DELETE_IMPACT_ACTION_LABELS[effect.action] ?? effect.action} · {effect.count} 条
												</span>
											</li>
										))}
									</ul>
								</section>
							) : !hasBlockers ? (
								<p className="text-sm text-muted-foreground">未发现引用或连带影响。</p>
							) : null}

							{hasBlockers ? (
								impact.forceAllowed && choices.length > 0 ? (
									<section className="space-y-2">
										<h3 className="text-xs font-semibold tracking-wide text-muted-foreground">处理方式</h3>
										<RadioGroup value={choice} onValueChange={(value) => setChoice(String(value))}>
											<Radio value="keep">暂不删除，先去处理引用</Radio>
											{choices.map((item) => (
												<Radio key={item.key} value={item.key}>
													{item.label}
												</Radio>
											))}
										</RadioGroup>
										{selectedChoice?.description ? (
											<Alert variant="danger" title="强制删除的后果">
												{selectedChoice.description}
											</Alert>
										) : null}
										{forced ? (
											<label
												htmlFor="delete-impact-ack"
												className="flex cursor-pointer items-start gap-2 rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm"
											>
												<Checkbox
													id="delete-impact-ack"
													checked={ack}
													onCheckedChange={(checked) => setAck(checked === true)}
													aria-label="我已了解后果并确认强制删除"
												/>
												<span className="text-foreground">我已了解后果，确认强制删除这些关联数据</span>
											</label>
										) : null}
									</section>
								) : (
									<Alert variant="warn" title="暂时不能删除">
										仍有引用，请先到对应页面处理；只有管理员可以选择强制删除。
									</Alert>
								)
							) : null}
						</>
					) : null}
				</DialogBody>
				<DialogFooter className={longPress ? "items-center" : undefined}>
					<Button
						variant="ghost"
						disabled={pending}
						onClick={() => {
							onOpenChange(false);
						}}
					>
						取消
					</Button>
					{longPress ? (
						<LongPressDeleteButton
							label={forced ? "长按强制删除" : "长按删除"}
							pendingLabel={pendingLabel}
							pending={pending}
							disabled={!canConfirm || pending}
							onConfirm={() => {
								if (!impact) return;
								onConfirm({ force: forced, choice: forced ? choice : "" });
							}}
						/>
					) : (
						<Button
							variant="destructive"
							disabled={!canConfirm || pending}
							onClick={() => {
								if (!impact) return;
								onConfirm({ force: forced, choice: forced ? choice : "" });
							}}
						>
							{pending ? pendingLabel : forced ? "强制删除" : "确认删除"}
						</Button>
					)}
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
