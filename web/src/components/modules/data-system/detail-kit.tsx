import { Children, type ReactNode } from "react";
import { Tag } from "#/components/ui/tag";

/**
 * 详情弹窗里的「对照表」—— 数据源 / 治理 / 映射 / 档案四个详情共用同一形状。
 *
 * 为什么用表而不是一堆 `DetailRow`:这些配置都是**多行同构的字段**,一行一条对照下来
 * 才看得清「第 N 行配的是谁」;拆成两行 DetailRow(键一行、表头一行)列一多就配不上了。
 *
 * - 表头 `sticky` 钉在滚动区顶部 —— 列多时往下滚仍知道哪列是哪列;
 * - 标题右侧的计数 Tag 一眼看出规模(源里是「N 列」,其余是「N 项」)。
 */
export function DetailTable({
	title,
	count,
	countLabel = "项",
	template,
	equalColumns,
	minColumnWidth,
	header,
	rows,
	empty,
}: {
	title: string;
	count?: number;
	/** 计数单位:源里是列,其余是条目 */
	countLabel?: string;
	/** `grid-cols-[...]` 的列宽;列数须与 header、每行 cells 一致 */
	template?: string;
	/** 表头单元格;直接作为 grid 子项渲染,自带样式的写 `className` 即可 */
	header: ReactNode[];
	/** 列数不定时用等宽列:序号列 2rem + N 列均分;动态模板 Tailwind 扫不到,必须走内联样式 */
	equalColumns?: number;
	/** 等宽列的最小宽度;给值时表格横向滚动,避免字段多时每列被压成一条缝 */
	minColumnWidth?: number;
	rows: Array<{ key: string; cells: ReactNode[] }>;
	/** 没有行时显示的说明文字,不传则保持空表头 */
	empty?: ReactNode;
}) {
	const scrollable = Boolean(equalColumns && minColumnWidth);
	const gridStyle = equalColumns
		? {
				gridTemplateColumns: `2rem repeat(${equalColumns}, minmax(${minColumnWidth ?? 0}px, 1fr))`,
				...(scrollable
					? { minWidth: `${2 * 16 + equalColumns * (minColumnWidth ?? 0) + (equalColumns + 1) * 8}px` }
					: {}),
			}
		: undefined;
	const gridClass = equalColumns ? "grid" : `grid ${template ?? ""}`;
	return (
		<section className="space-y-1.5">
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs font-medium text-muted-foreground">{title}</span>
				{count == null ? null : (
					<Tag variant="secondary" className="tabular-nums text-xs">
						{count} {countLabel}
					</Tag>
				)}
			</div>
			<div
				className={
					scrollable
						? "overflow-x-auto rounded-md border border-border"
						: "overflow-hidden rounded-md border border-border"
				}
			>
				{/*
				 * 表头 `sticky` 钉在滚动区顶部 —— 背景必须不透明(bg-muted 会被行从底下透出来),
				 * 所以用实色 `bg-card` + 上浮层级。
				 */}
				<div
					className={`sticky top-0 z-10 ${gridClass} items-center gap-2 border-b border-border bg-card px-2.5 py-1.5 text-xs font-medium tracking-[0.05em] text-muted-foreground`}
					style={gridStyle}
				>
					{/*
					 * 表头一律包一层 span —— 相邻文本节点在 CSS Grid 里会被合并成**一个**匿名
					 * 网格项,整排表头就叠在一列里;调用方想控制对齐就在里面塞一个元素
					 * (如 `<span className="block text-center">必填</span>`)。
					 */}
					{Children.map(header, (cell) => (
						<span className="min-w-0 truncate">{cell}</span>
					))}
				</div>
				{rows.length === 0 && empty ? <p className="px-2.5 py-3 text-xs text-muted-foreground">{empty}</p> : null}
				{rows.map((row) => (
					<div
						key={row.key}
						className={`${gridClass} items-center gap-2 border-b border-border/60 px-2.5 py-1.5 text-sm transition-colors last:border-0 hover:bg-muted/40`}
						style={gridStyle}
					>
						{Children.toArray(row.cells)}
					</div>
				))}
			</div>
		</section>
	);
}

/** 序号列 —— 各页共用的写法:右对齐、等宽数字、灰。 */
export function RowIndex({ index }: { index: number }) {
	return <span className="text-right text-xs text-muted-foreground tabular-nums">{index + 1}</span>;
}
