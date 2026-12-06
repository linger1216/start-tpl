import { createFileRoute } from "@tanstack/react-router";
import { DataRawPage } from "#/components/modules/data-system/raw-page";

export const Route = createFileRoute("/(main)/data-system/raw")({
	component: DataRawPage,
});
