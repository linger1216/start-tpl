import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataMappingsPage } from "#/components/modules/data-system/mappings-page";

/** `?open=<id>` 打开详情;`?create=<pipelineId>` 打开新建并预填治理(数据流程页断点用)。 */
export const Route = createFileRoute("/(main)/data-system/mappings")({
	validateSearch: z.object({ open: z.string().optional(), create: z.string().optional() }),
	component: MappingsRoute,
});

function MappingsRoute() {
	const { open, create } = Route.useSearch();
	return <DataMappingsPage openId={open} createId={create} />;
}
