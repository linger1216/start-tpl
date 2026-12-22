/**
 * 报表编辑器本地状态:sheet(名称/描述/共享/状态/配置) + 列树选择。
 * 列树操作保持不可变;叶子转容器时清掉叶子专属字段(容器无 mode)。
 */
import { produce } from "immer";
import { useCallback, useMemo, useState } from "react";

import type { SheetColumnConfig } from "#/lib/api/bi";
import {
	createColumnModeData,
	createEditableSheet,
	createMetricColumnFromMetric,
	createMetricLeafColumn,
	type EditableSheet,
	findColumn,
	isGroupColumn,
	readMetricData,
	removeColumnFromTree,
	type SheetMetricVariant,
} from "./model";

function updateColumnNode(
	columns: SheetColumnConfig[],
	columnId: string,
	updater: (column: SheetColumnConfig) => SheetColumnConfig,
): SheetColumnConfig[] {
	let changed = false;
	const next = columns.map((column) => {
		if (column.id === columnId) {
			changed = true;
			return updater(column);
		}
		if (isGroupColumn(column)) {
			const children = updateColumnNode(column.children ?? [], columnId, updater);
			if (children !== column.children) {
				changed = true;
				return { ...column, children };
			}
		}
		return column;
	});
	return changed ? next : columns;
}

function insertColumnAfter(
	columns: SheetColumnConfig[],
	columnId: string,
	newColumn: SheetColumnConfig,
): SheetColumnConfig[] | null {
	const index = columns.findIndex((column) => column.id === columnId);
	if (index >= 0) {
		const next = [...columns];
		next.splice(index + 1, 0, newColumn);
		return next;
	}
	let changed = false;
	const next = columns.map((column) => {
		if (!isGroupColumn(column) || changed) return column;
		const children = insertColumnAfter(column.children ?? [], columnId, newColumn);
		if (children) {
			changed = true;
			return { ...column, children };
		}
		return column;
	});
	return changed ? next : null;
}

function moveColumnInTree(columns: SheetColumnConfig[], columnId: string, direction: -1 | 1): SheetColumnConfig[] {
	const index = columns.findIndex((column) => column.id === columnId);
	if (index >= 0) {
		const target = index + direction;
		if (target < 0 || target >= columns.length) return columns;
		const next = [...columns];
		[next[index], next[target]] = [next[target], next[index]];
		return next;
	}
	let changed = false;
	const next = columns.map((column) => {
		if (!isGroupColumn(column) || changed) return column;
		const children = moveColumnInTree(column.children ?? [], columnId, direction);
		if (children !== column.children) {
			changed = true;
			return { ...column, children };
		}
		return column;
	});
	return changed ? next : columns;
}

export function useSheetState() {
	const [sheet, setSheet] = useState<EditableSheet>(() => createEditableSheet());
	const [selectedId, setSelectedId] = useState<string | null>(null);

	const init = useCallback((next: EditableSheet) => {
		setSheet(next);
		setSelectedId(null);
	}, []);

	const patchSheet = useCallback((recipe: (draft: EditableSheet) => void) => {
		setSheet((previous) => produce(previous, recipe));
	}, []);

	const select = useCallback((columnId: string | null) => {
		setSelectedId(columnId);
	}, []);

	const addSiblingAfter = (columnId: string) => {
		const node = createMetricLeafColumn();
		setSheet((previous) => {
			const columns = insertColumnAfter(previous.config.columns, columnId, node);
			if (!columns) return previous;
			return { ...previous, config: { ...previous.config, columns } };
		});
		setSelectedId(node.id);
	};

	const addChildToColumn = (columnId: string) => {
		const node = createMetricLeafColumn();
		setSheet((previous) => {
			let inserted = false;
			const columns = updateColumnNode(previous.config.columns, columnId, (column) => {
				inserted = true;
				if (isGroupColumn(column)) {
					return { ...column, children: [...(column.children ?? []), node] };
				}
				// 叶子转容器:容器无 mode/data/format/sort,保留 id/label 与外观/时间。
				return {
					id: column.id,
					label: column.label,
					...(column.searchTime ? { searchTime: column.searchTime } : {}),
					...(column.appearance ? { appearance: column.appearance } : {}),
					children: [node],
				};
			});
			if (!inserted) return previous;
			return { ...previous, config: { ...previous.config, columns } };
		});
		setSelectedId(node.id);
	};

	const addTopColumn = (mode: "metric" | "user" | "formula" = "metric") => {
		const node = createMetricLeafColumn();
		if (mode !== "metric") {
			node.mode = mode;
			node.data = createColumnModeData(node, mode);
		}
		setSheet((previous) => ({
			...previous,
			config: { ...previous.config, columns: [...previous.config.columns, node] },
		}));
		setSelectedId(node.id);
	};

	const addColumnFromMetric = (metric: { id: string; name: string }, variant: SheetMetricVariant = "current") => {
		const selected = selectedId ? findColumn(selectedId, sheet.config.columns) : undefined;
		if (
			selected &&
			selectedId &&
			selected.mode === "metric" &&
			!readMetricData(selected.data).id.trim() &&
			(selected.label === "新列" || !selected.label.trim())
		) {
			setSheet((previous) =>
				produce(previous, (draft) => {
					const column = findColumn(selectedId, draft.config.columns);
					if (!column) return;
					column.label = metric.name;
					column.mode = "metric";
					column.data = { id: metric.id, variant };
				}),
			);
			setSelectedId(selectedId);
			return;
		}
		const node = createMetricColumnFromMetric(metric.name, metric.id, variant);
		setSheet((previous) => ({
			...previous,
			config: { ...previous.config, columns: [...previous.config.columns, node] },
		}));
		setSelectedId(node.id);
	};

	const patchColumn = useCallback((columnId: string, recipe: (draft: SheetColumnConfig) => void) => {
		setSheet((previous) =>
			produce(previous, (draft) => {
				const column = findColumn(columnId, draft.config.columns);
				if (column) recipe(column);
			}),
		);
	}, []);

	const removeColumn = (columnId: string) => {
		const nextColumns = removeColumnFromTree(sheet.config.columns, columnId);
		setSheet((previous) => ({
			...previous,
			config: { ...previous.config, columns: nextColumns },
		}));
		if (selectedId && !findColumn(selectedId, nextColumns)) setSelectedId(null);
	};

	const moveColumn = (columnId: string, direction: -1 | 1) => {
		setSheet((previous) => {
			const columns = moveColumnInTree(previous.config.columns, columnId, direction);
			if (columns === previous.config.columns) return previous;
			return { ...previous, config: { ...previous.config, columns } };
		});
	};

	const selectedColumn = useMemo(
		() => (selectedId ? findColumn(selectedId, sheet.config.columns) : null),
		[selectedId, sheet.config.columns],
	);

	return {
		sheet: sheet as Readonly<EditableSheet>,
		actions: {
			init,
			patchSheet,
			select,
			addSiblingAfter,
			addChildToColumn,
			addTopColumn,
			addColumnFromMetric,
			patchColumn,
			removeColumn,
			moveColumn,
		},
		selection: {
			selectedId,
			selectedColumn: selectedColumn ?? null,
		},
	};
}
