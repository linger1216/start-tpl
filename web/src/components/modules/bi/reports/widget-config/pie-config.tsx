import { PieChart } from "lucide-react";
import type { MetricRow } from "#/lib/api/bi";
import type { ReportComponent } from "../model";
import { MetricChartConfig } from "./chart-base";
import { SwitchRow } from "./shared";

export function PieConfig({
	component,
	onUpdateData,
	metrics,
}: {
	component: ReportComponent;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
	metrics: MetricRow[];
}) {
	return (
		<MetricChartConfig
			component={component}
			onUpdateData={onUpdateData}
			metrics={metrics}
			icon={PieChart}
			groupHint="X 轴 / 扇区: 自动绑定指标的分组字段"
			variantLabel="Y 轴: 值变体（可多选，预览取首个）"
			appearanceChildren={(appearance, setAppearanceField) => (
				<>
					<SwitchRow
						label="玫瑰图"
						checked={Boolean(appearance.roseType)}
						onCheckedChange={(next) => setAppearanceField("roseType", next || undefined)}
					/>
					<SwitchRow
						label="显示百分比"
						checked={Boolean(appearance.percent)}
						onCheckedChange={(next) => setAppearanceField("percent", next || undefined)}
					/>
				</>
			)}
		/>
	);
}
