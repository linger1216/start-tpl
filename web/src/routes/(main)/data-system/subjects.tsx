import { createFileRoute } from "@tanstack/react-router";
import { DataSubjectsPage } from "#/components/modules/data-system/subjects-page";

export const Route = createFileRoute("/(main)/data-system/subjects")({
	component: DataSubjectsPage,
});
