import type { TaskReportData } from "#/lib/api/task-close";
import { isRecord } from "#/lib/task/json";
import type { ReportValue, TaskReportSchema } from "#/lib/task/report-spec";

/** 填报值 / 行 / 附件行 / 字段形状 —— 编辑区、只读区、表格视图共用(真源在 `lib/task/report-spec.ts`) */
export type { ReportRow as Row, ReportValue as Value } from "#/lib/task/report-spec";
/** reportGet 带回来的附件行(按 id 查文件名) */
export type ReportFile = ReportData["files"][number];
/** 顶层字段与数组元素字段的公共形状(元素层没有 allowEmpty) */
export type ReportFieldLike = Omit<TaskReportSchema["fields"][number], "allowEmpty" | "required"> & {
	allowEmpty?: boolean;
	required?: boolean;
};
/** 填报详情（REST 适配层输出形状）。 */
export type ReportData = TaskReportData;

/** 未知值 → 字符串数组(非法项丢弃)。 */
export const stringArrayOf = (value: unknown): string[] =>
	Array.isArray(value) ? value.filter((item): item is string => typeof item === "string") : [];

/** 未知值 → 对象数组(非法项丢弃)。 */
export const recordArrayOf = (value: unknown): Record<string, ReportValue>[] =>
	Array.isArray(value) ? value.filter((item): item is Record<string, ReportValue> => isRecord(item)) : [];

/** 表格里一列的下限宽度 —— 日期、附件、多选天生占地方,文本窄;列数增加时由表格横向滚动承接。 */
export function fieldColMinWidth(field: ReportFieldLike): number {
	switch (field.type) {
		case "date":
		case "datetime":
			return 144;
		case "attachment":
			return 192;
		case "integer":
		case "decimal":
			return 112;
		default:
			return 160;
	}
}

/** 文本型填报控件的输入属性。 */
export function textControlAttrs(field: ReportFieldLike) {
	const numeric = field.type === "integer" || field.type === "decimal";
	return {
		// 数字字段用 text + inputMode：type=number 会在输入 "-" / "1." 中间态时吞掉字符。
		type: field.type === "phone" ? "tel" : field.type === "email" ? "email" : "text",
		inputMode:
			field.type === "phone"
				? "tel"
				: field.type === "email"
					? "email"
					: field.type === "integer"
						? "numeric"
						: field.type === "decimal"
							? "decimal"
							: undefined,
		step: field.type === "decimal" ? "any" : undefined,
		placeholder:
			field.type === "phone"
				? "11 位手机号,如 13800138000"
				: field.type === "email"
					? "name@example.com"
					: numeric
						? "请输入数字"
						: "文本",
	} as const;
}

/** 文本输入与只读值使用同一字符串口径。 */
export function textValueOf(value: string | number | boolean | null | undefined): string {
	return value == null ? "" : String(value);
}
