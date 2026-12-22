import { Link } from "@tanstack/react-router";
import { Check, Lock } from "lucide-react";

import { Tag } from "#/components/ui/tag";
import type { ShareTargetType, UserBrief } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import { isShareTargetType, sharePermissionAllowsForward, sharePermissionLabel, shareTargetTypeLabel } from "./model";

const SHARE_TARGET_TONES: Record<ShareTargetType, string> = {
	METRIC: "border-transparent bg-hue-teal-soft text-hue-teal-fg",
	SHEET: "border-transparent bg-hue-blue-soft text-hue-blue-fg",
	REPORT: "border-transparent bg-hue-violet-soft text-hue-violet-fg",
};

/** 目标类型标签:文字 + 分类色,不靠颜色单独表达。 */
export function ShareTargetTypeTag({ value }: { value: string }) {
	if (!isShareTargetType(value)) {
		return (
			<Tag variant="outline" className="text-muted-foreground">
				{shareTargetTypeLabel(value)}
			</Tag>
		);
	}
	return (
		<Tag variant="outline" className={SHARE_TARGET_TONES[value]}>
			{shareTargetTypeLabel(value)}
		</Tag>
	);
}

/** 转发权限标签:图标 + 文字,可转发走成功语义,不可转发走中性描边。 */
export function SharePermissionTag({ value }: { value: string }) {
	const allowsForward = sharePermissionAllowsForward(value);
	return (
		<Tag
			variant="outline"
			className={
				allowsForward
					? "gap-1 border-transparent bg-success-soft text-success-fg"
					: "gap-1 border-border text-muted-foreground"
			}
		>
			{allowsForward ? <Check aria-hidden /> : <Lock aria-hidden />}
			{sharePermissionLabel(value)}
		</Tag>
	);
}

/** 用户姓名 / 邮箱两行单元格;空用户按调用方给的文案显示为标签(如「链接分享」)。 */
export function ShareUserCell({ user, emptyLabel }: { user: UserBrief | null | undefined; emptyLabel: string }) {
	if (!user) {
		return (
			<Tag variant="outline" className="text-muted-foreground">
				{emptyLabel}
			</Tag>
		);
	}
	const name = user.name?.trim();
	const email = user.email?.trim();
	const primary = name || email || "未命名用户";
	return (
		<div className="flex min-w-0 flex-col">
			<span className="truncate text-sm text-foreground" title={primary}>
				{primary}
			</span>
			<span className="truncate text-xs text-muted-foreground" title={email || "未填写邮箱"}>
				{email || "未填写邮箱"}
			</span>
		</div>
	);
}

/** 分享目标名称:报告 / 报表直接进只读预览,指标回到指标库。 */
export function ShareTargetLink({
	targetType,
	targetId,
	targetName,
	className,
}: {
	targetType: string;
	targetId: string;
	targetName: string;
	className?: string;
}) {
	const label = targetName.trim() || "资源已删除";
	const linkClass = cn(
		"block truncate text-sm font-medium text-foreground underline-offset-2 hover:underline",
		className,
	);

	if (!isShareTargetType(targetType) || !targetId) {
		return (
			<span className="block truncate text-sm text-muted-foreground" title={label}>
				{label}
			</span>
		);
	}
	if (targetType === "REPORT") {
		return (
			<Link
				to="/bi/reports/$reportId"
				params={{ reportId: targetId }}
				search={{ mode: "preview" }}
				className={linkClass}
				title={label}
			>
				{label}
			</Link>
		);
	}
	if (targetType === "SHEET") {
		return (
			<Link
				to="/bi/sheets/$sheetId"
				params={{ sheetId: targetId }}
				search={{ mode: "preview" }}
				className={linkClass}
				title={label}
			>
				{label}
			</Link>
		);
	}
	return (
		<Link to="/bi/metrics" className={linkClass} title={label}>
			{label}
		</Link>
	);
}
