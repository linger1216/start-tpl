import { createFileRoute } from "@tanstack/react-router";
import { DataMappingsPage } from "#/components/modules/data-system/mappings-page";

export const Route = createFileRoute("/(main)/data-system/mappings")({
	component: DataMappingsPage,
});
