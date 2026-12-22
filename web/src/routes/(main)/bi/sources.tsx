import { createFileRoute } from "@tanstack/react-router";
import { BiSourcesPage } from "#/components/modules/bi/sources/page";

export const Route = createFileRoute("/(main)/bi/sources")({
	component: BiSourcesPage,
});
