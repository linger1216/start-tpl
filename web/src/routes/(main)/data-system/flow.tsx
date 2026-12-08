import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataFlowPage } from "#/components/modules/data-system/flow-page";

/** `?subjectType=person` 只看写出这类档案的链路。 */
export const Route = createFileRoute("/(main)/data-system/flow")({
	validateSearch: z.object({ subjectType: z.string().optional() }),
	component: FlowRoute,
});

function FlowRoute() {
	const { subjectType } = Route.useSearch();
	return <DataFlowPage subjectType={subjectType} />;
}
