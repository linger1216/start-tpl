import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/scheduler")({
	component: () => <ModulePlaceholder title="调度管理" />,
});
