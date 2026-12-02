import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/notices")({
	component: () => <ModulePlaceholder title="我的通知" />,
});
