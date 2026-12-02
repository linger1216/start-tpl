import { createFileRoute } from "@tanstack/react-router";
import { SettingsUsersPage } from "#/components/modules/settings/users/page";

export const Route = createFileRoute("/(main)/settings/users")({
	component: SettingsUsersPage,
});
