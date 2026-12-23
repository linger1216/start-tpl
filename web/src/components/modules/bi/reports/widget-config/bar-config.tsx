import { BarChart3 } from "lucide-react";
import type { MetricRow } from "#/lib/api/bi";
import type { ReportComponent } from "../model";
import { MetricChartConfig } from "./chart-base";
import { SwitchRow } from "./shared";

export function BarConfig({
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
			icon={BarChart3}
			groupHint="X 轴: 自动绑定指标的分组字段"
			showXAxis
			appearanceChildren={(appearance, setAppearanceField) => (
				<>
					<SwitchRow
						label="横向显示"
						checked={Boolean(appearance.horizontal)}
						onCheckedChange={(next) => setAppearanceField("horizontal", next || undefined)}
					/>
					<SwitchRow
						label="堆叠"
						checked={Boolean(appearance.stack)}
						onCheckedChange={(next) => setAppearanceField("stack", next || undefined)}
					/>
				</>
			)}
		/>
	);
}
