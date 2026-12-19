import { Trash2 } from "lucide-react";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { LongPressDeleteButton } from "#/components/ui/long-press-delete-button";

/**
 * 通用确认 Dialog —— 单条/批量删除等"危险操作确认"场景复用。
 * page/模块里不再重复写 Dialog 样板。
 *
 * 非删除类的二次确认传 `confirmVariant="default"` 与 `pendingText`,
 * 避免出现"红按钮 + 写着『删除中…』"这种串味文案。
 */
export function ConfirmDialog({
	open,
	onOpenChange,
	title,
	description,
	confirmText = "删除",
	isPending = false,
	pendingText = "删除中…",
	confirmVariant = "destructive",
	longPress = false,
	onConfirm,
}: {
	open: boolean;
	onOpenChange: (v: boolean) => void;
	title: string;
	description: string;
	confirmText?: string;
	isPending?: boolean;
	/** 提交中的按钮文案(默认「删除中…」) */
	pendingText?: string;
	/** 确认按钮样式:危险操作默认 destructive;正向操作传 default */
	confirmVariant?: "destructive" | "default" | "outline";
	/** 危险删除改用「长按 1.2 秒」按钮,防误触 */
	longPress?: boolean;
	onConfirm: () => void;
}) {
	return (
		<Dialog
			open={open}
			onOpenChange={(v) => {
				if (!v) onOpenChange(false);
			}}
		>
			<DialogContent className="ux u436">
				<DialogHeader>
					<div className="u436-head">
						{confirmVariant === "destructive" ? (
							<span className="u436-icon" aria-hidden="true">
								<Trash2 className="size-5" />
							</span>
						) : null}
						<div className="grid gap-1">
							<DialogTitle>{title}</DialogTitle>
							<DialogDescription>{description}</DialogDescription>
						</div>
					</div>
				</DialogHeader>
				<DialogFooter className={longPress && confirmVariant === "destructive" ? "items-center" : undefined}>
					<Button variant="ghost" className="u436-cancel" onClick={() => onOpenChange(false)} disabled={isPending}>
						取消
					</Button>
					{longPress && confirmVariant === "destructive" ? (
						<LongPressDeleteButton
							label={confirmText === "删除" ? "长按删除" : confirmText}
							pendingLabel={pendingText}
							pending={isPending}
							onConfirm={onConfirm}
						/>
					) : (
						<Button
							variant={confirmVariant}
							className="u436-confirm"
							loading={isPending}
							onClick={onConfirm}
							disabled={isPending}
						>
							{isPending ? pendingText : confirmText}
						</Button>
					)}
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
