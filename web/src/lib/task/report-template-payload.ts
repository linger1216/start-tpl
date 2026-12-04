import type { TaskReportSchema } from "#/lib/task/report-spec";

/** 编辑态字段(顶层/元素共用);`original` 用来保留界面上没暴露的属性。 */
type OriginalField =
	| TaskReportSchema["fields"][number]
	| NonNullable<TaskReportSchema["fields"][number]["itemFields"]>[number];

type FieldDraft = {
	id: string;
	label: string;
	type: string;
	required: boolean;
	allowEmpty?: boolean;
	options?: string[];
	/** 字段原始对象:展开它可保留界面没暴露的 `requiredWhen` / `readOnly` 等属性 */
	original?: OriginalField;
	/** 仅数组类型使用;元素层不再允许嵌套数组 */
	itemFields?: FieldDraft[];
};

/** 只有单选 / 多选有候选值;其它类型即使草稿里残留 options,提交时也要清掉 */
const selectable = (type: string) => type === "select" || type === "multiselect";

/**
 * 数组元素 → payload。
 *
 * 元素行在界面上只能改 id / label / type / required,所以先展开 `original` 保住
 * `requiredWhen`、`readOnly` 等隐藏属性,再覆盖可编辑项;id / label 统一 trim。
 */
const itemPayloadOf = (item: FieldDraft) => ({
	...item.original,
	id: item.id.trim(),
	label: item.label.trim(),
	type: item.type,
	required: item.required,
	options: selectable(item.type) ? item.options : undefined,
});

/**
 * 编辑态草稿 → 模板 `payload`(发布 / 保存共用)。
 *
 * 关键约束:
 * - 顶层 `rules` 与字段 / 元素上的 `requiredWhen`、`readOnly` 等**界面没暴露**的属性,
 *   通过展开 `original` 原样带回,避免「保存一次就把高级属性抹掉」。
 * - `id` / `label` 提交前 trim;非选择类型不写 `options`,防止脏数据再进 schema。
 * - EXCEL 模板以工作簿为准:字段与规则强制清空,只保留 `excel` 配置。
 * - `id: "report"` 是 schema 的逻辑标识,不是数据库主键。
 */
export function reportTemplatePayloadOf(input: {
	kind: TaskReportSchema["kind"];
	rules: TaskReportSchema["rules"];
	fields: FieldDraft[];
	excel?: TaskReportSchema["excel"];
}): unknown {
	const excel = input.kind === "EXCEL";
	return {
		id: "report",
		kind: input.kind,
		// Excel 模板没有结构化字段;强制清空可避免从其它类型切换过来时残留旧字段
		fields: excel
			? []
			: input.fields.map((field) => ({
					...field.original,
					id: field.id.trim(),
					label: field.label.trim(),
					type: field.type,
					required: field.required,
					allowEmpty: field.type === "select" && field.allowEmpty,
					options: selectable(field.type) ? field.options : undefined,
					itemFields: field.type === "array" ? (field.itemFields ?? []).map(itemPayloadOf) : undefined,
				})),
		excel: excel ? input.excel : undefined,
		rules: excel ? [] : input.rules,
	};
}
