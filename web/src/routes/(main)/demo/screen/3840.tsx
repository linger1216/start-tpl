import { createFileRoute } from "@tanstack/react-router";

import { ScreenDemoPage } from "#/components/modules/demo/screen/page";

export const Route = createFileRoute("/(main)/demo/screen/3840")({
	component: () => <ScreenDemoPage variant="3840" />,
});
