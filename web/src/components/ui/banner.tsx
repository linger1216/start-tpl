import { CircleCheck, CircleX, Info, TriangleAlert, X } from "lucide-react";
import { type ReactNode, useEffect, useState } from "react";

import { cn } from "#/lib/utils";

/**
 * **横幅提示** —— 页面顶部/内容上方的一条常驻提示,可带操作与关闭。
 *
 * 与 `Alert` 的分工:
 *  - `Banner` 是**页面级的一行提示**(未读通知、公告、功能引导),整条横跨内容区,
 *    默认可关闭,带粗体标题 + 说明 + 可选动作;
 *  - `Alert` 是**块级批注**(表单错误、导入警告),多行正文、不关闭。
 *
 * 视觉沿用 Alert 的语义配色(细描边 + 极淡软底,不加竖条),入场/收起只做
 * 轻微的位移淡入淡出,不做脉冲或循环动画。
 */
export type BannerVariant = "info" | "success" | "warn" | "danger";

const VARIANT: Record<BannerVariant, { box: string; title: string; icon: string; Icon: typeof Info }> = {
	info: { box: "border-border bg-muted/50", title: "text-foreground", icon: "text-muted-foreground", Icon: Info },
	success: {
		box: "border-success/25 bg-success-soft",
		title: "text-success-fg",
		icon: "text-success-fg",
		Icon: CircleCheck,
	},
	warn: { box: "border-warn/25 bg-warn-soft", title: "text-warn-fg", icon: "text-warn-fg", Icon: TriangleAlert },
	danger: { box: "border-danger/25 bg-danger-soft", title: "text-danger-fg", icon: "text-danger-fg", Icon: CircleX },
};

/** 收起动画时长,与下面的 duration-150 对齐 */
const LEAVE_MS = 150;

export function Banner({
	variant = "info",
	icon,
	title,
	children,
	action,
	dismissible = true,
	onDismiss,
	className,
}: {
	variant?: BannerVariant;
	icon?: ReactNode;
	/** 粗体标题(左侧标签);不传则只渲染正文 */
	title?: ReactNode;
	children?: ReactNode;
	/** 右侧动作区(链接或按钮),放在关闭按钮之前 */
	action?: ReactNode;
	dismissible?: boolean;
	onDismiss?: () => void;
	className?: string;
}) {
	const tone = VARIANT[variant];
	const Icon = tone.Icon;
	const [hidden, setHidden] = useState(false);
	const [leaving, setLeaving] = useState(false);

	useEffect(() => {
		if (!leaving) return;
		const timer = window.setTimeout(() => setHidden(true), LEAVE_MS);
		return () => window.clearTimeout(timer);
	}, [leaving]);

	if (hidden) return null;

	return (
		<div
			role="status"
			data-slot="banner"
			className={cn(
				"flex items-center justify-between gap-3 rounded-card border px-4 py-3 transition-[opacity,transform] duration-150 ease-brand",
				"animate-in fade-in-0 slide-in-from-bottom-1",
				tone.box,
				leaving && "pointer-events-none -translate-y-1 opacity-0",
				className,
			)}
		>
			<div className="flex min-w-0 flex-1 flex-col gap-0.5 sm:flex-row sm:items-center sm:gap-2">
				<span className={cn("flex shrink-0 items-center gap-1.5", tone.icon)}>
					{icon ?? <Icon className="size-4 shrink-0" aria-hidden />}
					{title ? <strong className={cn("text-sm font-medium", tone.title)}>{title}</strong> : null}
				</span>
				{children ? (
					<span className="min-w-0 text-sm leading-relaxed break-words text-foreground text-pretty">{children}</span>
				) : null}
			</div>
			<div className="flex shrink-0 items-center gap-1">
				{action}
				{dismissible ? (
					<button
						type="button"
						aria-label="关闭提示"
						className="grid size-6 place-items-center rounded-md text-muted-foreground transition-colors duration-150 hover:bg-foreground/5 hover:text-foreground"
						onClick={() => {
							setLeaving(true);
							onDismiss?.();
						}}
					>
						<X className="size-3.5" aria-hidden />
					</button>
				) : null}
			</div>
		</div>
	);
}
