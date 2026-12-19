import { type ReactNode, useEffect, useState } from "react";
import { OfflineIndicator } from "./offline-indicator";
import { PageTransition } from "./page-transition";
import { RouteProgress } from "./route-progress";
import { Sidebar } from "./sidebar";
import { type SessionUser, Topbar } from "./topbar";

/**
 * 主布局外壳：左侧栏 + 顶栏 + 路由进度 + 切换动画。
 *
 * `collapsed` 只管「收没收起」;**收起之后长什么样**由系统参数
 * `ui.sidebar.collapsed_mode` 决定(窄菜单 / 完全隐藏,设置入口在「系统设置 ▸ 参数管理」)——
 * 所以这里不需要知道模式,`Sidebar` 自己读(见 `lib/sidebar-mode.ts`)。
 */
export function SidebarProvider({ user, children }: { user: SessionUser; children: ReactNode }) {
	// 演示外链可带 `sidebar=collapsed`,首屏直接收起;窄屏(<1024,约 1440@200%)默认收起。
	const [collapsed, setCollapsed] = useState(
		() =>
			new URLSearchParams(window.location.search).get("sidebar") === "collapsed" ||
			window.matchMedia("(max-width: 1023px)").matches,
	);

	// 只在跨断点时跟随,不覆盖用户在窄屏里手动展开的选择。
	useEffect(() => {
		const query = window.matchMedia("(max-width: 1023px)");
		const syncCollapsed = (event: MediaQueryListEvent) => setCollapsed(event.matches);
		query.addEventListener("change", syncCollapsed);
		return () => query.removeEventListener("change", syncCollapsed);
	}, []);
	return (
		<div className="flex h-screen">
			<a href="#main-content" className="skip-link">
				跳到主要内容
			</a>
			<Sidebar collapsed={collapsed} onToggle={() => setCollapsed((c) => !c)} />
			<div className="u417-main">
				<div className="u417-panel">
					<RouteProgress />
					<Topbar user={user} onToggle={() => setCollapsed((c) => !c)} />
					<OfflineIndicator />
					<main
						id="main-content"
						tabIndex={-1}
						className="relative flex min-h-0 flex-1 flex-col overflow-hidden px-5 pt-2 pb-5 focus:outline-none"
					>
						<PageTransition>{children}</PageTransition>
					</main>
				</div>
			</div>
		</div>
	);
}
