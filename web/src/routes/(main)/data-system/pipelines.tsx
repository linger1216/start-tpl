import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataPipelinesPage } from "#/components/modules/data-system/pipelines-page";

/** `?open=<id>` 打开详情;`?create=<sourceId>` 打开新建并预填数据源(数据流程页断点用)。 */
export const Route = createFileRoute("/(main)/data-system/pipelines")({
	validateSearch: z.object({ open: z.string().optional(), create: z.string().optional() }),
	component: PipelinesRoute,
});

function PipelinesRoute() {
	const { open, create } = Route.useSearch();
	return <DataPipelinesPage openId={open} createId={create} />;
}
