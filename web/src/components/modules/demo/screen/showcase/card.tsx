import { CalendarDays, Maximize2, Minimize2, Minus, Play, Plus, RefreshCw, RotateCcw } from "lucide-react";
import type { ButtonHTMLAttributes, CSSProperties, ReactNode } from "react";

import { cn } from "#/lib/utils";
import { ShowcaseConfigPopover } from "./config";

export type ShowcaseGroup = {
	key: string;
	component: string;
	note: string;
	cards: ReactNode[];
};

function actionIcon(label: string) {
	if (label.includes("全屏")) return label.includes("退出") ? Minimize2 : Maximize2;
	if (label.includes("排水") || label.startsWith("-")) return Minus;
	if (label.includes("加水") || label.startsWith("+")) return Plus;
	if (label.includes("重播") || label.includes("重新")) return RotateCcw;
	if (label.includes("本周") || label.includes("上周")) return CalendarDays;
	if (label.includes("切换") || label.includes("翻转") || label.includes("刷新") || label.includes("横竖"))
		return RefreshCw;
	return Play;
}

export function ShowcaseCard({
	status,
	actions,
	config,
	children,
	className,
}: {
	status?: ReactNode;
	actions?: ReactNode;
	config?: ReactNode;
	children: ReactNode;
	className?: string;
}) {
	return (
		<article className={cn("showcase-card", className)}>
			<div className="showcase-panel-content">{children}</div>
			<div className="showcase-panel-tools">
				<span className="showcase-panel-live">
					<i className="scenario-dot is-ok is-pulse" />
					实时
				</span>
				{actions}
				{config ? <ShowcaseConfigPopover>{config}</ShowcaseConfigPopover> : null}
			</div>
			{status ? <div className="showcase-sr-only showcase-status">{status}</div> : null}
		</article>
	);
}

export function ShowcaseScene({
	title,
	eyebrow,
	children,
	className,
	style,
}: {
	title: string;
	eyebrow: string;
	children: ReactNode;
	className?: string;
	style?: CSSProperties;
}) {
	return (
		<div className={cn("widget-scene", className)} style={style}>
			<header className="widget-scene-head">
				<div className="widget-scene-title">
					<strong>{title}</strong>
					<small>{eyebrow}</small>
				</div>
			</header>
			<div className="widget-scene-body">{children}</div>
		</div>
	);
}

export function ShowcaseButton({
	active,
	children,
	className,
	type = "button",
	...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { active?: boolean }) {
	if (typeof children === "string") {
		const Icon = actionIcon(children);
		return (
			<button
				type={type}
				className={cn("showcase-btn", active && "is-active", className)}
				aria-label={children}
				title={children}
				{...props}
			>
				<Icon aria-hidden="true" />
			</button>
		);
	}
	return (
		<button type={type} className={cn("showcase-btn", active && "is-active", className)} {...props}>
			{children}
		</button>
	);
}
