import { Tabs as TabsPrimitive } from "@base-ui/react/tabs";
import { type CSSProperties, createContext, useContext, useLayoutEffect, useRef, useState } from "react";

import { Tag } from "#/components/ui/tag";
import { cn } from "#/lib/utils";

/**
 * 页签 —— 四种**分割形态**(`variant`),一套 API。
 *
 * | variant | 形态 | 用在哪 |
 * | --- | --- | --- |
 * | `underline`(默认) | 下划线页签(Linear / Vercel 风格) | 页面头部的主分区:台账页的「列表 / 已归档」 |
 * | `segmented` | 分段控件(iOS Segmented) | 同一份数据切**视图口径**(全部 / 我负责的 / 我参与的) |
 * | `card` | 卡片式(每个页签都是带边框的"文件夹页",选中那张与内容区相接) | 抽屉 / 弹窗里的分区,或需要"文件夹"隐喻的地方 |
 * | `pill` | 胶囊分段控件(iOS 风格) | 需要更轻、更圆润的分段筛选(如 All / Money in / Money out / Pending) |
 *
 * 共同纪律(四种都要守):
 *  - 页签**不是**独立按钮:它属于某一组,所以组内几何统一、只有选中态承担强调色;
 *  - hover 只提示"这里可点",**不做**与选中态同强度的视觉(否则同时多个像选中);
 *  - 颜色/几何走 token(`--border` / `--muted` / `--primary` / `--hue-blue-*`);
 *    要在业务里换样子就往下加一种 variant,不要在调用点覆盖颜色。
 *
 * 实现要点:
 *  - variant 由 `<Tabs>` 经 context 下发,子件自己取 —— 调用方只写 `<Tabs variant="segmented">…`;
 *  - ⚠️ 类名**必须是字面量**:Tailwind 只扫描源码文本,`${variant}` 拼出来的类名不会生成 CSS。
 *    所以下面两张表里存的是**完整的、带 `data-active:` 前缀的**字面量,不做二次拼接。
 *
 * 基于 **Base UI 的 Tabs**(与 `ui/` 下其余原语同一套库):选中态是 `data-active`。
 * `pnpm dlx shadcn@latest add tabs` 会覆盖本文件(而且会换回 Radix 口径),覆盖后请按本文件重做。
 */

export const TABS_VARIANTS = ["underline", "segmented", "card", "pill"] as const;
export type TabVariant = (typeof TABS_VARIANTS)[number];

const TabVariantContext = createContext<TabVariant>("underline");

/** 每种形态的容器 */
const LIST_STYLE: Record<TabVariant, string> = {
	// 底部 1px 浅灰基线:所有 tab 共享的视觉基线
	underline: "inline-flex max-w-full flex-wrap items-stretch gap-0 border-b border-border",
	// 浅灰底轨道 + 内边距,选中项浮在轨道上(圆角一律 6px 阶,与全站控件统一)
	segmented: "inline-flex max-w-full flex-wrap items-center gap-0.5 rounded-md bg-muted p-0.5",
	// 与内容区相接的文件夹页签(页签间只留 2px 缝,整排读作一条基线上的同一组)
	card: "inline-flex max-w-full flex-wrap items-end gap-0.5 border-b border-border",
	// iOS 风格胶囊轨道:浅灰底、全圆角、四周 4px 内距,无边框
	pill: "relative inline-flex w-fit max-w-full flex-wrap items-center gap-0.5 rounded-full border-0 bg-secondary p-1",
};

