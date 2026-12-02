import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/dictionary")({
	component: () => <ModulePlaceholder title="字典管理" />,
});
