import { createFileRoute } from "@tanstack/react-router";
import { BiFiltersPage } from "#/components/modules/bi/filters/page";

export const Route = createFileRoute("/(main)/bi/filters")({
	component: BiFiltersPage,
});
