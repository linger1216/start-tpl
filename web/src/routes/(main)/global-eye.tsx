import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/global-eye")({
	component: () => <ModulePlaceholder title="全球眼" />,
});
