import { TableCell, TableRow } from "#/components/ui/table";
import { cn } from "#/lib/utils";

/**
 * 骨架屏 —— 统一入口都在这里:
 *  - 基础块:`Skeleton`
 *  - 组合件:`SkeletonCards`(指标卡)/ `SkeletonCardGrid`(卡片栅格)/ `SkeletonTable`(表格行)
 *  - 内容块:`SkeletonText` / `SkeletonList` / `SkeletonDetail` / `SkeletonForm` / `SkeletonTree` / `SkeletonPreview`
 *
 * 页面与弹窗加载态优先从这里取,不要自己拼一堆灰条或只写「加载中…」。
 */

const SK_KEYS = [
	"sk-1",
	"sk-2",
	"sk-3",
	"sk-4",
	"sk-5",
	"sk-6",
	"sk-7",
	"sk-8",
	"sk-9",
	"sk-10",
	"sk-11",
	"sk-12",
] as const;

function keysOf(count: number) {
	return SK_KEYS.slice(0, Math.min(count, SK_KEYS.length));
}

function Skeleton({ className, ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="skeleton"
			aria-hidden="true"
			className={cn("skeleton-shimmer rounded-md bg-muted text-foreground", className)}
			{...props}
		/>
	);
}

/** 指标条加载骨架 —— 与 `StatCards` 的 flex 指标条同形。 */
export function SkeletonCards({ count = 4, className }: { count?: number; className?: string }) {
	return (
		<div aria-hidden="true" className={cn("flex min-w-0 flex-row flex-wrap gap-2", className)}>
			{keysOf(count).map((key) => (
				<div
					key={key}
					className="u439-card flex min-w-[10rem] flex-1 items-center gap-3 rounded-card border border-border bg-card px-3 py-2.5"
				>
					<Skeleton className="size-9 shrink-0 rounded-md" />
					<div className="flex min-w-0 flex-1 flex-col gap-1.5">
						<Skeleton className="h-7 w-20" />
						<Skeleton className="h-3 w-28" />
					</div>
				</div>
			))}
		</div>
	);
}

/** 卡片栅格骨架 —— 任务卡、流程模板、主题类型卡等。 */
export function SkeletonCardGrid({ count = 3, className }: { count?: number; className?: string }) {
	return (
		<div aria-hidden="true" className={cn("grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3", className)}>
			{keysOf(count).map((key) => (
				<div key={key} className="u439-card grid min-h-44 gap-3 rounded-card border border-border bg-card p-4">
					<div className="flex items-start justify-between gap-3">
						<Skeleton className="h-5 w-1/2" />
						<Skeleton className="size-6 rounded-md" />
					</div>
					<div className="flex gap-2">
						<Skeleton className="h-4 w-16 rounded-full" />
						<Skeleton className="h-4 w-20 rounded-full" />
					</div>
					<div className="grid gap-2">
						<Skeleton className="h-3 w-full" />
						<Skeleton className="h-3 w-4/5" />
					</div>
					<div className="mt-auto flex gap-2 border-t border-border/60 pt-3">
						<Skeleton className="h-3 w-16" />
						<Skeleton className="ml-auto h-3 w-24" />
					</div>
				</div>
			))}
		</div>
	);
}

/** 表格加载骨架行(表格首次加载时替换空表) */
export function SkeletonTable() {
	return (
		<>
			{keysOf(5).map((key) => (
				<TableRow key={key} aria-hidden="true">
					<TableCell className="py-2.5">
						<Skeleton className="h-4 w-full" />
					</TableCell>
				</TableRow>
			))}
		</>
	);
}

/** 多行文本骨架 */
export function SkeletonText({ lines = 3, className }: { lines?: number; className?: string }) {
	return (
		<div aria-hidden="true" className={cn("grid gap-2.5", className)}>
			{keysOf(lines).map((key, index) => (
				<Skeleton key={key} className={cn("h-3.5", index === lines - 1 ? "w-3/5" : "w-full")} />
			))}
		</div>
	);
}

/** 列表行骨架(左侧圆点/头像 + 两行文字 + 右侧元信息) */
export function SkeletonList({
	rows = 4,
	avatar = true,
	className,
}: {
	rows?: number;
	avatar?: boolean;
	className?: string;
}) {
	return (
		<div aria-hidden="true" className={cn("divide-y divide-border/60", className)}>
			{keysOf(rows).map((key) => (
				<div key={key} className="flex items-center gap-3 py-3 first:pt-1 last:pb-1">
					{avatar ? <Skeleton className="size-8 shrink-0 rounded-full" /> : null}
					<div className="grid min-w-0 flex-1 gap-1.5">
						<Skeleton className="h-3.5 w-2/5" />
						<Skeleton className="h-3 w-3/5" />
					</div>
					<Skeleton className="h-3 w-16 shrink-0" />
				</div>
			))}
		</div>
	);
}

/** 详情字段骨架(左标签 + 右值) */
export function SkeletonDetail({ rows = 4, className }: { rows?: number; className?: string }) {
	return (
		<div aria-hidden="true" className={cn("grid gap-3.5", className)}>
			{keysOf(rows).map((key) => (
				<div key={key} className="grid grid-cols-[6rem_minmax(0,1fr)] items-center gap-3">
					<Skeleton className="h-3 w-16" />
					<Skeleton className="h-4 w-full max-w-96" />
				</div>
			))}
		</div>
	);
}

/** 表单字段骨架(标签 + 输入框) */
export function SkeletonForm({ rows = 4, className }: { rows?: number; className?: string }) {
	return (
		<div aria-hidden="true" className={cn("grid gap-4", className)}>
			{keysOf(rows).map((key) => (
				<div key={key} className="grid gap-1.5">
					<Skeleton className="h-3 w-20" />
					<Skeleton className="h-9 w-full rounded-md" />
				</div>
			))}
		</div>
	);
}

/** 树形列表骨架(缩进行) */
const TREE_DEPTHS = [0, 1, 2, 1, 2, 0, 1, 2] as const;

export function SkeletonTree({ rows = 8, className }: { rows?: number; className?: string }) {
	return (
		<div aria-hidden="true" className={cn("grid gap-2.5", className)}>
			{keysOf(rows).map((key, index) => (
				<div
					key={key}
					className="flex items-center gap-2"
					style={{ paddingLeft: `${TREE_DEPTHS[index % TREE_DEPTHS.length] * 16}px` }}
				>
					<Skeleton className="size-3.5 shrink-0 rounded-sm" />
					<Skeleton className="h-3.5 w-3/5" />
				</div>
			))}
		</div>
	);
}

/** 媒体预览骨架(图片 / PDF / 视频区域) */
export function SkeletonPreview({ className }: { className?: string }) {
	return (
		<div aria-hidden="true" className={cn("grid gap-3", className)}>
			<Skeleton className="aspect-video w-full rounded-card" />
			<div className="flex items-center gap-3">
				<Skeleton className="h-3 w-24" />
				<Skeleton className="ml-auto h-3 w-16" />
			</div>
		</div>
	);
}

export { Skeleton };
