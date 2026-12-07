import { createFileRoute } from "@tanstack/react-router";
import { DataFlowPage } from "#/components/modules/data-system/flow-page";

export const Route = createFileRoute("/(main)/data-system/flow")({
	component: DataFlowPage,
});
