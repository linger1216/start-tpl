import type * as React from "react";

import { cn } from "#/lib/utils";

/**
 * **行内警示 / 批注**:细描边 + 极淡软底 + 版记小标 + 正文。
 * 不用左竖条 —— 竖条在长表单里会和输入框边框抢注意力。
 *
 * 语义:
 *  - `info`    中性说明(默认)
 *  - `success` 墨绿 —— 通过类结论
 *  - `warn`    赭黄 —— 提醒(重复跳过、缓存未过期)
 *  - `danger`  正红 —— 驳回原因 / 不可逆后果预告
 *
 * 何时**不用**它:一次性的操作反馈(toast)、弹窗(ConfirmDialog/Dialog)、
 * 表单字段级错误(aria-invalid + 描述文字,不占一整个 Alert)。
 */

export type AlertVariant = "info" | "success" | "warn" | "danger";

const VARIANT: Record<AlertVariant, { box: string; title: string }> = {
	info: { box: "border-border bg-muted/50", title: "text-foreground" },
	success: { box: "border-success/25 bg-success-soft", title: "text-success-fg" },
	warn: { box: "border-warn/25 bg-warn-soft", title: "text-warn-fg" },
	danger: { box: "border-danger/25 bg-danger-soft", title: "text-danger-fg" },
};

export function Alert({
	variant = "info",
	title,
	children,
	className,
}: {
	variant?: AlertVariant;
	/** 版记小标(如「批注」「注意」);不传则只渲染正文 */
	title?: string;
	children: React.ReactNode;
	className?: string;
}) {
	const tone = VARIANT[variant];
	return (
		<div
			className={cn(
				"rounded-md border px-3 py-2 animate-in fade-in-0 slide-in-from-bottom-1 duration-200 ease-brand",
				tone.box,
				className,
			)}
		>
			{title ? <span className={cn("block text-xs font-medium tracking-wide", tone.title)}>{title}</span> : null}
			<div className={cn("text-sm leading-relaxed text-foreground", title && "mt-1")}>{children}</div>
		</div>
	);
}
