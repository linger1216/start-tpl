import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { SettingsProfilePage } from "#/components/modules/settings/profile/page";

export const Route = createFileRoute("/(main)/settings/profile")({
	validateSearch: z.object({ verifyToken: z.string().optional() }),
	component: ProfileRoute,
});

function ProfileRoute() {
	const { verifyToken } = Route.useSearch();
	return <SettingsProfilePage verifyToken={verifyToken} />;
}
