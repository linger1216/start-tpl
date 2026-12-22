import { createFileRoute } from "@tanstack/react-router";
import { BiSharesPage } from "#/components/modules/bi/shares/page";

export const Route = createFileRoute("/(main)/bi/shares")({
	component: BiSharesPage,
});
