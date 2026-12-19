import type { CSSProperties } from "react";

import { cn } from "#/lib/utils";

/**
 * 全站统一进度条 —— 只有一个形态:
 *  - 确定进度:细轨道 + 主色填充,进度变化用 `transform: scaleX` 平滑过渡;
 *  - 不定进度(排队 / 取数中):同一轨道上一条柔和的滑块单向缓慢掠过,不用两段追逐或闪烁。
 *
 * 轨道、填充与圆角都走项目语义 token;`prefers-reduced-motion` 下停住动画,仍保留进度语义。
 */
export function Progress({
	value,
	ariaLabel = "进度",
	className,
}: {
	/** 0–100;传 `null` / `undefined` 表示不定进度 */
	value?: number | null;
	ariaLabel?: string;
	className?: string;
}) {
	const indeterminate = value == null || !Number.isFinite(value);
	const percent = indeterminate ? null : Math.max(0, Math.min(100, value));
	return (
		<div
			role="progressbar"
			aria-label={ariaLabel}
			aria-valuemin={0}
			aria-valuemax={100}
			aria-valuenow={percent == null ? undefined : Math.round(percent)}
			data-slot="progress"
			className={cn("ui-progress", className)}
		>
			<span
				data-slot="progress-fill"
				aria-hidden="true"
				className={cn("ui-progress-fill", indeterminate && "is-indeterminate")}
				style={percent == null ? undefined : ({ "--p": percent / 100 } as CSSProperties)}
			/>
		</div>
	);
}
