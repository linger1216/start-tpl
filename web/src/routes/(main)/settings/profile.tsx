import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/profile")({
	component: () => <ModulePlaceholder title="个人资料" />,
});
