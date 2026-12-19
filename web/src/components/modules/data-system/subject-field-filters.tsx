import { useQuery } from "@tanstack/react-query";
import { Filter, Plus, X } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import { ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { SearchSelect } from "#/components/ui/search-select";
import { dataApi, type SubjectFilterField, type ValueType } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { newId } from "#/lib/ids";
import { maskValue } from "#/lib/mask";

type FilterRow = { id: string; field: string; value: string };
type EncodedFilter = { field: string; type: ValueType; value: string };

function filterValueLabel(field: SubjectFilterField, value: string): string {
	if (field.type === "boolean") {
		if (value === "true") return "是";
		if (value === "false") return "否";
	}
	return field.masked ? maskValue(value) : value;
}

/**
 * 档案清单顶部的字段筛选:每一行选一个字段,再选一个选项值;
 * 多个筛选用 AND 组合,可随时添加或移除。
 */
export function SubjectFieldFilterBar({
	subjectType,
	onChange,
}: {
	subjectType: string;
	/** 输出给清单接口的 JSON 参数;没有有效筛选时为空字符串。 */
	onChange: (filtersJson: string) => void;
}) {
	const query = useQuery(dataApi.subjectFilterOptions.queryOptions(subjectType));
	const fields = query.data ?? [];
	const [rows, setRows] = useState<FilterRow[]>([]);

	const encoded = useMemo(() => {
		const active: EncodedFilter[] = [];
		for (const row of rows) {
			const field = fields.find((item) => item.key === row.field);
			if (!field || !row.value) continue;
			active.push({ field: field.key, type: field.type, value: row.value });
		}
		return active.length ? JSON.stringify(active) : "";
	}, [fields, rows]);

	const onChangeRef = useRef(onChange);
	const emitted = useRef(false);
	useEffect(() => {
		onChangeRef.current = onChange;
	});
	useEffect(() => {
		if (!emitted.current) {
			emitted.current = true;
			return;
		}
		onChangeRef.current(encoded);
	}, [encoded]);

	function addRow() {
		const used = new Set(rows.map((row) => row.field));
		const field =
			fields.find((item) => !used.has(item.key) && item.values.length > 0) ??
			fields.find((item) => !used.has(item.key));
		if (!field) return;
		setRows((previous) => [...previous, { id: newId(), field: field.key, value: "" }]);
	}

	return (
		<div className="flex flex-wrap items-center gap-x-3 gap-y-2">
			<span className="flex shrink-0 items-center gap-1.5 text-xs font-medium text-foreground">
				<Filter className="size-3.5 text-muted-foreground" />
				字段筛选
			</span>
			{rows.map((row, index) => {
				const field = fields.find((item) => item.key === row.field);
				const usedElsewhere = new Set(rows.filter((item) => item.id !== row.id).map((item) => item.field));
				const fieldOptions = fields
					.filter((item) => !usedElsewhere.has(item.key))
					.map((item) => ({ value: item.key, label: item.label || item.key }));
				const valueOptions = (field?.values ?? []).map((value) => ({
					value,
					label: filterValueLabel(field as SubjectFilterField, value),
				}));
				return (
					<div key={row.id} className="flex items-center gap-1">
						<div className="w-36">
							<SearchSelect
								label={`筛选字段 ${index + 1}`}
								value={row.field || undefined}
								options={fieldOptions}
								loading={query.isPending}
								placeholder="选择字段"
								onValueChange={(next) => {
									setRows((previous) =>
										previous.map((item) => (item.id === row.id ? { ...item, field: next, value: "" } : item)),
									);
								}}
							/>
						</div>
						<div className="w-44">
							<SearchSelect
								label={`筛选值 ${index + 1}`}
								value={row.value || undefined}
								options={valueOptions}
								loading={query.isPending && Boolean(field)}
								disabled={!field || query.isPending || valueOptions.length === 0}
								placeholder={
									!field
										? "先选字段"
										: query.isPending
											? "读取选项…"
											: valueOptions.length === 0
												? "暂无可选值"
												: "选择值"
								}
								onValueChange={(next) => {
									setRows((previous) => previous.map((item) => (item.id === row.id ? { ...item, value: next } : item)));
								}}
							/>
						</div>
						<ActionIconButton
							label="移除筛选"
							onClick={() => setRows((previous) => previous.filter((item) => item.id !== row.id))}
						>
							<X className="size-3.5" />
						</ActionIconButton>
					</div>
				);
			})}
			<Button
				type="button"
				variant="outline"
				size="sm"
				disabled={query.isPending || rows.length >= fields.length}
				onClick={addRow}
			>
				<Plus className="size-3.5" /> 添加筛选
			</Button>
			{query.isError ? <span className="text-xs text-destructive">{toApiError(query.error).message}</span> : null}
		</div>
	);
}
