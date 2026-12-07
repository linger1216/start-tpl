import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataPipelinesPage } from "#/components/modules/data-system/pipelines-page";

/** `?open=<id>` 直接从别处打开某条详情(数据流程页的节点跳转用)。 */
export const Route = createFileRoute("/(main)/data-system/pipelines")({
	validateSearch: z.object({ open: z.string().optional() }),
	component: PipelinesRoute,
});

function PipelinesRoute() {
	const { open } = Route.useSearch();
	return <DataPipelinesPage openId={open} />;
}
