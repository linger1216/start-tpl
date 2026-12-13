import { type ReactNode, useState } from "react";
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
	// 演示外链可带 `sidebar=collapsed`,首屏直接收起。
	const [collapsed, setCollapsed] = useState(
		() => new URLSearchParams(window.location.search).get("sidebar") === "collapsed",
	);
	return (
		<div className="flex h-screen">
			<a href="#main-content" className="skip-link">
				跳到主要内容
			</a>
			<Sidebar collapsed={collapsed} onExpand={() => setCollapsed(false)} />
			<div className="relative flex min-w-0 flex-1 flex-col bg-background">
				<RouteProgress />
				<Topbar user={user} onToggle={() => setCollapsed((c) => !c)} />
				<OfflineIndicator />
				<main
					id="main-content"
					tabIndex={-1}
					className="relative flex min-h-0 flex-1 flex-col overflow-hidden px-6 pt-5 pb-8 focus:outline-none"
				>
					<PageTransition>{children}</PageTransition>
				</main>
			</div>
		</div>
	);
}
