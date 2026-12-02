import type { QueryClient } from "@tanstack/react-query";
import type { ErrorComponentProps } from "@tanstack/react-router";
import { createRootRouteWithContext, Link, Outlet } from "@tanstack/react-router";
import { EmptyState } from "#/components/layout/empty-state";
import { buttonVariants } from "#/components/ui/button";
import { Toaster } from "#/components/ui/sonner";

interface MyRouterContext {
	queryClient: QueryClient;
}

export const Route = createRootRouteWithContext<MyRouterContext>()({
	component: RootComponent,
	notFoundComponent: NotFound,
	errorComponent: RootError,
});

function RootComponent() {
	return (
		<>
			<Outlet />
			<Toaster />
		</>
	);
}

function NotFound() {
	return (
		<div className="grid min-h-screen place-items-center bg-background p-6">
			<EmptyState
				title="页面不存在"
				description="链接可能已失效,或者这条记录已经被删除。"
				actions={
					<Link to="/" className={buttonVariants({ variant: "outline" })}>
						回到首页
					</Link>
				}
			/>
		</div>
	);
}

function RootError({ error }: ErrorComponentProps) {
	return (
		<div className="grid min-h-screen place-items-center bg-background p-6">
			<EmptyState
				title="页面出错了"
				description={error instanceof Error && error.message ? error.message : "请刷新重试;如果一直失败,请联系管理员。"}
				actions={
					<button
						type="button"
						className={buttonVariants({ variant: "outline" })}
						onClick={() => window.location.reload()}
					>
						刷新页面
					</button>
				}
			/>
		</div>
	);
}
