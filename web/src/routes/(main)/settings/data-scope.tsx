import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/data-scope")({
	component: () => <ModulePlaceholder title="数据权限" />,
});
