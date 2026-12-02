import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/logs")({
	component: () => <ModulePlaceholder title="审计日志" />,
});
