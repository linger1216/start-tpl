import { Tag } from "#/components/ui/tag";
import type { ConditionNode, DataSourceType, ExternalDataSourceType, GroupMappingRule } from "#/lib/api/bi";
import { isConditionGroup } from "#/lib/api/bi";

export const DATA_SOURCE_TYPE_LABELS: Record<DataSourceType, string> = {
	mysql: "MySQL",
	postgresql: "PostgreSQL",
	internal_raw: "数据系统原始数据",
	internal_subject: "数据系统主体档案",
};

export const DATA_SOURCE_TYPE_OPTIONS: Array<{ value: ExternalDataSourceType; label: string }> = [
	{ value: "mysql", label: "MySQL" },
	{ value: "postgresql", label: "PostgreSQL" },
];

export function sourceTypeLabel(value: string): string {
	return DATA_SOURCE_TYPE_LABELS[value as DataSourceType] ?? value;
}

export function isExternalDataSourceType(value: string): value is ExternalDataSourceType {
	return value === "mysql" || value === "postgresql";
}

export function isInternalDataSourceType(value: string): boolean {
	return value === "internal_raw" || value === "internal_subject";
}

/** 引用来源的失效文案由后端直接给出;空值与「引用已失效」都视为失效。 */
export function isSourceRefInvalid(refName: string): boolean {
	const name = refName.trim();
	return name === "" || name === "引用已失效";
}

export function sourceRefSummary(refName: string): string {
	return `数据系统 · ${isSourceRefInvalid(refName) ? "引用已失效" : refName}`;
}

/** 状态不靠颜色单独表达:文字 + 圆点 + 软底。 */
export function BiStatusTag({ value }: { value: number | boolean }) {
	const enabled = typeof value === "boolean" ? value : Number(value) === 1;
	return (
		<Tag
			variant="outline"
			className={
				enabled
					? "gap-1.5 border-transparent bg-success-soft text-success-fg"
					: "gap-1.5 border-border text-muted-foreground"
			}
		>
			<span
				aria-hidden="true"
				className={enabled ? "size-1.5 rounded-full bg-success" : "size-1.5 rounded-full bg-muted-foreground"}
			/>
			{enabled ? "启用" : "停用"}
		</Tag>
	);
}

export function BiShareTag({ share }: { share: number | boolean }) {
	const shared = typeof share === "boolean" ? share : Number(share) === 1;
	return (
		<Tag
			variant="outline"
			className={shared ? "border-transparent bg-hue-blue-soft text-hue-blue-fg" : "text-muted-foreground"}
		>
			{shared ? "已共享" : "私有"}
		</Tag>
	);
}

export function sourceHostSummary(host: string, port: number | string, database: string): string {
	return `${host || "未填写主机"}:${port || "—"}/${database || "未填写库"}`;
}

/** 分组映射的目标值去重列表(保持出现顺序)。 */
export function uniqueMappingTargets(config: GroupMappingRule[] | undefined): string[] {
	const targets: string[] = [];
	const seen = new Set<string>();
	for (const rule of config ?? []) {
		const target = rule.target.trim();
		if (target && !seen.has(target)) {
			seen.add(target);
			targets.push(target);
		}
	}
	return targets;
}

/** 条件树的叶子节点数量(条件数)。 */
export function countConditionLeaves(node: ConditionNode | null | undefined): number {
	if (!node) return 0;
	if (isConditionGroup(node)) {
		return (node.items ?? []).reduce((sum, item) => sum + countConditionLeaves(item), 0);
	}
	return 1;
}
