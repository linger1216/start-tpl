import { createFileRoute } from "@tanstack/react-router";
import { SubjectDetailPage } from "#/components/modules/data-system/subject-detail-page";

/** 档案详情是独立页面:清单只看清单,数据集中在详情里按来源分 Tab。 */
export const Route = createFileRoute("/(main)/data-system/subjects/$id")({
	component: SubjectDetailRoute,
});

function SubjectDetailRoute() {
	const { id } = Route.useParams();
	return <SubjectDetailPage id={id} />;
}
