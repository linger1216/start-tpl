import { createFileRoute } from "@tanstack/react-router";
import { SettingsTagsPage } from "#/components/modules/settings/tags/page";

export const Route = createFileRoute("/(main)/settings/tags")({
	component: SettingsTagsPage,
});
