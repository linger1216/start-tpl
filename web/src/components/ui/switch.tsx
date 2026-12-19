import type * as React from "react";
import { useState } from "react";
import { cn } from "#/lib/utils";

/**
 * Switch 开关(无第三方依赖,纯 Tailwind + #433 弹簧滑块)。
 * 用法:<Switch checked={on} onCheckedChange={setOn} />
 */
export function Switch({
	checked,
	onCheckedChange,
	disabled,
	className,
	label,
	...props
}: Omit<React.ComponentProps<"button">, "onChange" | "onClick" | "role" | "type"> & {
	checked: boolean;
	onCheckedChange: (v: boolean) => void;
	disabled?: boolean;
	className?: string;
	/** 可选:开关右侧文字(与开关同排) */
	label?: string;
}) {
	const [pressed, setPressed] = useState(false);

	return (
		<button
			{...props}
			type="button"
			role="switch"
			aria-checked={checked}
			disabled={disabled}
			data-pressed={pressed}
			onClick={() => onCheckedChange(!checked)}
			onPointerDown={() => setPressed(true)}
			onPointerUp={() => setPressed(false)}
			onPointerLeave={() => setPressed(false)}
			onPointerCancel={() => setPressed(false)}
			onKeyDown={(event) => {
				if (event.key === " ") setPressed(true);
				props.onKeyDown?.(event);
			}}
			onKeyUp={(event) => {
				if (event.key === " ") setPressed(false);
				props.onKeyUp?.(event);
			}}
			className={cn(
				"ux group inline-flex items-center gap-2 rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:cursor-not-allowed disabled:opacity-40",
				className,
			)}
		>
			<span
				data-slot="switch-track"
				data-checked={checked}
				data-pressed={pressed}
				className="u433-sw inline-flex shrink-0 items-center"
			>
				<span data-slot="switch-thumb" className="u433-sw-thumb pointer-events-none" />
			</span>
			{label && <span className="text-xs text-foreground">{label}</span>}
		</button>
	);
}