/** 每种形态的未选中态(几何 + hover 提示)。⚠️ `group/tabs-trigger` 必须在:下划线高亮线与计数选中态都靠组名取 data-active */
const TRIGGER_BASE: Record<TabVariant, string> = {
	underline:
		"group/tabs-trigger relative inline-flex h-9 cursor-pointer items-center gap-1.5 border-0 bg-transparent px-3.5 text-sm font-medium whitespace-nowrap text-muted-foreground transition-colors duration-150 ease-brand hover:text-foreground disabled:pointer-events-none disabled:opacity-50",
	segmented:
		"group/tabs-trigger relative inline-flex h-7 cursor-pointer items-center gap-1.5 rounded-sm border-0 bg-transparent px-3 text-xs font-medium whitespace-nowrap text-muted-foreground transition-colors duration-150 ease-brand hover:text-foreground disabled:pointer-events-none disabled:opacity-50",
	card: "group/tabs-trigger relative inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-t-md border border-b-0 border-border bg-muted/40 px-3.5 text-sm font-medium whitespace-nowrap text-muted-foreground transition-colors duration-150 ease-brand hover:bg-muted/70 hover:text-foreground disabled:pointer-events-none disabled:opacity-50",
	pill: "group/tabs-trigger relative z-10 inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full border-0 bg-transparent px-4 text-sm font-medium whitespace-nowrap text-muted-foreground transition-colors duration-150 ease-brand hover:text-foreground disabled:pointer-events-none disabled:opacity-50",
};

/** 每种形态的选中态 —— 全部写成带 `data-active:` 前缀的字面量(见文件头) */
const TRIGGER_ACTIVE: Record<TabVariant, string> = {
	underline: "data-active:font-semibold data-active:text-foreground",
	segmented:
		"data-active:bg-background data-active:font-semibold data-active:text-foreground data-active:shadow-(--af-raise-1)",
	card: "data-active:bg-background data-active:font-semibold data-active:text-hue-blue-fg",
	pill: "data-active:bg-transparent data-active:text-foreground",
};

/** 计数胶囊的选中态 —— 四种形态共用同一套选中配色 */
const COUNT_ACTIVE =
	"group-data-[active]/tabs-trigger:bg-hue-blue-soft group-data-[active]/tabs-trigger:text-hue-blue-fg";

/** 需要滑动底板的形态及其专属类名(segmented / pill 共用测量逻辑) */
const SLIDING_THUMB: Partial<Record<TabVariant, { list: string; thumb: string }>> = {
	segmented: { list: "u416-list", thumb: "u416-th" },
	pill: { list: "u-pill-list", thumb: "u-pill-th" },
};

export function Tabs({
	className,
	variant = "underline",
	children,
	...props
}: React.ComponentProps<typeof TabsPrimitive.Root> & { variant?: TabVariant }) {
	return (
		<TabVariantContext.Provider value={variant}>
			<TabsPrimitive.Root
				data-slot="tabs"
				data-variant={variant}
				className={cn("ux flex flex-col gap-4", className)}
				{...props}
			>
				{children}
			</TabsPrimitive.Root>
		</TabVariantContext.Provider>
	);
}

export function TabsList({ className, children, ...props }: React.ComponentProps<typeof TabsPrimitive.List>) {
	const variant = useContext(TabVariantContext);
	const listRef = useRef<HTMLDivElement | null>(null);
	const [thumb, setThumb] = useState<{ left: number; right: number } | null>(null);

	const slidingThumb = SLIDING_THUMB[variant];
	// #416:测量激活项的左右边缘,滑块用 left/right 双过渡拉长再追上;pill 共用同一套测量
	const hasSlidingThumb = Boolean(slidingThumb);
	useLayoutEffect(() => {
		if (!hasSlidingThumb) return;
		const list = listRef.current;
		if (!list) return;
		function measure() {
			const active = list?.querySelector<HTMLElement>("[data-active]");
			if (!active) {
				setThumb(null);
				return;
			}
			const left = active.offsetLeft;
			const right = (list?.clientWidth ?? 0) - left - active.offsetWidth;
			setThumb((prev) => (prev && prev.left === left && prev.right === right ? prev : { left, right }));
		}
		measure();
		const frame = requestAnimationFrame(measure);
		const mutation = new MutationObserver(measure);
		mutation.observe(list, {
			subtree: true,
			attributes: true,
			attributeFilter: ["data-active", "aria-selected"],
		});
		const resize = new ResizeObserver(measure);
		resize.observe(list);
		window.addEventListener("resize", measure);
		return () => {
			cancelAnimationFrame(frame);
			mutation.disconnect();
			resize.disconnect();
			window.removeEventListener("resize", measure);
		};
	}, [hasSlidingThumb]);

	return (
		<TabsPrimitive.List
			ref={listRef}
			data-slot="tabs-list"
			data-variant={variant}
			className={cn(LIST_STYLE[variant], slidingThumb?.list, className)}
			style={
				hasSlidingThumb && thumb
					? ({ "--l": `${thumb.left}px`, "--r": `${thumb.right}px`, "--o": 1 } as CSSProperties)
					: undefined
			}
			{...props}
		>
			{slidingThumb ? <span aria-hidden className={slidingThumb.thumb} /> : null}
			{children}
		</TabsPrimitive.List>
	);
}

