import { createFileRoute } from "@tanstack/react-router";
import { ModuleOverview } from "#/components/layout/module-overview";

export const Route = createFileRoute("/(main)/data-system/")({
	component: () => <ModuleOverview path="/data-system" />,
});
