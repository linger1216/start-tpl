import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/task-close/")({
	component: () => <ModulePlaceholder title="任务闭环" />,
});
