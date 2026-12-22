import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { BiSheetEditorPage, type SheetEditorMode } from "#/components/modules/bi/sheets/editor-page";

export const Route = createFileRoute("/(main)/bi/sheets/$sheetId")({
	validateSearch: z.object({
		mode: z.enum(["edit", "preview", "clone"]).optional(),
	}),
	component: BiSheetEditorRoute,
});

function BiSheetEditorRoute() {
	const { sheetId } = Route.useParams();
	const { mode } = Route.useSearch();
	const navigate = useNavigate();
	const isNew = sheetId === "new";
	const currentMode: SheetEditorMode = isNew ? "edit" : (mode ?? "preview");
	return (
		<BiSheetEditorPage
			sheetId={sheetId}
			mode={currentMode}
			onModeChange={(next) => {
				void navigate({
					to: "/bi/sheets/$sheetId",
					params: { sheetId },
					search: next === "preview" ? {} : { mode: "edit" },
					replace: true,
				});
			}}
		/>
	);
}
