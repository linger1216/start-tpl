import { Children, type ReactNode } from "react";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "#/components/ui/table";
import { Tag } from "#/components/ui/tag";

/**
 * 详情弹窗里的「对照表」—— 数据源 / 治理 / 映射 / 档案四个详情共用同一形状。
 *
 * 与列表页共用同一个 `Table` 控件(`ui/table.tsx`),圆角、表头条与边框口径因此一致;
 * 这里只负责「标题 + 计数 + 列宽」这层弹窗语义。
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
	/** `grid-cols-[...]` 的列宽;解析成各列宽度,列数须与 header、每行 cells 一致 */
	template?: string;
	/** 表头单元格 */
	header: ReactNode[];
	/** 列数不定时用等宽列:序号列 2rem + N 列均分 */
	equalColumns?: number;
	/** 等宽列的最小宽度;给值时表格横向滚动,避免字段多时每列被压成一条缝 */
	minColumnWidth?: number;
	rows: Array<{ key: string; cells: ReactNode[] }>;
	/** 没有行时显示的说明文字,不传则保持空表头 */
	empty?: ReactNode;
}) {
	const columnCount = equalColumns ? equalColumns + 1 : header.length;
	const tokens = template?.match(/\[(.*)\]/)?.[1].split("_") ?? [];
	const widths = buildColumnWidths(tokens, columnCount, equalColumns);
	const colItems = widths?.map((width, index) => ({ key: `col-${index}`, width }));
	const headItems = header.map((cell, index) => ({ key: `head-${index}`, cell }));
	const tableMinWidth =
		equalColumns && minColumnWidth ? `${2 * 16 + equalColumns * minColumnWidth + (equalColumns + 1) * 8}px` : undefined;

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
			<Table className="table-fixed" style={tableMinWidth ? { minWidth: tableMinWidth } : undefined}>
				{colItems ? (
					<colgroup>
						{colItems.map((item) => (
							<col key={item.key} style={item.width ? { width: item.width } : undefined} />
						))}
					</colgroup>
				) : null}
				<TableHeader>
					<TableRow>
						{headItems.map((item) => (
							<TableHead key={item.key} className="h-9 px-2.5 py-1.5 text-xs font-medium tracking-[0.03em]">
								{item.cell}
							</TableHead>
						))}
					</TableRow>
				</TableHeader>
				<TableBody>
					{rows.length === 0 && empty ? (
						<TableRow>
							<TableCell colSpan={header.length} className="px-2.5 py-3 text-xs text-muted-foreground">
								{empty}
							</TableCell>
						</TableRow>
					) : null}
					{rows.map((row) => (
						<TableRow key={row.key}>
							{Children.toArray(row.cells)
								.map((cell, index) => ({ key: `cell-${index}`, cell }))
								.map((item) => (
									<TableCell key={item.key} className="overflow-hidden px-2.5 py-1.5 text-sm [&_.truncate]:block">
										{item.cell}
									</TableCell>
								))}
						</TableRow>
					))}
				</TableBody>
			</Table>
		</section>
	);
}

/** 把 `grid-cols-[...]` 模板转成列宽:固定 rem 原样,fr 按剩余宽度比例换算。 */
function buildColumnWidths(
	tokens: string[],
	columnCount: number,
	equalColumns?: number,
): Array<string | undefined> | null {
	if (equalColumns) {
		return Array.from({ length: columnCount }, (_, index) =>
			index === 0 ? "2rem" : `calc((100% - 2rem) / ${equalColumns})`,
		);
	}
	if (tokens.length !== columnCount) return null;
	const fixedRem = tokens.reduce((sum, token) => {
		const match = token.match(/^([\d.]+)rem$/);
		return sum + (match ? Number(match[1]) : 0);
	}, 0);
	const frValues = tokens.map((token) => {
		const match = token.match(/^minmax\([^,]+,\s*([\d.]+)fr\)$/);
		return match ? Number(match[1]) : 0;
	});
	const totalFr = frValues.reduce((sum, value) => sum + value, 0);
	return tokens.map((token, index) => {
		if (/^[\d.]+rem$/.test(token)) return token;
		if (frValues[index] && totalFr) {
			return `calc((100% - ${fixedRem}rem) * ${frValues[index] / totalFr})`;
		}
		return undefined;
	});
}

/** 序号列 —— 各页共用的写法:右对齐、等宽数字、灰。 */
export function RowIndex({ index }: { index: number }) {
	return <span className="text-right text-xs text-muted-foreground tabular-nums">{index + 1}</span>;
}
