import { createFileRoute } from "@tanstack/react-router";
import { GlobalEyeVideoPage } from "#/components/modules/global-eye/page";

export const Route = createFileRoute("/(main)/global-eye")({
	component: GlobalEyeVideoPage,
});
