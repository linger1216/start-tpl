import { QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { getRouter } from "./router";
import "./styles.css";

const router = getRouter();

// 任意接口 401 → 回登录页(登录页本身不触发)。
window.addEventListener("api:unauthorized", () => {
	if (window.location.pathname === "/login") return;
	const redirect = `${window.location.pathname}${window.location.search}`;
	window.location.assign(`/login?redirect=${encodeURIComponent(redirect)}`);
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
