import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/parameters")({
	component: () => <ModulePlaceholder title="参数管理" />,
});