export function TabsTrigger({
	className,
	count,
	children,
	...props
}: React.ComponentProps<typeof TabsPrimitive.Tab> & {
	/** 页签上的计数(如「关联记录 12」)—— 传了才渲染;全站计数样式只在这里定义 */
	count?: number;
}) {
	const variant = useContext(TabVariantContext);
	return (
		<TabsPrimitive.Tab
			data-slot="tabs-trigger"
			className={cn(
				TRIGGER_BASE[variant],
				TRIGGER_ACTIVE[variant],
				variant === "segmented" && "u416-trigger",
				className,
			)}
			{...props}
		>
			{children}
			{typeof count === "number" ? (
				// 计数是显示值 → 用 Tag(尺寸 / 配色照旧靠 className 覆盖)
				<Tag
					variant="secondary"
					className={cn(
						"h-4.5 min-w-5 rounded-full bg-muted px-1.5 text-xs font-semibold text-muted-foreground tabular-nums transition-colors duration-150 ease-brand",
						COUNT_ACTIVE,
					)}
				>
					{count}
				</Tag>
			) : null}

			{/* 下划线形态专属:双层 2px 下划线(浅灰 hover 提示线 + 蓝色选中线) */}
			{variant === "underline" ? (
				<>
					<span
						aria-hidden
						className="pointer-events-none absolute inset-x-0 -bottom-px h-0.5 rounded-full bg-border opacity-100 transition-[background-color,opacity,transform] duration-150 ease-brand group-data-active/tabs-trigger:opacity-0"
					/>
					<span
						aria-hidden
						className="pointer-events-none absolute inset-x-0 -bottom-px h-0.5 rounded-full bg-transparent opacity-0 transition-[background-color,opacity] duration-150 ease-brand group-data-active/tabs-trigger:bg-hue-blue group-data-active/tabs-trigger:opacity-100"
					/>
				</>
			) : null}

			{/* 卡片形态专属:遮住容器底边线,让选中页签与内容区连成一片 */}
			{variant === "card" ? (
				<span
					aria-hidden
					className="pointer-events-none absolute inset-x-0 -bottom-px hidden h-px bg-background group-data-active/tabs-trigger:block"
				/>
			) : null}
		</TabsPrimitive.Tab>
	);
}

export function TabsContent({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.Panel>) {
	const variant = useContext(TabVariantContext);
	return (
		<TabsPrimitive.Panel
			data-slot="tabs-content"
			data-variant={variant}
			className={cn(
				"flex-1 outline-none",
				variant === "card" && "pt-3",
				variant === "segmented" ? "u416-panel" : "animate-in fade-in-0 slide-in-from-bottom-1 duration-200 ease-brand",
				className,
			)}
			{...props}
		/>
	);
}

/** 四种形态的中文名 —— 展示页(画廊)用;业务侧的 variant 都是随形写的,不要在页面里另写 */
export const TAB_VARIANT_META: Record<TabVariant, { label: string; hint: string }> = {
	underline: { label: "下划线", hint: "页面主分区(默认)" },
	segmented: { label: "分段控件", hint: "同一份数据切视图口径" },
	card: { label: "卡片式", hint: "弹窗 / 抽屉里的分区" },
	pill: { label: "胶囊分段", hint: "iOS 风格胶囊式分段选择器" },
};
