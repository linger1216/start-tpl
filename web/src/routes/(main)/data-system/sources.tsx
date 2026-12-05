import { createFileRoute } from "@tanstack/react-router";
import { DataSourcesPage } from "#/components/modules/data-system/sources-page";

export const Route = createFileRoute("/(main)/data-system/sources")({
	component: DataSourcesPage,
});
