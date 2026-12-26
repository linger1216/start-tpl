import { Tag } from "#/components/ui/tag";
import type { QualityRunStatus, QualityStatus } from "#/lib/api/quality";

export function QualityStatusTag({ status }: { status: QualityStatus | "" }) {
	if (status === "passed") {
		return (
			<Tag variant="secondary" className="bg-hue-teal-soft text-hue-teal-fg">
				通过
			</Tag>
		);
	}
	if (status === "failed") {
		return <Tag variant="destructive">失败</Tag>;
	}
	if (status === "unverified") {
		return (
			<Tag variant="outline" className="text-muted-foreground">
				未验证
			</Tag>
		);
	}
	return (
		<Tag variant="ghost" className="text-muted-foreground">
			未运行
		</Tag>
	);
}

export function QualityRunStatusTag({ status }: { status: QualityRunStatus }) {
	if (status === "running") {
		return <Tag variant="secondary">运行中</Tag>;
	}
	if (status === "success") {
		return (
			<Tag variant="secondary" className="bg-hue-teal-soft text-hue-teal-fg">
				成功
			</Tag>
		);
	}
	if (status === "failed") {
		return <Tag variant="destructive">有失败</Tag>;
	}
	return <Tag variant="destructive">执行异常</Tag>;
}

const CATEGORY_LABELS: Record<string, string> = {
	functional: "功能",
	permission: "权限",
	security: "安全",
	performance: "性能",
	"code-quality": "代码质量",
	ux: "用户体验",
};

export function formatRunScope(scope: string): string {
	if (!scope || scope === "all") {
		return "全部用例";
	}
	const parts = scope.split(";").map((part) => {
		if (part.startsWith("categories:")) {
			const labels = part
				.slice("categories:".length)
				.split(",")
				.map((key) => CATEGORY_LABELS[key] ?? key);
			return `类别：${labels.join("、")}`;
		}
		if (part.startsWith("cases:")) {
			const ids = part.slice("cases:".length).split(",");
			return ids.length > 3 ? `用例：${ids.slice(0, 3).join("、")}…` : `用例：${ids.join("、")}`;
		}
		return part;
	});
	return parts.join("；");
}

export function formatDuration(durationMs: number): string {
	if (!durationMs || durationMs <= 0) {
		return "-";
	}
	return `${(durationMs / 1000).toFixed(1)} s`;
}
