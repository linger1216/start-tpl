import { createFileRoute } from "@tanstack/react-router";
import { DataPipelinesPage } from "#/components/modules/data-system/pipelines-page";

export const Route = createFileRoute("/(main)/data-system/pipelines")({
	component: DataPipelinesPage,
});
