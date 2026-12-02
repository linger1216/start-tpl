import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/task-close/report-templates")({
	component: () => <ModulePlaceholder title="填报模板" />,
});
