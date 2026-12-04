import { createFileRoute } from "@tanstack/react-router";
import { TaskWorkflowsPage } from "#/components/modules/task-close/task-workflows-page";

export const Route = createFileRoute("/(main)/task-close/workflows")({
	component: TaskWorkflowsPage,
});
