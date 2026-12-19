// Lucian UX/UI Prompt #003 · MIT License (c) 2026 Seokwooo · https://lucianlabs.dev/uxui-prompt/#003
import { Trash2 } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { cn } from "#/lib/utils";

const HOLD_MS = 1200;

/**
 * 长按删除按钮 —— 照 Lucian #003 复刻:按住 1.2s,红色填充随进度从左往右涨满;
 * 过半后轻微抖动(关闭动效偏好时不抖);松开会按 1/2.4 的速度回落。
 * 键盘按住空格 / Enter 同样生效。填满后调用 `onConfirm`,由调用方执行真实删除。
 */
export function LongPressDeleteButton({
	label = "长按删除",
	pendingLabel = "删除中…",
	pending = false,
	disabled = false,
	onConfirm,
	ariaLabel,
	className,
}: {
	/** 按钮文案 */
	label?: string;
	/** 提交中显示在按钮上的文案 */
	pendingLabel?: string;
	pending?: boolean;
	disabled?: boolean;
	onConfirm: () => void;
	ariaLabel?: string;
	className?: string;
}) {
	const buttonRef = useRef<HTMLButtonElement>(null);
	const progressRef = useRef(0);
	const rafRef = useRef(0);
	const lastRef = useRef(0);
	const holdingRef = useRef(false);
	const firedRef = useRef(false);
	const wasPendingRef = useRef(false);
	const [holding, setHolding] = useState(false);

	function applyProgress() {
		const button = buttonRef.current;
		if (!button) return;
		button.style.setProperty("--p", progressRef.current.toFixed(4));
		const shake = holdingRef.current && progressRef.current > 0.55;
		button.style.setProperty("--shake", shake ? "running" : "paused");
	}

	function loop(now: number) {
		if (!buttonRef.current) {
			rafRef.current = 0;
			return;
		}
		const delta = now - (lastRef.current || now);
		lastRef.current = now;
		if (holdingRef.current) {
			progressRef.current = Math.min(1, progressRef.current + delta / HOLD_MS);
		} else {
			progressRef.current = Math.max(0, progressRef.current - delta / (HOLD_MS / 2.4));
		}
		applyProgress();
		if (progressRef.current >= 1 && holdingRef.current) {
			complete();
			return;
		}
		if (holdingRef.current || progressRef.current > 0) {
			rafRef.current = window.requestAnimationFrame(loop);
		} else {
			rafRef.current = 0;
			lastRef.current = 0;
		}
	}

	function ensureLoop() {
		if (!rafRef.current) {
			lastRef.current = 0;
			rafRef.current = window.requestAnimationFrame(loop);
		}
	}

	function start() {
		if (firedRef.current || pending || disabled) return;
		holdingRef.current = true;
		setHolding(true);
		buttonRef.current?.classList.add("is-holding");
		ensureLoop();
	}

	function stop() {
		holdingRef.current = false;
		setHolding(false);
		buttonRef.current?.classList.remove("is-holding");
		buttonRef.current?.style.setProperty("--shake", "paused");
		ensureLoop();
	}

	function complete() {
		holdingRef.current = false;
		firedRef.current = true;
		setHolding(false);
		buttonRef.current?.classList.remove("is-holding");
		buttonRef.current?.style.setProperty("--shake", "paused");
		progressRef.current = 1;
		applyProgress();
		onConfirm();
	}

	function reset() {
		holdingRef.current = false;
		firedRef.current = false;
		progressRef.current = 0;
		lastRef.current = 0;
		if (rafRef.current) {
			window.cancelAnimationFrame(rafRef.current);
			rafRef.current = 0;
		}
		setHolding(false);
		buttonRef.current?.classList.remove("is-holding");
		applyProgress();
	}

	useEffect(() => {
		if (pending) wasPendingRef.current = true;
		else if (wasPendingRef.current) {
			wasPendingRef.current = false;
			reset();
		}
	}, [pending]);

	useEffect(
		() => () => {
			if (rafRef.current) window.cancelAnimationFrame(rafRef.current);
		},
		[],
	);

	const displayLabel = pending ? pendingLabel : label;

	return (
		<div className={cn("ux u003", className)}>
			<div className="u003-row">
				<button
					ref={buttonRef}
					type="button"
					className={cn("u003-btn", holding && "is-holding", pending && "is-pending")}
					disabled={disabled || pending}
					aria-label={ariaLabel ?? `${label}：按住 ${HOLD_MS / 1000} 秒确认`}
					onPointerDown={(event) => {
						if (event.button !== 0) return;
						event.currentTarget.setPointerCapture(event.pointerId);
						start();
					}}
					onPointerUp={stop}
					onPointerCancel={stop}
					onLostPointerCapture={stop}
					onContextMenu={(event) => event.preventDefault()}
					onKeyDown={(event) => {
						if (event.key === " " || event.key === "Enter") {
							event.preventDefault();
							if (!event.repeat) start();
						}
					}}
					onKeyUp={(event) => {
						if (event.key === " " || event.key === "Enter") stop();
					}}
					onBlur={stop}
					onClick={(event) => event.preventDefault()}
				>
					<span className="u003-lab">
						<Trash2 aria-hidden="true" />
						{displayLabel}
					</span>
					<span className="u003-lab u003-fill" aria-hidden="true">
						<Trash2 />
						{displayLabel}
					</span>
				</button>
			</div>
		</div>
	);
}
