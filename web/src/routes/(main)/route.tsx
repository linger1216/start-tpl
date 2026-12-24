import type { QueryClient } from "@tanstack/react-query";
import type { ErrorComponentProps } from "@tanstack/react-router";
import { createFileRoute, Link, notFound, Outlet, redirect, useLocation } from "@tanstack/react-router";
import { TriangleAlert } from "lucide-react";
import { useEffect } from "react";

import { EmptyState } from "#/components/layout/empty-state";
import { findNavTrailIn } from "#/components/layout/nav-config";
import { useNavNodes } from "#/components/layout/nav-data";
import { SidebarProvider } from "#/components/layout/sidebar-provider";
import { buttonVariants } from "#/components/ui/button";
import { accessQueryOptions, sessionQueryOptions } from "#/lib/api/auth";
import { apiTables } from "#/lib/api/trpc-compat";
import { recordRecentVisit } from "#/lib/search-history";
import { SIDEBAR_MODE_CONFIG_KEY } from "#/lib/sidebar-mode";

export const Route = createFileRoute("/(main)")({
	beforeLoad: async ({ context, location }) => {
		const client = (context as { queryClient: QueryClient }).queryClient;
		const user = await client.ensureQueryData(sessionQueryOptions());
		if (!user) {
			throw redirect({ to: "/login", search: { redirect: location.href } });
		}
		const access = await client.ensureQueryData(accessQueryOptions(location.pathname));
		if (!access.allowed) {
			throw notFound({ data: { forbidden: true, pageName: access.pageName } });
		}
		return { user };
	},
	loader: async ({ context }) => {
		await Promise.all([
			context.queryClient.ensureQueryData(apiTables.menu.mine.queryOptions()),
			context.queryClient
				.ensureQueryData(apiTables.para.byKey.queryOptions({ key: SIDEBAR_MODE_CONFIG_KEY }))
				.catch(() => undefined),
		]);
	},
	errorComponent: MainErrorComponent,
	component: MainLayout,
});

function MainErrorComponent({ error, reset }: ErrorComponentProps) {
	return (
		<div className="flex min-h-screen items-center justify-center p-6">
			<EmptyState
				title="页面出错了"
				description={error instanceof Error && error.message ? error.message : "页面加载时发生了未预期的错误。"}
				icon={<TriangleAlert className="size-6" />}
				actions={
					<>
						<button type="button" className={buttonVariants({ variant: "outline" })} onClick={() => reset()}>
							重试
						</button>
						<Link to="/" className={buttonVariants()}>
							返回工作台
						</Link>
					</>
				}
			/>
		</div>
	);
}

function MainLayout() {
	const { user } = Route.useRouteContext();
	const location = useLocation();
	const nodes = useNavNodes();
	useEffect(() => {
		const trail = findNavTrailIn(nodes, location.pathname);
		const label = trail.at(-1)?.name;
		if (label) recordRecentVisit(user.id, location.pathname, label);
	}, [location.pathname, nodes, user.id]);
	return (
		<SidebarProvider user={user}>
			<Outlet />
		</SidebarProvider>
	);
}
