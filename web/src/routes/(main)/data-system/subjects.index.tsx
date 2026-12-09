import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { DataSubjectsPage } from "#/components/modules/data-system/subjects-page";

/** `?open=<id>` 打开档案;`?subjectType=` 预筛清单;`?createType=` 打开新建并预填主体类型。 */
export const Route = createFileRoute("/(main)/data-system/subjects/")({
	validateSearch: z.object({
		open: z.string().optional(),
		subjectType: z.string().optional(),
		createType: z.string().optional(),
	}),
	component: SubjectsRoute,
});

function SubjectsRoute() {
	const { open, subjectType, createType } = Route.useSearch();
	return <DataSubjectsPage openId={open} subjectType={subjectType} createType={createType} />;
}
