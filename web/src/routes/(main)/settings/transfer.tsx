import { createFileRoute } from "@tanstack/react-router";

import { SettingsTransferPage } from "#/components/modules/settings/transfer/page";

export const Route = createFileRoute("/(main)/settings/transfer")({
	component: SettingsTransferPage,
});
