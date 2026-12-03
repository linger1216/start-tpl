import { createFileRoute } from "@tanstack/react-router";
import { SettingsDataScopePage } from "#/components/modules/settings/data-scope/page";

export const Route = createFileRoute("/(main)/settings/data-scope")({
	component: SettingsDataScopePage,
});
