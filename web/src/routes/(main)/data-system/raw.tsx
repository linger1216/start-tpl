import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataRawPage } from "#/components/modules/data-system/raw-page";

/** `?source=<id>` 直接切到该数据源的页签。 */
export const Route = createFileRoute("/(main)/data-system/raw")({
	validateSearch: z.object({ source: z.string().optional() }),
	component: RawRoute,
});

function RawRoute() {
	const { source } = Route.useSearch();
	return <DataRawPage initialSourceId={source} />;
}
