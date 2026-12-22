import { Trash2 } from "lucide-react";
import { useState } from "react";

import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Input } from "#/components/ui/input";
import { SearchSelect } from "#/components/ui/search-select";
import type { GroupMappingRow, SheetColumnConfig } from "#/lib/api/bi";
import { newId } from "#/lib/ids";
import { readUserData, type SheetUserData } from "./model";

type UserValueRow = {
	rowId: string;
	key: string;
	value: string;
};

function rowsFromValues(values: Record<string, string | number>): UserValueRow[] {
	return Object.entries(values).map(([key, value]) => ({
		rowId: newId(),
		key,
		value: value === undefined || value === null ? "" : String(value),
	}));
}

function valuesFromRows(rows: UserValueRow[]): Record<string, string | number> {
	const values: Record<string, string | number> = {};
	for (const row of rows) {
		const key = row.key;
		if (!key) continue;
		const raw = row.value;
		const parsed = raw !== "" && !Number.isNaN(Number(raw)) ? Number(raw) : raw;
		values[key] = parsed;
	}
	return values;
}

export function UserDataConfig({
	column,
	groupMappings,
	onChange,
}: {
	column: SheetColumnConfig;
	groupMappings: GroupMappingRow[];
	onChange: (recipe: (draft: SheetUserData) => void) => void;
}) {
	const data = column.mode === "user" ? readUserData(column.data) : { values: {} };
	const groupMappingId = data.groupMappingId ?? "";
	const [rows, setRows] = useState<UserValueRow[]>(() => rowsFromValues(data.values));

	function commitRows(nextRows: UserValueRow[], nextMappingId = groupMappingId) {
		setRows(nextRows);
		const values = valuesFromRows(nextRows);
		onChange((draft) => {
			draft.values = values;
			if (nextMappingId) draft.groupMappingId = nextMappingId;
			else draft.groupMappingId = undefined;
		});
	}

	function changeMapping(nextId: string) {
		const nextRows = [...rows];
		if (nextId) {
			const mapping = groupMappings.find((item) => item.id === nextId);
			const targets: string[] = [];
			for (const rule of mapping?.config ?? []) {
				const target = rule.target.trim();
				if (target && !targets.includes(target)) targets.push(target);
			}
			for (const target of targets) {
				if (!nextRows.some((row) => row.key === target)) {
					nextRows.push({ rowId: newId(), key: target, value: "" });
				}
			}
		}
		commitRows(nextRows, nextId);
	}

	function addRow() {
		let index = rows.length + 1;
		while (rows.some((row) => row.key === `新分组${index}`)) index += 1;
		commitRows([...rows, { rowId: newId(), key: `新分组${index}`, value: "" }]);
	}

	function changeRowKey(index: number, key: string) {
		commitRows(rows.map((row, rowIndex) => (rowIndex === index ? { ...row, key } : row)));
	}

	function changeRowValue(index: number, value: string) {
		commitRows(rows.map((row, rowIndex) => (rowIndex === index ? { ...row, value } : row)));
	}

	function removeRow(index: number) {
		commitRows(rows.filter((_, rowIndex) => rowIndex !== index));
	}

	const mappingOptions = [
		{ value: "", label: "不绑定分组映射" },
		...groupMappings.map((mapping) => ({ value: mapping.id, label: mapping.name })),
	];

	return (
		<div className="space-y-3">
			<div className="space-y-1.5">
				<span className="block text-xs text-muted-foreground">分组映射（可选）</span>
				<SearchSelect
					label="分组映射"
					value={groupMappingId}
					onValueChange={changeMapping}
					options={mappingOptions}
					placeholder="手动填写"
					emptyText="无匹配映射"
				/>
			</div>

			<div className="space-y-1.5">
				<div className="flex items-center justify-between">
					<span className="text-xs text-muted-foreground">分组值</span>
					<ActionButton onClick={addRow}>添加</ActionButton>
				</div>
				<div className="space-y-1">
					{rows.map((row, index) => (
						<div key={row.rowId} className="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] items-center gap-1">
							<Input
								value={row.key}
								placeholder="分组名"
								aria-label={`第 ${index + 1} 行分组名`}
								onClick={(event) => event.stopPropagation()}
								onChange={(event) => changeRowKey(index, event.target.value)}
								className="h-8 text-xs"
							/>
							<Input
								value={row.value}
								placeholder="值"
								aria-label={`第 ${index + 1} 行数值`}
								onClick={(event) => event.stopPropagation()}
								onChange={(event) => changeRowValue(index, event.target.value)}
								className="h-8 text-xs tabular-nums"
							/>
							<ActionIconButton label={`删除第 ${index + 1} 行`} tone="danger" onClick={() => removeRow(index)}>
								<Trash2 className="size-3" aria-hidden="true" />
							</ActionIconButton>
						</div>
					))}
					{rows.length === 0 ? (
						<p className="rounded-md border border-dashed border-border px-2 py-3 text-center text-xs text-muted-foreground">
							暂无分组，点「添加」录入行值
						</p>
					) : null}
				</div>
			</div>

			<div className="space-y-1.5">
				<div className="block space-y-1">
					<span className="block text-xs text-muted-foreground">合计值</span>
					<Input
						value={data.total ?? ""}
						placeholder="如 合计、—"
						onClick={(event) => event.stopPropagation()}
						onChange={(event) =>
							onChange((draft) => {
								draft.total = event.target.value || undefined;
							})
						}
						className="h-8 text-xs"
					/>
				</div>
				<p className="text-xs text-muted-foreground">合计行显示的文本，留空显示「-」。</p>
			</div>
		</div>
	);
}
