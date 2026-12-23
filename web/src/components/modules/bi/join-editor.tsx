import type { ReactNode } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { useStableKeys } from "#/hooks/use-stable-keys";
import type { FilterJoin } from "#/lib/api/bi";

const JOIN_TYPE_OPTIONS: Array<{ value: FilterJoin["type"]; label: string }> = [
	{ value: "INNER JOIN", label: "INNER JOIN" },
	{ value: "LEFT JOIN", label: "LEFT JOIN" },
	{ value: "RIGHT JOIN", label: "RIGHT JOIN" },
];

function nextJoinType(value: unknown): FilterJoin["type"] {
	if (value === "INNER JOIN" || value === "RIGHT JOIN") return value;
	return "LEFT JOIN";
}

/**
 * 受控 JOIN 编辑器:统一渲染类型 / 表名 / 别名 / 连接条件 / 删除与「新增 JOIN」按钮。
 * 只负责行的展示与回调,状态与校验由调用方持有(筛选条件弹窗 / 指标弹窗共用)。
 */
export function JoinEditor({
	joins,
	keysPrefix,
	tableListId,
	header,
	emptyHint,
	onPatchJoin,
	onAddJoin,
	onRemoveJoin,
	wrapContent,
}: {
	joins: FilterJoin[];
	/** 稳定行 key 前缀,区分不同表单实例。 */
	keysPrefix: string;
	/** 表名输入框的 datalist id(由调用方提供候选表)。 */
	tableListId?: string;
	/** 与「新增 JOIN」同一行的左侧内容,默认「JOIN 关联表（可选）」标签。 */
	header?: ReactNode;
	emptyHint: ReactNode;
	onPatchJoin: (index: number, patch: Partial<FilterJoin>) => void;
	/** 不传则不渲染新增按钮(如内置数据集停用跨表关联、折叠状态下)。 */
	onAddJoin?: () => void;
	onRemoveJoin: (index: number) => void;
	/** 可选内容包装(指标弹窗把行列表放进 CollapsibleContent)。 */
	wrapContent?: (content: ReactNode) => ReactNode;
}) {
	const joinKeys = useStableKeys(joins.length, keysPrefix);
	const content =
		joins.length === 0 ? (
			<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
				{emptyHint}
			</p>
		) : (
			<div className="space-y-1.5">
				{joins.map((join, index) => (
					<div
						key={joinKeys[index]}
						className="grid gap-1.5 rounded-md border border-border bg-card p-2 sm:grid-cols-[8.5rem_minmax(0,1fr)_7rem_minmax(0,1.3fr)_auto] sm:items-center"
					>
						<Select
							value={String(join.type || "LEFT JOIN")}
							onValueChange={(next) => onPatchJoin(index, { type: nextJoinType(next) })}
						>
							<SelectTrigger aria-label={`第 ${index + 1} 个 JOIN 的类型`} className="h-8 w-full min-w-0 text-xs">
								<SelectValue>{String(join.type || "LEFT JOIN")}</SelectValue>
							</SelectTrigger>
							<SelectContent alignItemWithTrigger={false} align="start">
								{JOIN_TYPE_OPTIONS.map((option) => (
									<SelectItem key={option.value} value={option.value}>
										{option.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
						<Input
							aria-label={`第 ${index + 1} 个 JOIN 的表名`}
							value={join.table}
							list={tableListId}
							placeholder="关联表名"
							className="h-8 min-w-0 font-mono text-xs"
							autoComplete="off"
							translate="no"
							spellCheck={false}
							onChange={(event) => onPatchJoin(index, { table: event.target.value })}
						/>
						<Input
							aria-label={`第 ${index + 1} 个 JOIN 的别名`}
							value={join.alias}
							placeholder="别名"
							className="h-8 min-w-0 font-mono text-xs"
							autoComplete="off"
							translate="no"
							spellCheck={false}
							onChange={(event) => onPatchJoin(index, { alias: event.target.value })}
						/>
						<Input
							aria-label={`第 ${index + 1} 个 JOIN 的连接条件`}
							value={join.on}
							placeholder="连接条件,如 u.id = main.user_id"
							className="h-8 min-w-0 font-mono text-xs"
							autoComplete="off"
							translate="no"
							spellCheck={false}
							onChange={(event) => onPatchJoin(index, { on: event.target.value })}
						/>
						<ActionButton tone="danger" aria-label={`删除第 ${index + 1} 个 JOIN`} onClick={() => onRemoveJoin(index)}>
							删除
						</ActionButton>
					</div>
				))}
			</div>
		);

	return (
		<>
			<div className="flex flex-wrap items-center justify-between gap-2">
				<div className="min-w-0">{header ?? <Label className="text-xs">JOIN 关联表（可选）</Label>}</div>
				{onAddJoin ? <ActionButton onClick={onAddJoin}>新增 JOIN</ActionButton> : null}
			</div>
			{wrapContent ? wrapContent(content) : content}
		</>
	);
}
