import { createFileRoute } from "@tanstack/react-router";
import { DataOperatorsPage } from "#/components/modules/data-system/operators-page";

export const Route = createFileRoute("/(main)/data-system/operators")({
	component: DataOperatorsPage,
});
