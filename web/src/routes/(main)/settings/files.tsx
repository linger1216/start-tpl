import { createFileRoute } from "@tanstack/react-router";
import { ModulePlaceholder } from "#/components/layout/module-placeholder";

export const Route = createFileRoute("/(main)/settings/files")({
	component: () => <ModulePlaceholder title="文件管理" />,
});
