import { createFileRoute } from "@tanstack/react-router";
import { TaskListPage } from "#/components/modules/task-close/task-list-page";

export const Route = createFileRoute("/(main)/task-close/")({
	component: TaskListPage,
});
