import { createFileRoute } from "@tanstack/react-router";
import { SettingsDataPluginsPage } from "#/components/modules/settings/data-plugins/page";

export const Route = createFileRoute("/(main)/settings/data-plugins")({
	component: SettingsDataPluginsPage,
});
