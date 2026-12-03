import { createFileRoute } from "@tanstack/react-router";
import { SettingsLogsPage } from "#/components/modules/settings/logs/page";

export const Route = createFileRoute("/(main)/settings/logs")({
	component: SettingsLogsPage,
});
