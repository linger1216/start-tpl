import { createFileRoute } from "@tanstack/react-router";
import { NoticePage } from "#/components/modules/notice/notice-page";

export const Route = createFileRoute("/(main)/notices")({
	component: NoticePage,
});
