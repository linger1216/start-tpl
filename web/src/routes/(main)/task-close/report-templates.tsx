import { createFileRoute } from "@tanstack/react-router";
import { TaskReportTemplatesPage } from "#/components/modules/task-close/task-report-templates-page";

export const Route = createFileRoute("/(main)/task-close/report-templates")({
	component: TaskReportTemplatesPage,
});
