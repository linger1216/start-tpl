import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/task-close/$taskId/")({
	component: () => <ModulePlaceholder title="任务详情" />,
});
