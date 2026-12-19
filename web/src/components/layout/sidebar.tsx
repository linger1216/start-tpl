// Lucian UX/UI Prompt #417 · MIT License (c) 2026 Seokwoooo · https://lucianlabs.dev/uxui-prompt/#417
import { useQuery } from "@tanstack/react-query";
import { Link, useLocation } from "@tanstack/react-router";
import { ChevronRight, Layers } from "lucide-react";
import {
	type CSSProperties,
	type KeyboardEvent,
	useEffect,
	useId,
	useLayoutEffect,
	useMemo,
	useRef,
	useState,
} from "react";

import { useParaRaw } from "#/hooks/use-para-prefs";
import { taskClose } from "#/lib/api/task-close";
import { APP_SUBTITLE, APP_TITLE } from "#/lib/app-meta";
import { parseSidebarCollapseMode, SIDEBAR_MODE_CONFIG_KEY, type SidebarCollapseMode } from "#/lib/sidebar-mode";
import { cn } from "#/lib/utils";
import { collectNavGroupIds, findNavTrailIn, NAV_ICON_MAP, type NavNode, navNodeContains } from "./nav-config";
import { useNavNodes } from "./nav-data";
import { SidebarHeader } from "./sidebar-header";
import "./sidebar-u417.css";

/** 「我的任务」的菜单 path;徽标只挂它与它所在的分组 / 迷你图标上 */
const TASK_MENU_PATH = "/task-close";

/* ═══════════════════════════════════════════════════════════════════════════
   侧边栏 —— 只做导航(规格见 DESIGN.md §5.1)

   视觉逐项迁移自 Lucian UX/UI Prompt #417「可折叠侧边栏」:
    · 浮空圆角卡片,宽 224(展开)→ 64(迷你栏),右缘外圆形折叠按钮,弹性滑动高亮底板;
    · 多级分组下的底板:直接量当前激活项的 offsetTop 注入 `--py`,展开/收起分组
      (grid-template-rows 过渡)结束后再量一次终点;
    · 收起后的样子(60px≈迷你栏 / 整条隐藏)仍是**系统参数** `ui.sidebar.collapsed_mode`,
      读取见 `lib/sidebar-mode.ts`,设置入口在「系统设置 ▸ 参数管理」。

   分组展开仍用 `grid-template-rows: 0fr → 1fr`,收起时面板加 `inert`,
   免得键盘 Tab 钻进看不见的链接。

   顶部品牌标题区是独立组件 `layout/sidebar-header.tsx`(icon + 标题 + 副标题)。
   ═══════════════════════════════════════════════════════════════════════════ */

