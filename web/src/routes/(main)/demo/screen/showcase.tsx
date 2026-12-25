import { createFileRoute } from "@tanstack/react-router";

import { ScreenShowcasePage } from "#/components/modules/demo/screen/showcase/showcase";

export const Route = createFileRoute("/(main)/demo/screen/showcase")({
	component: ScreenShowcasePage,
});
