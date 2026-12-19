import type * as React from "react";

import { cn } from "#/lib/utils";

/**
 * 卡片 —— 静置 1px 描边;卡片是最多的容器,任何装饰线都会在长列表里变成噪音。
 * 只有整卡可点时才传 `interactive`:悬停加深描边、抬一层阴影,不做位移。
 */
function Card({
	className,
	size = "default",
	interactive = false,
	...props
}: React.ComponentProps<"div"> & {
	size?: "default" | "sm";
	interactive?: boolean;
}) {
	return (
		<div
			data-slot="card"
			data-size={size}
			className={cn(
				"relative flex flex-col gap-5 overflow-hidden rounded-card border border-border bg-card text-card-foreground",
				interactive &&
					"transition-[border-color,box-shadow] duration-150 ease-brand hover:border-border-strong hover:shadow-raise-1 active:shadow-raise-2",
				className,
			)}
			{...props}
		/>
	);
}

function CardHeader({ className, ...props }: React.ComponentProps<"div">) {
	return <div data-slot="card-header" className={cn("flex flex-col gap-1 px-5 pt-5", className)} {...props} />;
}

function CardTitle({ className, ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="card-title"
			className={cn("font-heading text-[15px] leading-snug font-semibold text-foreground text-balance", className)}
			{...props}
		/>
	);
}

function CardDescription({ className, ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="card-description"
			className={cn("text-sm leading-relaxed text-muted-foreground text-pretty", className)}
			{...props}
		/>
	);
}

function CardAction({ className, ...props }: React.ComponentProps<"div">) {
	return <div data-slot="card-action" className={cn("self-start justify-self-end", className)} {...props} />;
}

function CardContent({ className, ...props }: React.ComponentProps<"div">) {
	return <div data-slot="card-content" className={cn("flex-1 px-5 pb-5", className)} {...props} />;
}

function CardFooter({ className, ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="card-footer"
			className={cn("flex items-center border-t border-border bg-secondary/40 px-5 py-3.5", className)}
			{...props}
		/>
	);
}

export { Card, CardHeader, CardFooter, CardTitle, CardAction, CardDescription, CardContent };
