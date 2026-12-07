import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataSourcesPage } from "#/components/modules/data-system/sources-page";

/** `?open=<id>` 直接从别处打开某条详情(数据流程页的节点跳转用)。 */
export const Route = createFileRoute("/(main)/data-system/sources")({
	validateSearch: z.object({ open: z.string().optional() }),
	component: SourcesRoute,
});

function SourcesRoute() {
	const { open } = Route.useSearch();
	return <DataSourcesPage openId={open} />;
}
