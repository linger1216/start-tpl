import { createFileRoute } from "@tanstack/react-router";
import { SettingsMenusPage } from "#/components/modules/settings/menus/page";

export const Route = createFileRoute("/(main)/settings/menus")({
	component: SettingsMenusPage,
});
