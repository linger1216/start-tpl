import { createFileRoute } from "@tanstack/react-router";
import { QualityPage } from "#/components/modules/quality/page";

export const Route = createFileRoute("/(main)/quality")({
	component: QualityPage,
});
