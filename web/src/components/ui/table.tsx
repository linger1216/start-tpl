import type * as React from "react";
import { cn } from "#/lib/utils";

function Table({ className, ...props }: React.ComponentProps<"table">) {
	// 统一表格控件外壳:细边框 + 10px 圆角,与表头 first/last:rounded-xl 齐平。
	return (
		<div
			data-slot="table-container"
			className="relative w-full overflow-x-auto rounded-xl border border-border bg-card"
		>
			<table data-slot="table" className={cn("w-full caption-bottom text-sm", className)} {...props} />
		</div>
	);
}

function TableHeader({ className, ...props }: React.ComponentProps<"thead">) {
	// 表头用带圆角的浅灰底条区分,不再靠横线;标题条下留 2px 呼吸,不贴第一行。
	return <thead data-slot="table-header" className={cn("[&_tr]:border-0", className)} {...props} />;
}

function TableBody({ className, ...props }: React.ComponentProps<"tbody">) {
	return <tbody data-slot="table-body" className={cn("[&_tr:last-child]:border-0", className)} {...props} />;
}

function TableRow({ className, ...props }: React.ComponentProps<"tr">) {
	return (
		<tr
			data-slot="table-row"
			className={cn(
				"border-b transition-colors duration-150 ease-brand hover:bg-muted/50 has-aria-expanded:bg-muted/50 data-[state=selected]:bg-muted",
				className,
			)}
			{...props}
		/>
	);
}

function TableHead({ className, ...props }: React.ComponentProps<"th">) {
	return (
		<th
			scope="col"
			data-slot="table-head"
			className={cn(
				// ⚠️ **项目改写**:表头 `sticky`(表格自己滚的时候列名不能跟着跑掉)。
				// 背景必须**不透明**,否则行会从表头底下透出来;整条浅灰底只给首尾**上方**圆角,下沿为直角。
				"sticky top-0 z-10 h-10 border-0 bg-table-head px-2 text-left align-middle text-xs font-medium tracking-[0.03em] whitespace-nowrap text-muted-foreground first:rounded-tl-xl last:rounded-tr-xl [&:has([role=checkbox])]:pr-0 [&>[role=checkbox]]:translate-y-0.5",
				className,
			)}
			{...props}
		/>
	);
}

function TableCell({ className, ...props }: React.ComponentProps<"td">) {
	return (
		<td
			data-slot="table-cell"
			className={cn(
				"p-2 align-middle whitespace-nowrap [&:has([role=checkbox])]:pr-0 [&>[role=checkbox]]:translate-y-0.5",
				className,
			)}
			{...props}
		/>
	);
}

export { Table, TableHeader, TableBody, TableHead, TableRow, TableCell };
