import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/data-plugins")({
	component: () => <ModulePlaceholder title="值域插件" />,
});
