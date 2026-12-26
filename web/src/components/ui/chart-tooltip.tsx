import { useRef, useState } from "react";

export type ChartTipLine = { color?: string; label: string; value: string };

export type ChartTipData = {
	x: number;
	y: number;
	title: string;
	lines: ChartTipLine[];
	below: boolean;
};

/** 图表悬停/聚焦提示：坐标相对最近的使用者容器（.dvc-plot）。 */
export function useChartTip() {
	const [tip, setTip] = useState<ChartTipData | null>(null);
	const ref = useRef<HTMLDivElement | null>(null);

	function show(event: { clientX: number; clientY: number }, title: string, lines: ChartTipLine[]) {
		const rect = ref.current?.getBoundingClientRect();
		if (!rect) return;
		const x = event.clientX - rect.left;
		const y = event.clientY - rect.top;
		const edge = Math.min(82, Math.max(0, rect.width / 2));
		setTip({
			x: Math.min(Math.max(x, edge), Math.max(edge, rect.width - edge)),
			y,
			title,
			lines,
			below: y < 76,
		});
	}

	return { tip, ref, show, hide: () => setTip(null) };
}

export function ChartTip({ tip }: { tip: ChartTipData | null }) {
	if (!tip) return null;
	return (
		<div
			className="dvc-tooltip"
			role="tooltip"
			style={{
				left: tip.x,
				top: tip.y,
				transform: tip.below ? "translate(-50%, 12px)" : "translate(-50%, calc(-100% - 10px))",
			}}
		>
			<div className="dvc-tooltip-title">{tip.title}</div>
			<div className="dvc-tooltip-lines">
				{tip.lines.map((line) => (
					<div key={line.label} className="dvc-tooltip-row">
						<span className="dvc-tooltip-label">
							{line.color ? <i style={{ backgroundColor: line.color }} /> : null}
							{line.label}
						</span>
						<span className="dvc-tooltip-value">{line.value}</span>
					</div>
				))}
			</div>
		</div>
	);
}
