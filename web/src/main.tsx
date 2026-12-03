import { QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { installAccessTokenFromUrl } from "#/lib/access-token";
import { getRouter } from "./router";
import "./styles.css";

installAccessTokenFromUrl();
const router = getRouter();

// 任意接口 401 → 回登录页(登录页本身不触发)。
window.addEventListener("api:unauthorized", () => {
	if (window.location.pathname === "/login") return;
	const url = new URL(window.location.href);
	url.searchParams.delete("token");
	url.searchParams.delete("user");
	window.location.assign(`/login?redirect=${encodeURIComponent(url.pathname + url.search)}`);
});

const root = document.getElementById("root");
if (!root) throw new Error("缺少 #root 挂载点");

createRoot(root).render(
	<StrictMode>
		<QueryClientProvider client={router.options.context.queryClient}>
			<RouterProvider router={router} />
		</QueryClientProvider>
	</StrictMode>,
);