export function Sidebar({ collapsed, onToggle }: { collapsed: boolean; onToggle?: () => void }) {
	const { pathname } = useLocation();
	const mode = useSidebarCollapseMode();
	/** "收起了 且 收起形态是迷你栏"才渲染图标栏;hidden 模式下收起就是整条宽度归零 */
	const rail = collapsed && mode === "rail";
	const hidden = collapsed && mode === "hidden";

	const nodes = useNavNodes();

	// 任务闭环红点:待办动作数 + 未读任务通知,30 秒刷新一次。
	const badgeQuery = useQuery({
		...taskClose.menuBadge.queryOptions(),
		refetchInterval: 30_000,
	});
	const taskBadge = badgeQuery.data?.count ?? 0;

	// 当前路径命中的分组链 —— 决定初始展开哪些分支
	const trail = useMemo(() => findNavTrailIn(nodes, pathname), [nodes, pathname]);
	const trailIds = useMemo(() => trail.map((n) => n.path ?? n.name), [trail]);
	/**
	 * **唯一被选中的菜单路径** —— 命中链末端那一条(`findNavTrailIn` 已按 `path` 最长挑过)。
	 *
	 * 叶子高亮必须拿它做 `===` 比较,不能各自 `startsWith(path + "/")`:
	 * `/task-close` 是 `/task-close/workflows` 的前缀,那样会让父级菜单跟着一起亮
	 * (实测:停在「流程模板」时「我的任务」也高亮)。不在菜单里的路径(如任务详情)会命中最近的
	 * 祖先菜单,所以仍然只亮一项。
	 */
	const activePath = trail.at(-1)?.path ?? null;

	// 默认折叠:只展开当前路径所在分支。
	const [collapsedIds, setCollapsedIds] = useState<Set<string>>(
		() => new Set(collectNavGroupIds(nodes).filter((id) => !trailIds.includes(id))),
	);

	// 客户端跳转后自动展开新分支;不强制收起用户手动展开过的分组
	useEffect(() => {
		if (trailIds.length === 0) return;
		setCollapsedIds((prev) => {
			if (trailIds.every((id) => !prev.has(id))) return prev;
			const next = new Set(prev);
			for (const id of trailIds) next.delete(id);
			return next;
		});
	}, [trailIds]);

	/** 切换一个分组的折叠态。useState setter 是稳定的,直接传引用让 NavItem 不必再 memo。 */
	function toggleCollapsedId(id: string) {
		setCollapsedIds((prev) => {
			const next = new Set(prev);
			if (next.has(id)) next.delete(id);
			else next.add(id);
			return next;
		});
	}

	const navRef = useRef<HTMLElement>(null);
	const panelId = useId();
	const [pill, setPill] = useState({ top: 0, shown: false, ready: false });

	// 滑动高亮底板:量当前激活项的位置;分组展开/收起过渡结束后再量一次终点
	useLayoutEffect(() => {
		const nav = navRef.current;
		if (!nav) return;
		const measurePill = () => {
			const el = nav.querySelector<HTMLElement>('[data-nav-active="true"]');
			if (!el) {
				setPill((prev) => (prev.shown ? { ...prev, shown: false } : prev));
				return;
			}
			const top = el.offsetTop;
			setPill((prev) => (prev.top === top && prev.shown ? prev : { ...prev, top, shown: true }));
		};
		measurePill();
		nav.addEventListener("transitionend", measurePill);
		return () => nav.removeEventListener("transitionend", measurePill);
	});

	// 首帧落位后再启用过渡,避免初次渲染时底板从 0 滑到激活项
	useEffect(() => {
		if (pill.shown && !pill.ready) setPill((prev) => ({ ...prev, ready: true }));
	}, [pill.shown, pill.ready]);

	// ↑/↓ 在可见菜单项之间移动焦点(原组件行为)
	function handleNavKeyDown(event: KeyboardEvent<HTMLElement>) {
		if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
		const nav = navRef.current;
		if (!nav) return;
		const items = Array.from(nav.querySelectorAll<HTMLElement>('[data-nav-item="true"]')).filter(
			(el) => !el.closest("[inert]"),
		);
		const index = items.indexOf(document.activeElement as HTMLElement);
		if (index < 0) return;
		const next = items[event.key === "ArrowDown" ? index + 1 : index - 1];
		if (!next) return;
		event.preventDefault();
		next.focus();
	}

	return (
		<aside
			id={panelId}
			aria-label="侧边栏"
			className={cn(
				"u417 relative z-30 sticky top-0 flex h-screen shrink-0 flex-col p-2",
				rail && "is-rail",
				hidden && "is-hidden",
			)}
		>
			<div className="u417-sb">
				{/* 品牌标题区:独立组件(见文件头)。收起成迷你栏时文字淡出 */}
				<SidebarHeader title={APP_TITLE} subtitle={APP_SUBTITLE} />

				<nav ref={navRef} aria-label="导航" className="u417-nav" onKeyDown={handleNavKeyDown}>
					<span
						aria-hidden
						className={cn("u417-pl", pill.ready && "is-ready")}
						style={{ "--py": `${pill.top}px`, opacity: pill.shown ? 1 : 0 } as CSSProperties}
					/>
					{rail
						? nodes.map((node) => (
								<RailItem
									key={node.name}
									node={node}
									pathname={pathname}
									activePath={activePath}
									taskBadge={taskBadge}
								/>
							))
						: nodes.map((node) => (
								<NavItem
									key={node.name}
									node={node}
									pathname={pathname}
									activePath={activePath}
									collapsedIds={collapsedIds}
									onToggle={toggleCollapsedId}
									taskBadge={taskBadge}
								/>
							))}
				</nav>

				{onToggle ? (
					<button
						type="button"
						className="u417-tg"
						aria-expanded={!rail}
						aria-controls={panelId}
						aria-label={rail ? "展开侧边栏" : "折叠侧边栏"}
						onClick={onToggle}
					>
						<svg viewBox="0 0 12 12" aria-hidden="true">
							<path d="M7.5 2.5 4 6l3.5 3.5" />
						</svg>
					</button>
				) : null}
			</div>
		</aside>
	);
}

/**
 * 收起后的样子 —— 读系统参数 `ui.sidebar.collapsed_mode`(取值域见 `lib/sidebar-mode.ts`)。
 */
function useSidebarCollapseMode(): SidebarCollapseMode {
	return parseSidebarCollapseMode(useParaRaw(SIDEBAR_MODE_CONFIG_KEY));
}

function badgeText(count: number): string {
	return count > 99 ? "99+" : String(count);
}

