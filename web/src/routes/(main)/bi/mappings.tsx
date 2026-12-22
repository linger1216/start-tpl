import { createFileRoute } from "@tanstack/react-router";
import { BiGroupMappingsPage } from "#/components/modules/bi/mappings/page";

export const Route = createFileRoute("/(main)/bi/mappings")({
	component: BiGroupMappingsPage,
});
