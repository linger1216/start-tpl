import { ReportValueView } from "#/components/modules/task-close/report-readonly";
import { fieldColMinWidth, type ReportData, type Value } from "#/components/modules/task-close/report-types";

/** 组合视图的一张只读表:标量字段成列,数组字段换行 + 缩进挂在行下面。 */
export function ComposedTable({
	taskId,
	scalarFields,
	arrayFields,
	rows,
	files,
}: {
	taskId: string;
	scalarFields: ReportData["template"]["schema"]["fields"];
	arrayFields: ReportData["template"]["schema"]["fields"];
	rows: ReportData["composed"];
	files: ReportData["files"];
}) {
	const columnCount = Math.max(1, scalarFields.length + 2);
	return (
		<div className="min-w-0 max-h-[65vh] overflow-auto rounded-md border border-border">
			<table className="w-max min-w-full border-collapse text-left text-sm">
				<colgroup>
					<col style={{ width: 128 }} />
					<col style={{ width: 112 }} />
					{scalarFields.map((field) => (
						<col key={field.id} style={{ width: fieldColMinWidth(field) }} />
					))}
				</colgroup>
				<thead>
					<tr className="border-b border-border bg-table-head text-xs text-muted-foreground">
						<th
							scope="col"
							className="sticky top-0 left-0 z-30 w-32 whitespace-nowrap rounded-l-xl bg-table-head px-3 py-2.5 text-left font-medium"
						>
							填报来源
						</th>
						<th
							scope="col"
							className="sticky top-0 z-20 whitespace-nowrap bg-table-head px-3 py-2.5 text-left font-medium"
						>
							状态
						</th>
						{scalarFields.map((field) => (
							<th
								key={field.id}
								scope="col"
								className="sticky top-0 z-20 bg-table-head px-3 py-2.5 text-left font-medium last:rounded-r-xl"
							>
								{field.label}
							</th>
						))}
					</tr>
				</thead>
				{rows.map((entry, index) => (
					// biome-ignore lint/suspicious/noArrayIndexKey: 组合行是读时派生、没有稳定 id;只读展示,顺序即身份
					<tbody key={`${entry.owner ?? "own"}-${index}`} className="border-b border-border last:border-b-0">
						<tr className="align-top">
							<td className="sticky left-0 z-10 whitespace-nowrap bg-background px-3 py-3 text-sm font-medium text-foreground">
								{entry.owner ? (entry.ownerName ?? "执行人") : "本级填报"}
							</td>
							<td className="whitespace-nowrap px-3 py-3 text-xs text-muted-foreground">
								{entry.status === "pending" ? "待提交" : entry.status === "submitted" ? "已提交" : "本级"}
							</td>
							{scalarFields.map((field) => (
								<td key={field.id} className="px-3 py-3 break-words">
									<ReportValueView taskId={taskId} field={field} value={entry.row[field.id] as Value} files={files} />
								</td>
							))}
						</tr>
						{arrayFields.length > 0 ? (
							<tr>
								<td colSpan={columnCount} className="px-3 pb-3">
									<div className="grid gap-3 rounded-md bg-muted/30 p-3">
										{arrayFields.map((field) => (
											<div key={field.id} className="grid gap-1">
												<span className="text-xs text-muted-foreground">{field.label}</span>
												<ReportValueView
													taskId={taskId}
													field={field}
													value={entry.row[field.id] as Value}
													files={files}
												/>
											</div>
										))}
									</div>
								</td>
							</tr>
						) : null}
					</tbody>
				))}
			</table>
		</div>
	);
}
