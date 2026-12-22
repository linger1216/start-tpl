import { createFileRoute } from "@tanstack/react-router";
import { BiOverviewPage } from "#/components/modules/bi/overview-page";

export const Route = createFileRoute("/(main)/bi/")({
	component: BiOverviewPage,
});
