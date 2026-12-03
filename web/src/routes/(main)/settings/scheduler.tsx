import { createFileRoute } from "@tanstack/react-router";
import { SettingsSchedulerPage } from "#/components/modules/settings/scheduler/page";

export const Route = createFileRoute("/(main)/settings/scheduler")({
	component: SettingsSchedulerPage,
});
