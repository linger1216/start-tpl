import { createFileRoute } from "@tanstack/react-router";
import { SettingsRolesPage } from "#/components/modules/settings/roles/page";

export const Route = createFileRoute("/(main)/settings/roles")({
	component: SettingsRolesPage,
});
