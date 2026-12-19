import { ChevronLeft, ChevronRight } from "lucide-react";
import { type CSSProperties, useLayoutEffect, useRef, useState } from "react";

import { Button } from "#/components/ui/button";
import { PAGE_SIZES } from "#/lib/constants";
import { cn } from "#/lib/utils";

/**
 * 列表分页器(公共控件):
 * - 左:每页条数[10/20/50/100] 一排按钮(选中态是会滑动过去的胶囊)+ 共 X 条
 * - 右:上一页 / 页码 / 下一页(active 用 bg-primary text-primary-foreground)
 *
 * ponytail: 每页条数固定 4 档,用按钮组比 Select 更直观、
 * 避免 base-ui Select 的滚动箭头交互。
 */
export function PaginationControl({
	page,
	pageSize,
	total,
	onPageChange,
	onPageSizeChange,
}: {
	page: number;
	pageSize: number;
	total: number;
	onPageChange: (next: number) => void;
	/** 不传 = 每页条数不由本页决定(如服务端分页读全局参数):那就不渲染这一组,别放出点了没反应的按钮 */
	onPageSizeChange?: (next: number) => void;
}) {
	const totalPages = Math.max(1, Math.ceil(total / pageSize));
	const safePage = Math.min(page, totalPages);

	/**
	 * 每页条数那一组:选中态是一枚**会滑过去的胶囊**,而不是"某个按钮换个底色"。
	 *
	 * 位置得量(4 个按钮不等宽:10 / 20 / 50 / 100),量完用 `transform` 平移 ——
	 * 用 `left` 会触发重排,用 `transform` 才是合成层动画(和全站动效口径一致)。
	 * `useLayoutEffect` 保证在浏览器绘制前就量好,不会先看到它从 0 滑过来。
	 */
	const sizeGroupRef = useRef<HTMLDivElement | null>(null);
	const [pill, setPill] = useState<{ x: number; w: number } | null>(null);
	// biome-ignore lint/correctness/useExhaustiveDependencies: 只跟 pageSize 走(按钮宽度由字号与 padding 决定,不随渲染变化)
	useLayoutEffect(() => {
		const group = sizeGroupRef.current;
		if (!group) return;
		const active = group.querySelector<HTMLElement>('[data-active="true"]');
		if (!active) return;
		setPill({ x: active.offsetLeft, w: active.offsetWidth });
	}, [pageSize]);

	// 最多展示 7 个槽位:当前页居中,首尾补全;总量稳定,避免页码区宽度跳动
	const pages = buildPageList(safePage, totalPages);

	// #449:当前页滑块,按激活项位置弹簧位移
	const pagesGroupRef = useRef<HTMLDivElement | null>(null);
	const [pagePill, setPagePill] = useState<{ x: number; w: number } | null>(null);
	// biome-ignore lint/correctness/useExhaustiveDependencies: 只在页码或总页数变化时重测
	useLayoutEffect(() => {
		const group = pagesGroupRef.current;
		if (!group) {
			setPagePill(null);
			return;
		}
		const active = group.querySelector<HTMLElement>('[data-active="true"]');
		if (!active) {
			setPagePill(null);
			return;
		}
		setPagePill({ x: active.offsetLeft, w: active.offsetWidth });
	}, [safePage, totalPages]);

	return (
		<nav aria-label="分页" className="ux u449 flex flex-wrap items-center justify-between gap-2 pt-3">
			<div className="flex items-center gap-3 text-xs text-muted-foreground">
				<div className="flex items-center gap-2">
					{onPageSizeChange ? (
						<>
							<span>每页</span>
							<div ref={sizeGroupRef} className="relative flex items-center rounded-md bg-secondary p-0.5">
								{pill ? (
									<span
										aria-hidden="true"
										className="u449-size-pill pointer-events-none absolute inset-y-0.5 left-0 rounded-md bg-card shadow-card"
										style={{ width: pill.w, transform: `translateX(${pill.x}px)` }}
									/>
								) : null}
								{PAGE_SIZES.map((n) => {
									const active = n === pageSize;
									return (
										<button
											key={n}
											type="button"
											data-active={active}
											aria-pressed={active}
											onClick={() => onPageSizeChange(n)}
											className={cn(
												"u449-size-button relative z-10 h-7 rounded-md px-2.5 text-xs font-medium transition-colors",
												active ? "text-foreground" : "text-muted-foreground hover:text-foreground",
											)}
										>
											{n}
										</button>
									);
								})}
							</div>
						</>
					) : null}
				</div>
				<span>共 {total.toLocaleString()} 条</span>
			</div>

			<div className="flex items-center gap-1">
				<Button
					variant="ghost"
					size="icon-sm"
					className="u449-arrow size-7 sm:size-8"
					disabled={safePage <= 1}
					onClick={() => onPageChange(Math.max(1, safePage - 1))}
					aria-label="上一页"
				>
					<ChevronLeft className="size-4" />
				</Button>
				<div ref={pagesGroupRef} className="relative flex items-center gap-0.5 sm:gap-1">
					{pagePill ? (
						<span
							aria-hidden="true"
							className="u449-pill"
							style={
								{
									width: pagePill.w,
									"--px": `${pagePill.x}px`,
									"--po": 1,
								} as CSSProperties
							}
						/>
					) : null}
					{pages.map((p, i) =>
						p === "..." ? (
							<span
								key={`gap-${pages[i - 1] ?? "start"}-${pages[i + 1] ?? "end"}`}
								aria-hidden="true"
								className="inline-flex h-7 min-w-6 items-center justify-center px-0.5 text-xs text-muted-foreground sm:min-w-7 sm:px-1"
							>
								…
							</span>
						) : (
							<button
								key={p}
								type="button"
								data-active={p === safePage}
								aria-current={p === safePage ? "page" : undefined}
								onClick={() => onPageChange(p)}
								className={cn(
									"u449-page inline-flex h-7 min-w-6 items-center justify-center rounded-md px-1.5 text-xs font-medium transition-[color,background-color,transform] duration-150 sm:min-w-7 sm:px-2.5",
									p === safePage ? "text-primary" : "text-foreground hover:bg-muted",
								)}
							>
								{p}
							</button>
						),
					)}
				</div>
				<Button
					variant="ghost"
					size="icon-sm"
					className="u449-arrow size-7 sm:size-8"
					disabled={safePage >= totalPages}
					onClick={() => onPageChange(Math.min(totalPages, safePage + 1))}
					aria-label="下一页"
				>
					<ChevronRight className="size-4" />
				</Button>
			</div>
		</nav>
	);
}

function buildPageList(current: number, total: number): Array<number | "..."> {
	if (total <= 7) {
		return Array.from({ length: total }, (_, i) => i + 1);
	}
	if (current <= 4) {
		return [1, 2, 3, 4, 5, "...", total];
	}
	if (current >= total - 3) {
		return [1, "...", total - 4, total - 3, total - 2, total - 1, total];
	}
	return [1, "...", current - 1, current, current + 1, "...", total];
}
