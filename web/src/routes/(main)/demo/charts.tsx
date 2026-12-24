import { createFileRoute } from "@tanstack/react-router";

import { ChartsDemoPage } from "#/components/modules/demo/charts/page";

export const Route = createFileRoute("/(main)/demo/charts")({
	component: ChartsDemoPage,
});
