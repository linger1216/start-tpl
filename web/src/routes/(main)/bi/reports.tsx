import { createFileRoute, Outlet, useRouterState } from "@tanstack/react-router";
import { BiReportsPage } from "#/components/modules/bi/reports/page";

export const Route = createFileRoute("/(main)/bi/reports")({
	component: BiReportsRoute,
});

/** `reports.$reportId` 是子路由:列表页只在 `/bi/reports` 渲染,子路由交给 Outlet。 */
function BiReportsRoute() {
	const pathname = useRouterState({ select: (state) => state.location.pathname });
	const isListRoute = pathname === "/bi/reports" || pathname === "/bi/reports/";
	return isListRoute ? <BiReportsPage /> : <Outlet />;
}
