import { createFileRoute } from "@tanstack/react-router";

import { ImportParsePage } from "#/components/modules/import-parse/page";

export const Route = createFileRoute("/(main)/demo/import-parse")({
	component: ImportParsePage,
});
