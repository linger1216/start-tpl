import { createFileRoute } from "@tanstack/react-router";
import { SettingsParametersPage } from "#/components/modules/settings/parameters/page";

export const Route = createFileRoute("/(main)/settings/parameters")({
	component: SettingsParametersPage,
});
