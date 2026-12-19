import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { cn } from "#/lib/utils";

/**
 * 后台外壳的**品牌标题区** —— 一个品牌方牌 + 标题 + 副标题,不加装饰线。
 *
 * 刻意**不放进侧边栏组件**:标题区和菜单是两件事 ——
 *  · 菜单关心的是「有哪些页面、我在哪一页」,数据来自 `sys_menu`;
 *  · 标题区关心的是「这是哪个系统」,数据来自项目配置。
 * 一个派生项目换系统名,不该动菜单逻辑;反过来,菜单改造(拖拽排序 / 多级分组)也不该碰这个文件。
 * 所以它只收 props,不认识 `NavNode`,也不 import 任何菜单模块。
 *
 * 样式类(`u417-*`)来自 `sidebar-u417.css`(Lucian #417 侧边栏迁移):
 * 迷你图标栏态由祖先 `.u417.is-rail` 控制文字淡出(`u417-lb`),同一个 DOM 两态,
 * 名字走**原生 `title` / `aria-label`**:侧边栏是裁切滚动的,自绘浮层必被裁掉。
 *
 * 用法:
 * ```tsx
 * <SidebarHeader title="管理后台" subtitle="内部管理后台" />
 * <SidebarHeader icon={<ShieldCheck />} title="风控台" subtitle="生产环境" />
 * ```
 */
export function SidebarHeader({
	/** 默认用标题首字;换品牌图标直接传 lucide 组件 */
	icon,
	title,
	subtitle,
	/** 点击回到的路径;传 `null` 则不渲染成链接 */
	to = "/",
	className,
}: {
	icon?: ReactNode;
	title: string;
	subtitle?: string;
	to?: string | null;
	className?: string;
}) {
	const name = subtitle ? `${title} · ${subtitle}` : title;
	const body = (
		<>
			<span className="u417-mk" aria-hidden="true">
				{icon ?? title.slice(0, 1)}
			</span>
			<span className="u417-lb min-w-0 flex-1">
				<span className="u417-name">{title}</span>
				{subtitle ? <span className="u417-sub">{subtitle}</span> : null}
			</span>
		</>
	);

	return (
		<div className={cn("u417-hd", className)} data-slot="sidebar-header">
			{to ? (
				<Link to={to} title={name} aria-label={name} className="u417-hd-link">
					{body}
				</Link>
			) : (
				<span className="u417-hd-link">{body}</span>
			)}
		</div>
	);
}
