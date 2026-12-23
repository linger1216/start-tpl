import { Heading1, Palette } from "lucide-react";

import { Textarea } from "#/components/ui/textarea";
import type { TextAppearance } from "../../shared/model";
import { TextAppearanceBar } from "../../sheets/text-appearance-bar";
import type { ReportComponent, TitleData } from "../model";
import { PropsSection } from "./shared";

export function TitleConfig({
	component,
	onUpdateData,
}: {
	component: ReportComponent;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
}) {
	const data = component.data as TitleData;
	const appearance = data.appearance ?? {};
	return (
		<>
			<PropsSection icon={Heading1} title="内容">
				<div className="space-y-1">
					<span className="block text-xs text-muted-foreground">标题文案</span>
					<Textarea
						value={data.title ?? ""}
						rows={3}
						placeholder="标题内容"
						className="min-h-16 text-xs"
						onChange={(event) =>
							onUpdateData((draft) => {
								draft.title = event.target.value;
							})
						}
					/>
				</div>
			</PropsSection>
			<PropsSection icon={Palette} title="外观">
				<TextAppearanceBar
					value={appearance}
					onChange={(recipe) =>
						onUpdateData((draft) => {
							if (!draft.appearance) draft.appearance = {};
							recipe(draft.appearance as TextAppearance);
						})
					}
				/>
			</PropsSection>
		</>
	);
}
