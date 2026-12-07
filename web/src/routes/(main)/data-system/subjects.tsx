import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataSubjectsPage } from "#/components/modules/data-system/subjects-page";

/** `?open=<id>` 直接打开某条档案;`?subjectType=` 先按类型预筛清单。 */
export const Route = createFileRoute("/(main)/data-system/subjects")({
	validateSearch: z.object({ open: z.string().optional(), subjectType: z.string().optional() }),
	component: SubjectsRoute,
});

function SubjectsRoute() {
	const { open, subjectType } = Route.useSearch();
	return <DataSubjectsPage openId={open} subjectType={subjectType} />;
}
