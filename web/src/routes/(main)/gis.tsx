import { createFileRoute } from "@tanstack/react-router";

import { GisPage } from "#/components/modules/gis/page";

export const Route = createFileRoute("/(main)/gis")({
	component: GisPage,
});
