import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { BiReportEditorPage, type ReportEditorMode } from "#/components/modules/bi/reports/editor-page";

export const Route = createFileRoute("/(main)/bi/reports/$reportId")({
	validateSearch: z.object({
		mode: z.enum(["edit", "preview"]).optional(),
	}),
	component: BiReportEditorRoute,
});

function BiReportEditorRoute() {
	const { reportId } = Route.useParams();
	const { mode } = Route.useSearch();
	const navigate = useNavigate();
	const isNew = reportId === "new";
	const currentMode: ReportEditorMode = mode ?? (isNew ? "edit" : "preview");
	return (
		<BiReportEditorPage
			reportId={reportId}
			mode={currentMode}
			onModeChange={(next) => {
				void navigate({
					to: "/bi/reports/$reportId",
					params: { reportId },
					search: { mode: next },
					replace: true,
				});
			}}
		/>
	);
}
