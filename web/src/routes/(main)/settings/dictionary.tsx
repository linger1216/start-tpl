import { createFileRoute } from "@tanstack/react-router";
import { SettingsDictionaryPage } from "#/components/modules/settings/dictionary/page";

export const Route = createFileRoute("/(main)/settings/dictionary")({
	component: SettingsDictionaryPage,
});
