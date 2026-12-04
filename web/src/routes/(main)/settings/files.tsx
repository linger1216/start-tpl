import { createFileRoute } from "@tanstack/react-router";
import { SettingsFilesPage } from "#/components/modules/settings/files/page";

export const Route = createFileRoute("/(main)/settings/files")({
	component: SettingsFilesPage,
});
