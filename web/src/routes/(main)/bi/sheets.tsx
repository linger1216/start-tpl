import { createFileRoute, Outlet, useRouterState } from "@tanstack/react-router";
import { BiSheetsPage } from "#/components/modules/bi/sheets/page";

export const Route = createFileRoute("/(main)/bi/sheets")({
	component: BiSheetsRoute,
});

/** `sheets.$sheetId` 是子路由:列表页只在 `/bi/sheets` 渲染,子路由交给 Outlet。 */
function BiSheetsRoute() {
	const pathname = useRouterState({ select: (state) => state.location.pathname });
	const isListRoute = pathname === "/bi/sheets" || pathname === "/bi/sheets/";
	return isListRoute ? <BiSheetsPage /> : <Outlet />;
}
