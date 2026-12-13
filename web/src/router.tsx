import { QueryCache, QueryClient } from "@tanstack/react-query";
import { createRouter } from "@tanstack/react-router";
import { ApiError } from "./lib/api/client";
import { toastQueryError } from "./lib/api/error";
import { routeTree } from "./routeTree.gen";

const queryClient = new QueryClient({
	// 查询失败必须有反馈:不少页面把未取到的数据渲染成 0 / 空列表,
	// 不弹出来用户会以为真的没有数据。
	queryCache: new QueryCache({ onError: toastQueryError }),
	defaultOptions: {
		queries: {
			// 4xx 是「这个 id 不存在/没权限」,重试只会让详情弹窗干等十几秒才报错。
			retry: (failureCount, error) => !(error instanceof ApiError && error.status < 500) && failureCount < 2,
		},
	},
});

/** SPA 路由实例;main.tsx 通过 RouterProvider 挂载。 */
export function getRouter() {
	return createRouter({
		routeTree,
		context: { queryClient },
		scrollRestoration: true,
		defaultPreload: "intent",
		defaultPreloadStaleTime: 0,
	});
}

declare module "@tanstack/react-router" {
	interface Register {
		router: ReturnType<typeof getRouter>;
	}
}
