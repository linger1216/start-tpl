import { createFileRoute } from "@tanstack/react-router";
import { DataSyncLogsPage } from "#/components/modules/data-system/sync-logs-page";

export const Route = createFileRoute("/(main)/data-system/sync-logs")({
	component: DataSyncLogsPage,
});
