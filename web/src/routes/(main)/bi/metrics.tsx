import { createFileRoute } from "@tanstack/react-router";
import { BiMetricsPage } from "#/components/modules/bi/metrics/page";

export const Route = createFileRoute("/(main)/bi/metrics")({
	component: BiMetricsPage,
});
