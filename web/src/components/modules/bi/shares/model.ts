import type { SharePermission, ShareRow, ShareTargetType, UserBrief } from "#/lib/api/bi";

/** 弹窗与列表共用的一组分享目标引用(已规范化的目标类型)。 */
export type ShareTargetRef = {
	targetType: ShareTargetType;
	targetId: string;
	targetName: string;
};

const SHARE_TARGET_LABELS: Record<ShareTargetType, string> = {
	METRIC: "指标",
	SHEET: "报表",
	REPORT: "报告",
};

export const SHARE_TARGET_TYPE_OPTIONS: Array<{ value: ShareTargetType; label: string }> = [
	{ value: "METRIC", label: "指标" },
	{ value: "SHEET", label: "报表" },
	{ value: "REPORT", label: "报告" },
];

const SHARE_PERMISSION_LABELS: Record<SharePermission, string> = {
	ALLOW: "可转发",
	DENY: "不可转发",
};

export const SHARE_PERMISSION_OPTIONS: Array<{ value: SharePermission; label: string; hint: string }> = [
	{ value: "ALLOW", label: "允许二次转发", hint: "接收人可以把这条分享继续转发给其他同事" },
	{ value: "DENY", label: "不允许二次转发", hint: "接收人只能自己查看和评论,不能继续转发" },
];

/** 目标类型是否属于分享/评论支持的三种资源。 */
export function isShareTargetType(value: string): value is ShareTargetType {
	return value === "METRIC" || value === "SHEET" || value === "REPORT";
}

export function shareTargetTypeLabel(value: string): string {
	return isShareTargetType(value) ? SHARE_TARGET_LABELS[value] : "未知类型";
}

export function sharePermissionLabel(value: string): string {
	if (value === "ALLOW") return SHARE_PERMISSION_LABELS.ALLOW;
	if (value === "DENY") return SHARE_PERMISSION_LABELS.DENY;
	return value || "未设置";
}

/** 分享权限是否允许接收人继续转发。 */
export function sharePermissionAllowsForward(value: string): boolean {
	return value === "ALLOW";
}

export function sharePermissionHint(value: SharePermission): string {
	return SHARE_PERMISSION_OPTIONS.find((option) => option.value === value)?.hint ?? "";
}

/** 分享行 → 规范化的目标引用;目标类型非法时返回 null。 */
export function shareTargetRefFromRow(row: ShareRow): ShareTargetRef | null {
	if (!isShareTargetType(row.targetType) || !row.targetId) return null;
	return {
		targetType: row.targetType,
		targetId: row.targetId,
		targetName: row.targetName,
	};
}

/** 用户简要信息 → 展示名(优先姓名,其次邮箱)。 */
export function shareUserLabel(user: UserBrief | null | undefined): string {
	if (!user) return "";
	return user.name?.trim() || user.email?.trim() || "";
}

/** 撤销分享确认文案里的接收人称呼。 */
export function shareRecipientLabel(row: ShareRow): string {
	const label = shareUserLabel(row.toUser);
	return label ? `「${label}」` : "该接收人";
}

/** 列表关键词过滤:目标名称、接收人、分享人、目标类型标签任一命中即保留。 */
export function shareRowMatchesKeyword(row: ShareRow, keyword: string): boolean {
	const needle = keyword.trim().toLowerCase();
	if (!needle) return true;
	const fields = [
		row.targetName,
		row.targetId,
		shareTargetTypeLabel(row.targetType),
		row.toUser?.name,
		row.toUser?.email,
		row.fromUser?.name,
		row.fromUser?.email,
	];
	return fields.some((field) =>
		String(field ?? "")
			.toLowerCase()
			.includes(needle),
	);
}