function NavItem({
	node,
	pathname,
	activePath,
	collapsedIds,
	onToggle,
	taskBadge,
}: {
	node: NavNode;
	pathname: string;
	/** 本页唯一被选中的菜单路径(见 `Sidebar` 顶部说明) */
	activePath: string | null;
	collapsedIds: ReadonlySet<string>;
	onToggle: (id: string) => void;
	/** 任务待办数(待办动作数 + 未读任务通知)—— 只画在「我的任务」与其分组 */
	taskBadge: number;
}) {
	const Icon = NAV_ICON_MAP[node.icon] ?? Layers;
	const hasChildren = !!node.children?.length;
	// 折叠态的稳定 key:有 path 用 path,纯分组(没 path)用 name —— 同一棵树内都唯一
	const nodeId = node.path ?? node.name;

	// 纯文字分组(无 path 无 children):用一段小标题作区段头,inline 就够
	if (!node.path && !hasChildren) {
		return (
			<div className="flex items-center gap-2 px-3 pt-3 pb-1.5">
				<span className="text-xs font-semibold tracking-wider text-muted-foreground uppercase">{node.name}</span>
				<span className="h-px flex-1 bg-linear-to-r from-border to-transparent" />
			</div>
		);
	}

	if (hasChildren) {
		// 父级按钮"自身被选中"= 路径精确命中(子页 /settings/users 不算)
		const selfSelected = pathname === node.path;
		const open = !collapsedIds.has(nodeId);
		// 分组折叠后子项不可见,把选中高亮收回到父级按钮,底板跟着父级位置走。
		const collapsedActive = !open && navNodeContains(node, pathname);
		// 分组级徽标:子树里有「我的任务」时把提示上提一层 —— 用户可以先看见再展开
		const groupBadge = (node.children ?? []).some((child) => child.path === TASK_MENU_PATH) ? taskBadge : 0;

		return (
			<div>
				<button
					type="button"
					onClick={() => onToggle(nodeId)}
					aria-expanded={open}
					data-nav-item="true"
					data-nav-active={selfSelected || collapsedActive ? "true" : undefined}
					className="u417-it"
				>
					<Icon className="u417-ico" />
					<span className="u417-lb">{node.name}</span>
					{groupBadge > 0 ? (
						<span key={groupBadge} className="u417-bd">
							{badgeText(groupBadge)}
						</span>
					) : null}
					<ChevronRight aria-hidden className={cn("u417-chev", open && "is-open")} />
				</button>

				<NavPanel
					node={node}
					pathname={pathname}
					activePath={activePath}
					open={open}
					collapsedIds={collapsedIds}
					onToggle={onToggle}
					taskBadge={taskBadge}
				/>
			</div>
		);
	}

	// 叶子:只认「本页唯一被选中的路径」,不各自做前缀匹配(否则父级 `/task-close` 会跟 `/task-close/workflows` 一起亮)
	const active = !!node.path && node.path === activePath;
	const badge = node.path === TASK_MENU_PATH ? taskBadge : 0;
	return (
		<Link
			to={node.path ?? "#"}
			title={node.name}
			aria-current={active ? "page" : undefined}
			data-nav-item="true"
			data-nav-active={active ? "true" : undefined}
			className="u417-it"
		>
			<Icon className="u417-ico" />
			<span className="u417-lb">{node.name}</span>
			{badge > 0 ? (
				<span key={badge} className="u417-bd">
					{badgeText(badge)}
				</span>
			) : null}
		</Link>
	);
}

/**
 * 展开面板 —— 层级只靠**缩进**(一层 `pl-3`),不画引导线。
 *
 * 收起时必须给面板加 `inert`:内容仍在 DOM 里,不然键盘 Tab 会钻进看不见的链接。
 */
function NavPanel({
	node,
	pathname,
	activePath,
	open,
	collapsedIds,
	onToggle,
	taskBadge,
}: {
	node: NavNode;
	pathname: string;
	activePath: string | null;
	open: boolean;
	collapsedIds: ReadonlySet<string>;
	onToggle: (id: string) => void;
	/** 与 NavItem 的徽标同源(透传给子项) */
	taskBadge: number;
}) {
	const children = node.children ?? [];

	return (
		<div inert={!open} className={cn("collapse-grid", open && "is-open")}>
			<div>
				<div className="ml-2 flex flex-col pl-3">
					{children.map((child) => (
						<NavItem
							key={child.name}
							node={child}
							pathname={pathname}
							activePath={activePath}
							collapsedIds={collapsedIds}
							onToggle={onToggle}
							taskBadge={taskBadge}
						/>
					))}
				</div>
			</div>
		</div>
	);
}

/* ── 折叠态:迷你图标栏 ──────────────────────────────────────────────
   只列一级菜单:仍能看到全部分区并一步跳过去;含当前页的那一项高亮。
   名字用**原生 title**:自绘浮层会被侧边栏内容区裁掉。 */

function RailItem({
	node,
	pathname,
	activePath,
	taskBadge,
}: {
	node: NavNode;
	pathname: string;
	activePath: string | null;
	/** 与展开态同源:子树里有「我的任务」时,迷你图标也点一下 */
	taskBadge: number;
}) {
	const Icon = NAV_ICON_MAP[node.icon] ?? Layers;
	const own = !!node.path && node.path === activePath;
	/** 含当前页的分组也要高亮 —— 否则停在子页(/settings/users)时整条栏没有一个亮点 */
	const active = own || navNodeContains(node, pathname);
	// 分组自身没有 path:点它就去第一个有 path 的子项(纯分组菜单才有这一档)
	const target = node.path ?? node.children?.find((child) => child.path)?.path ?? "#";
	const badge = navNodeContains(node, TASK_MENU_PATH) ? taskBadge : 0;

	return (
		<Link
			to={target}
			title={node.name}
			aria-label={node.name}
			aria-current={own ? "page" : undefined}
			data-nav-item="true"
			data-nav-active={active ? "true" : undefined}
			className="u417-it"
		>
			<Icon className="u417-ico" />
			{badge > 0 ? (
				<span key={badge} className="u417-bd">
					{badgeText(badge)}
				</span>
			) : null}
		</Link>
	);
}
