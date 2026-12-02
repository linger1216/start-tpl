import { createFileRoute } from "@tanstack/react-router";
import { SettingsDepartmentsPage } from "#/components/modules/settings/departments/page";

export const Route = createFileRoute("/(main)/settings/departments")({
	component: SettingsDepartmentsPage,
});
