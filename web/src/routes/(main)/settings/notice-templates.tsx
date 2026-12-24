import { createFileRoute } from "@tanstack/react-router";

import { NoticeTemplatesPage } from "#/components/modules/settings/notice-templates/page";

export const Route = createFileRoute("/(main)/settings/notice-templates")({
	component: NoticeTemplatesPage,
});
