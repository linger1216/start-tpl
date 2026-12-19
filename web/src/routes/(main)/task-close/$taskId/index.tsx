import { createFileRoute } from "@tanstack/react-router";
import { TaskDetailPage } from "#/components/modules/task-close/task-detail-page";

export const Route = createFileRoute("/(main)/task-close/$taskId/")({
	component: TaskCloseDetailRoute,
});

function TaskCloseDetailRoute() {
	const { taskId } = Route.useParams();
	return <TaskDetailPage key={taskId} taskId={taskId} />;
}
