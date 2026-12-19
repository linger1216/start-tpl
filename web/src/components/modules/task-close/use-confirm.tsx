import { useCallback, useMemo, useRef, useState } from "react";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";

/**
 * 「破坏性操作的二次确认」状态机 —— 7 处手写 `useState<T|null> + open + onOpenChange` 收成一处。
 *
 * 用法:
 * ```tsx
 * const del = useConfirm<{ id: string; name: string }>();
 * <ActionButton onClick={() => del.ask(row)}>删除</ActionButton>
 * <del.Dialog
 *   title="删除模板"
 *   description={(t) => `「${t.name}」会被软删`}
 *   isPending={mutation.isPending}
 *   onConfirm={(t) => mutation.mutate({ id: t.id })}
 * />
 * ```
 * 关闭时机由调用方控制:`onConfirm` 成功后调 `del.dismiss()`(或用返回的 promise)。
 */
export function useConfirm<T>() {
	const [target, setTargetState] = useState<T | null>(null);
	const targetRef = useRef<T | null>(null);
	const setTarget = useCallback((next: T | null) => {
		targetRef.current = next;
		setTargetState(next);
	}, []);

	/** 组件类型在 hook 生命周期内保持稳定:父组件重渲染不会让确认弹窗重挂载丢焦点。 */
	const Dialog = useMemo(
		() =>
			function ConfirmHost({
				title,
				description,
				confirmText,
				isPending,
				pendingText,
				confirmVariant,
				onConfirm,
			}: {
				title: string;
				description: (target: T) => string;
				confirmText?: string;
				isPending?: boolean;
				pendingText?: string;
				confirmVariant?: "destructive" | "default" | "outline";
				onConfirm: (target: T) => void;
			}) {
				const current = targetRef.current;
				return (
					<ConfirmDialog
						open={current !== null}
						onOpenChange={(next) => {
							if (!next) setTarget(null);
						}}
						title={title}
						description={current === null ? "" : description(current)}
						confirmText={confirmText}
						isPending={isPending}
						pendingText={pendingText}
						confirmVariant={confirmVariant}
						onConfirm={() => {
							if (current !== null) onConfirm(current);
						}}
					/>
				);
			},
		[setTarget],
	);

	return {
		/** 待确认的对象(`null` = 弹窗关闭) */
		target,
		/** 打开确认弹窗 */
		ask: (next: T) => setTarget(next),
		/** 关闭(成功后的回调里调) */
		dismiss: () => setTarget(null),
		Dialog,
	};
}
