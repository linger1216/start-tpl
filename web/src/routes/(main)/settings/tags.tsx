import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/tags")({
	component: () => <ModulePlaceholder title="标签管理" />,
});
