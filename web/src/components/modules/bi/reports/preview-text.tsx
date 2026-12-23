import type { CSSProperties } from "react";
import type { PreviewRow } from "#/lib/api/bi";
import { signColor, type TextAppearance, toTextCssStyle } from "../shared/model";

import type { TextData } from "./model";
import { evalExpr } from "./text-template";

export type MetricSource = {
	rows: PreviewRow[];
	total: PreviewRow | null;
};

function styleFor(
	appearance: TextAppearance | undefined,
	sign?: number,
	positiveColor?: string,
	negativeColor?: string,
): CSSProperties {
	const style = toTextCssStyle(appearance);
	if (sign !== undefined) style.color = signColor(sign, positiveColor, negativeColor);
	return style;
}

/** 解析时间变量段需要的 endTime "YYYY-MM-DD" 前缀。 */
function parseDateParts(endTime: string): { year: string; month: string; day: string } | null {
	const matched = endTime.match(/^(\d{4})-(\d{2})-(\d{2})/);
	if (!matched) return null;
	return {
		year: matched[1],
		month: String(Number(matched[2])),
		day: String(Number(matched[3])),
	};
}

export function PreviewText({
	config,
	metricData,
	endTime,
}: {
	config: TextData;
	metricData: Record<number, MetricSource>;
	endTime: string;
}) {
	const segments = config.segments ?? [];
	if (segments.length === 0) {
		return <div className="py-6 text-center text-xs text-muted-foreground">请在右侧配置片段</div>;
	}
	const dateParts = parseDateParts(endTime);
	return (
		<div
			className="whitespace-pre-wrap text-sm leading-relaxed"
			style={{
				paddingLeft: config.indent ? `${config.indent}em` : undefined,
				textAlign: config.align,
			}}
		>
			{segments.map((segment, index) => {
				if (segment.mode === "text") {
					return (
						// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段 schema 无稳定 id，按片段顺序渲染
						<span key={index} style={styleFor(segment.appearance)}>
							{segment.content}
						</span>
					);
				}
				if (segment.mode === "br") {
					// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段 schema 无稳定 id，按片段顺序渲染
					return <br key={index} />;
				}
				if (segment.mode === "divider") {
					// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段 schema 无稳定 id，按片段顺序渲染
					return <hr key={index} className="my-2 border-border" />;
				}
				if (segment.mode === "time") {
					// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段 schema 无稳定 id，按片段顺序渲染
					if (!dateParts) return <span key={index} />;
					const value =
						segment.unit === "year"
							? `${dateParts.year}年`
							: segment.unit === "month"
								? `${dateParts.month}月`
								: `${dateParts.day}日`;
					return (
						// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段 schema 无稳定 id，按片段顺序渲染
						<span key={index} style={styleFor(segment.appearance)}>
							{value}
						</span>
					);
				}
				const source = metricData[index] ?? { rows: [], total: null };
				const { prefix, value, sign } = evalExpr(segment.expr, source.rows, source.total);
				const autoColor = segment.expr.autoColor;
				return (
					// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段 schema 无稳定 id，按片段顺序渲染
					<span key={index}>
						{prefix ? <span style={styleFor(segment.appearance)}>{prefix}</span> : null}
						<span
							style={styleFor(
								segment.appearance,
								autoColor ? sign : undefined,
								segment.expr.positiveColor,
								segment.expr.negativeColor,
							)}
						>
							{value}
						</span>
					</span>
				);
			})}
		</div>
	);
}
