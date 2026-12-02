import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/task-close/workflows")({
	component: () => <ModulePlaceholder title="流程模板" />,
});
