import { LineChart } from "lucide-react";
import type { MetricRow } from "#/lib/api/bi";
import type { ReportComponent } from "../model";
import { MetricChartConfig } from "./chart-base";
import { SwitchRow } from "./shared";

export function LineConfig({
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
			icon={LineChart}
			groupHint="X 轴: 自动绑定指标的分组字段"
			showXAxis
			appearanceChildren={(appearance, setAppearanceField) => (
				<>
					<SwitchRow
						label="面积填充"
						checked={Boolean(appearance.showArea)}
						onCheckedChange={(next) => setAppearanceField("showArea", next || undefined)}
					/>
					<SwitchRow
						label="平滑曲线"
						checked={Boolean(appearance.smooth)}
						onCheckedChange={(next) => setAppearanceField("smooth", next || undefined)}
					/>
				</>
			)}
		/>
	);
}
