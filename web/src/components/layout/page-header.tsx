import { Info } from "lucide-react";
import { useId, useState } from "react";
import { PageTitle } from "#/components/ui/typography";
import { cn } from "#/lib/utils";

/**
 * 标准页面头部 —— 画布纸面 + 底部 1px 分隔,与 DESIGN.md §5.2 一致。
 *
 * 视觉规则:
 *   · 标题 = 宋体 PageTitle,**不做色相强调条**(公文页头是版记,不是海报)
 *   · 描述默认收起 — 标题右侧 (i) trigger,hover / focus-within 弹出 popover
 *   · 想让描述常驻显示(短描述场景),传 `descriptionInline: true`
 *   · 左侧标题块 + 右侧 actions,中间空隙由 grow 占位
 */
export function PageHeader({
	title,
	description,
	actions,
	className,
	descriptionInline = false,
}: {
	title?: React.ReactNode;
	description?: React.ReactNode;
	actions?: React.ReactNode;
	className?: string;
	/** 默认 false —— 描述藏在 (i) trigger 的 popover 里;true 时直接渲染在标题下 */
	descriptionInline?: boolean;
}) {
	const hasDescription = description !== undefined && description !== null;
	const descriptionId = useId();
	const [showInfo, setShowInfo] = useState(false);
	return (
		<section className={cn("page-head", className)}>
			<div className="page-head-row">
				<div className="flex min-w-0 items-start gap-2.5">
					{/* 标题走无衬线(--font-heading);不做色相强调条(页头是版记,不是海报) */}
					<div className="page-title-group">
						{title && <PageTitle>{title}</PageTitle>}
						{hasDescription && !descriptionInline ? (
							<button
								type="button"
								aria-label="页面说明"
								aria-expanded={showInfo}
								aria-controls={descriptionId}
								aria-describedby={descriptionId}
								className="info-trigger"
								onClick={() => setShowInfo((open) => !open)}
								onBlur={() => setShowInfo(false)}
								onKeyDown={(e) => {
									if (e.key === "Escape") setShowInfo(false);
								}}
							>
								<Info className="size-3.5" aria-hidden="true" />
							</button>
						) : null}
						{hasDescription && !descriptionInline ? (
							<div id={descriptionId} className={cn("info-popover", showInfo && "is-open")}>
								{description}
							</div>
						) : null}
					</div>
				</div>
				{actions && <div className="page-actions">{actions}</div>}
			</div>
			{hasDescription && descriptionInline ? <div className="page-sub">{description}</div> : null}
		</section>
	);
}
