import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataMappingsPage } from "#/components/modules/data-system/mappings-page";

/** `?open=<id>` 直接从别处打开某条详情(数据流程页的节点跳转用)。 */
export const Route = createFileRoute("/(main)/data-system/mappings")({
	validateSearch: z.object({ open: z.string().optional() }),
	component: MappingsRoute,
});

function MappingsRoute() {
	const { open } = Route.useSearch();
	return <DataMappingsPage openId={open} />;
}
