/**
 * 静态导航配置 —— 菜单的**兜底 + 种子来源** + 三个纯树工具。
 *
 * 运行时菜单以数据库 `sys_menu` 表为准(`nav-menu.ts` 的 `buildNavTree` 把平铺行拼成树,
 * 侧边栏 / 面包屑 / 模块概览都读它);本文件负责三件事:
 *  1. **兜底**:`sys_menu` 表为空(或还没返回)时,渲染这棵树 —— 配置表被清空不会白屏;
 *  2. **纯树工具**:`findNavTrailIn` / `findNavNodeIn` / `navNodeContains` / `collectNavGroupIds`
 *     都只吃传进来的树,不依赖任何全局状态(读取由 `nav-data.ts` 负责);
 *  3. **种子来源**:`pnpm db:seed:menus` 把这里逐节点写进 `sys_menu` 表(只补不覆盖)。
 *
 * 侧边栏(sidebar.tsx)、面包屑(topbar.tsx)与模块概览页(module-overview.tsx)
 * 都从「当前菜单树」派生,不要在别处再维护第二份菜单或路径中文名映射。
 *
 * ── 本模板的菜单结构 ────────────────────────────────────────────
 *  工作台     `/`                    系统入口页:上手自检清单 + 各展示页入口 + UI 原语示例
 *  我的通知   `/notices`             通知中心
 *  系统设置   `/settings`             系统管理页面
 *
 * 图标约定:值来自 `NAV_ICON_MAP`,键名是「小写 kebab-case」。
 * `NavIcon` 是 `keyof NAV_ICON_MAP`,写错图标名会在 `pnpm typecheck` 阶段失败;
 * `tests/icons.test.ts` 另有一条断言盯着「`NAV_NODES` 用到的图标必须都已登记」。
 * 菜单管理页(`/settings/menus`)的图标选择器能选全量 lucide 图标,但**只有登记在本表里的
 * 才会生效**(认不出来退回 `file-text`)—— 想让新图标可用,往 `NAV_ICON_MAP` 里加一行。
 */
import {
	BarChart3,
	Bell,
	Boxes,
	Cable,
	ClipboardList,
	Clock,
	Contact,
	Crosshair,
	Database,
	Files,
	FileText,
	FolderOpen,
	Gauge,
	GitMerge,
	KeyRound,
	LayoutDashboard,
	LayoutGrid,
	LayoutPanelTop,
	Library,
	ListChecks,
	Map as MapIcon,
	Menu as MenuIcon,
	MessageSquare,
	Palette,
	RefreshCw,
	Route,
	ScrollText,
	Settings,
	Share2,
	ShieldAlert,
	ShieldCheck,
	SlidersHorizontal,
	Sparkles,
	Table as TableIcon,
	Tags,
	Users,
	Video,
	Workflow,
} from "lucide-react";

/**
 * 菜单可用图标表:键为「小写 kebab-case」,与存库图标名约定一致。
 *
 * **不要给这个常量加 `Record<string, …>` 标注** —— 加了之后 `keyof typeof NAV_ICON_MAP`
 * 会退化成 `string`,`NavIcon` 就再也拦不住拼错的图标名(曾经真的漏过三个)。
 */
export const NAV_ICON_MAP = {
	// 模块级
	dashboard: Gauge,
	bell: Bell,
	clock: Clock,
	library: Library,
	sparkles: Sparkles,
	workflow: Workflow,
	"git-merge": GitMerge,
	"folder-open": FolderOpen,
	settings: Settings,
	boxes: Boxes,
	video: Video,
	// 组件展示
	"bar-chart-3": BarChart3,
	crosshair: Crosshair,
	"share-2": Share2,
	"layout-dashboard": LayoutDashboard,
	"clipboard-list": ClipboardList,
	table: TableIcon,
	"grid-3x3": LayoutGrid,
	"layout-panel-top": LayoutPanelTop,
	"message-square": MessageSquare,
	"list-checks": ListChecks,
	// 框架能力
	cable: Cable,
	"refresh-cw": RefreshCw,
	route: Route,
	database: Database,
	"key-round": KeyRound,
	"shield-alert": ShieldAlert,
	"shield-check": ShieldCheck,
	// 系统设置
	users: Users,
	contact: Contact,
	tags: Tags,
	menu: MenuIcon,
	"sliders-horizontal": SlidersHorizontal,
	palette: Palette,
	"scroll-text": ScrollText,
	map: MapIcon,
	// 兜底
	"file-text": FileText,
	files: Files,
};

export type NavIcon = keyof typeof NAV_ICON_MAP;

/**
 * 导航模块点缀色:每个一级模块固定一个低饱和色相,只用于图标/小面积色块。
 * 类名必须写成完整字面量,否则 Tailwind 扫不到。
 */
export type NavTone = { fg: string; soft: string; tile: string };

const NAV_TONE_BLUE: NavTone = {
	fg: "text-hue-blue-fg",
	soft: "bg-hue-blue-soft",
	tile: "bg-hue-blue-soft text-hue-blue-fg",
};
const NAV_TONE_ORANGE: NavTone = {
	fg: "text-hue-orange-fg",
	soft: "bg-hue-orange-soft",
	tile: "bg-hue-orange-soft text-hue-orange-fg",
};
const NAV_TONE_SKY: NavTone = {
	fg: "text-hue-sky-fg",
	soft: "bg-hue-sky-soft",
	tile: "bg-hue-sky-soft text-hue-sky-fg",
};
const NAV_TONE_VIOLET: NavTone = {
	fg: "text-hue-violet-fg",
	soft: "bg-hue-violet-soft",
	tile: "bg-hue-violet-soft text-hue-violet-fg",
};
const NAV_TONE_TEAL: NavTone = {
	fg: "text-hue-teal-fg",
	soft: "bg-hue-teal-soft",
	tile: "bg-hue-teal-soft text-hue-teal-fg",
};
const NAV_TONE_EMERALD: NavTone = {
	fg: "text-hue-emerald-fg",
	soft: "bg-hue-emerald-soft",
	tile: "bg-hue-emerald-soft text-hue-emerald-fg",
};

const NAV_TONE_BY_SECTION: Record<string, NavTone> = {
	"/": NAV_TONE_BLUE,
	"/notices": NAV_TONE_ORANGE,
	"/global-eye": NAV_TONE_SKY,
	"/gis": NAV_TONE_ORANGE,
	"/task-close": NAV_TONE_VIOLET,
	"/data-system": NAV_TONE_TEAL,
	"/settings": NAV_TONE_EMERALD,
};

/** 按路径取模块点缀色;子路由沿用一级模块的颜色。 */
export function navToneOf(path?: string): NavTone {
	if (!path || !path.startsWith("/")) return NAV_TONE_BLUE;
	if (path === "/") return NAV_TONE_BLUE;
	const section = `/${path.split("/")[1]}`;
	return NAV_TONE_BY_SECTION[section] ?? NAV_TONE_BLUE;
}

export type NavNode = {
	name: string;
	path?: string;
	icon: NavIcon;
	/** 模块级节点的说明,用于模块概览页页头;叶子节点可留空。 */
	description?: string;
	children?: NavNode[];
};

/**
 * 菜单树。约定:
 *  - 有 `children` 且**无** `path` → 可折叠分组(点击整行只做展开/收起)
 *  - 有 `children` 且**有** `path` → 左侧链接跳模块首页,右侧 chevron 折叠
 *  - 叶子名称即侧边栏展示名(建议 ≤ 8 个汉字,超出会被截断)
 */
export const NAV_NODES: NavNode[] = [
	{
		name: "工作台",
		path: "/",
		icon: "dashboard",
		description: "按类别展示可交互的 UI 组件。",
	},
	{
		name: "我的通知",
		path: "/notices",
		icon: "bell",
		description: "站内通知:全部已读、点一条跳到对应页面;有「发通知」权限的人还能给指定的人发一条。",
	},
	{
		name: "全球眼视频",
		path: "/global-eye",
		icon: "video",
		description: "视频通道树:组织 → 设备 → 通道;点通道看全部信息,并可实时预览(HLS)。",
	},
	{
		name: "GIS管理",
		path: "/gis",
		icon: "map",
		description: "空间基础数据看板:网格 / 小区(含楼栋) / POI / 村的树形筛选、多选上图与在线维护。",
	},
	{
		name: "任务闭环",
		icon: "list-checks",
		description:
			"甲发任务给乙 → 处置 → 审批 → 关闭归档。卡片页看「我的任务」,点进详情走完整闭环(更改状态 / 征询 / 答复 / 评论)。",
		children: [
			{
				name: "我的任务",
				path: "/task-close",
				icon: "clipboard-list",
				description: "我发起、我参与的任务,卡片视图。",
			},
			{
				name: "流程模板",
				path: "/task-close/workflows",
				icon: "workflow",
				description: "任务闭环的状态图模板:状态集合、初始态、状态转移边。",
			},
			{
				name: "填报模板",
				path: "/task-close/report-templates",
				icon: "clipboard-list",
				description: "任务的填报表单结构:字段集合与类型,发布后作为不可变版本。",
			},
		],
	},
	{
		name: "报表报告",
		path: "/bi",
		icon: "bar-chart-3",
		description: "自助式 BI:连接数据源、定义指标与分组映射,拖拽生成表格报表与可视化报告,并支持分享协作。",
		children: [
			{ name: "数据源", path: "/bi/sources", icon: "database" },
			{ name: "分组映射", path: "/bi/mappings", icon: "git-merge" },
			{ name: "筛选条件", path: "/bi/filters", icon: "sliders-horizontal" },
			{ name: "指标库", path: "/bi/metrics", icon: "crosshair" },
			{ name: "报表", path: "/bi/sheets", icon: "table" },
			{ name: "报告", path: "/bi/reports", icon: "file-text" },
			{ name: "分享协作", path: "/bi/shares", icon: "share-2" },
		],
	},
	{
		name: "数据系统",
		path: "/data-system",
		icon: "database",
		children: [
			{ name: "数据源", path: "/data-system/sources", icon: "database" },
			{ name: "原始数据", path: "/data-system/raw", icon: "table" },
			{ name: "数据流程", path: "/data-system/flow", icon: "route" },
			{ name: "数据算子", path: "/data-system/operators", icon: "sliders-horizontal" },
			{ name: "数据治理", path: "/data-system/pipelines", icon: "workflow" },
			{ name: "数据映射", path: "/data-system/mappings", icon: "git-merge" },
			{ name: "主体档案", path: "/data-system/subjects", icon: "folder-open" },
			{ name: "数据日志", path: "/data-system/sync-logs", icon: "scroll-text" },
		],
	},
	{
		// ★ 本模板保留的真实业务模块 —— 派生新项目时从这里开始改
		name: "系统设置",
		path: "/settings",
		icon: "settings",
		description:
			"十一个页面全部接真实数据:部门(树 + 成员/角色)、角色(权限点勾选)、用户(台账 + 授权)、标签(树)、菜单(树 + 驱动侧边栏)、字典、参数、文件、审计日志、数据权限(数据范围 + 值域插件)—— 演示「列表 + 表单 + 详情 + 树形排序」的骨架。",
		children: [
			{ name: "用户管理", path: "/settings/users", icon: "users" },
			{ name: "部门管理", path: "/settings/departments", icon: "contact" },
			{ name: "角色管理", path: "/settings/roles", icon: "key-round" },
			{ name: "标签管理", path: "/settings/tags", icon: "tags" },
			{ name: "菜单管理", path: "/settings/menus", icon: "menu" },
			{ name: "字典管理", path: "/settings/dictionary", icon: "library" },
			{ name: "参数管理", path: "/settings/parameters", icon: "sliders-horizontal" },
			{ name: "调度管理", path: "/settings/scheduler", icon: "clock" },
			{ name: "文件管理", path: "/settings/files", icon: "files" },
			{ name: "审计日志", path: "/settings/logs", icon: "scroll-text" },
			{ name: "数据范围", path: "/settings/data-scope", icon: "shield-alert" },
			{ name: "值域插件", path: "/settings/data-plugins", icon: "cable" },
		],
	},
];

/** 路径是否命中某菜单节点(`/` 只精确匹配,避免命中所有路径)。 */
function isPathMatch(pathname: string, path: string): boolean {
	if (path === "/") return pathname === "/";
	return pathname === path || pathname.startsWith(`${path}/`);
}

/**
 * 在**给定菜单树**里找当前路径的命中链(面包屑 / 侧边栏展开分支)。
 * 未命中任何菜单项时返回空数组,由调用方回落到自己的兜底逻辑。
 *
 * **取路径最长的那一条**:`/task-close` 是 `/task-close/workflows` 的前缀,两条菜单都会"命中",
 * 若取先遇到的短路径,停在 `/task-close/workflows` 时链末端会是「我的任务」而不是「流程模板」
 * (实测:侧边栏两个子项同时高亮、面包屑也指错)。所以命中后要比较 `path.length`,选最具体的一条。
 *
 * 为什么收「树」而不是直接读 `NAV_NODES`:运行时菜单以 `sys_menu` 表为准,
 * 树可能有第二棵 —— 所以查找逻辑做成纯函数,渲染层把当前树传进来。
 */
export function findNavTrailIn(nodes: readonly NavNode[], pathname: string): NavNode[] {
	type Hit = { trail: NavNode[]; score: number };
	const walk = (list: readonly NavNode[], trail: NavNode[]): Hit | null => {
		let best: Hit | null = null;
		for (const node of list) {
			const next = [...trail, node];
			if (node.path && isPathMatch(pathname, node.path)) {
				const candidate: Hit = { trail: next, score: node.path.length };
				if (!best || candidate.score > best.score) best = candidate;
			}
			// 继续往子树里找更精确的一级(模块首页 vs 子页面)
			const deeper = node.children?.length ? walk(node.children, next) : null;
			if (deeper && (!best || deeper.score > best.score)) best = deeper;
		}
		return best;
	};
	return walk(nodes, [])?.trail ?? [];
}

/** 菜单外的隐藏页(只能从用户菜单进入);只补面包屑末项,不进侧栏。 */
const HIDDEN_PAGE_LABELS: Record<string, string> = {
	"/settings/profile": "个人资料",
};

/** 根据菜单链生成面包屑，纯分组跳转到当前分支的实际页面。 */
export function buildCrumbs(trail: readonly NavNode[], pathname: string): { label: string; href?: string }[] {
	if (trail.length > 0) {
		if (trail.length === 1 && trail[0].path === "/") return [{ label: trail[0].name }];
		const leaf = trail.at(-1);
		const isTaskDetail = leaf?.path === "/task-close" && pathname.startsWith("/task-close/");
		const hiddenLabel = HIDDEN_PAGE_LABELS[pathname];
		return [
			{ label: "首页", href: "/" },
			...trail.map((node, i) => {
				const path = node.path?.startsWith("/") ? node.path : undefined;
				const branchPath = trail.slice(i + 1).find((child) => child.path?.startsWith("/"))?.path;
				const href = i === trail.length - 1 && !isTaskDetail && !hiddenLabel ? undefined : (path ?? branchPath);
				return href ? { label: node.name, href } : { label: node.name };
			}),
			...(isTaskDetail ? [{ label: "详情" }] : hiddenLabel ? [{ label: hiddenLabel }] : []),
		];
	}
	const parts = pathname.split("/").filter(Boolean);
	if (parts.length === 0) return [{ label: "工作台" }];
	return [
		{ label: "首页", href: "/" },
		...parts.map((label, i) =>
			i === parts.length - 1 ? { label } : { label, href: `/${parts.slice(0, i + 1).join("/")}` },
		),
	];
}

/** 按路径精确取节点(模块概览页用来渲染自己的子树)。 */
export function findNavNodeIn(nodes: readonly NavNode[], path: string): NavNode | undefined {
	const walk = (list: readonly NavNode[]): NavNode | undefined => {
		for (const node of list) {
			if (node.path === path) return node;
			const deeper = node.children ? walk(node.children) : undefined;
			if (deeper) return deeper;
		}
		return undefined;
	};
	return walk(nodes);
}

/** 节点的子树里是否包含 pathname(折叠态下高亮当前所在模块)。 */
export function navNodeContains(node: NavNode, pathname: string): boolean {
	if (node.path && isPathMatch(pathname, node.path)) return true;
	return (node.children ?? []).some((child) => navNodeContains(child, pathname));
}

/** 全部分组(有 children 的节点)的稳定 id —— 折叠态用。 */
export function collectNavGroupIds(nodes: NavNode[] = NAV_NODES): string[] {
	const ids: string[] = [];
	const walk = (list: NavNode[]) => {
		for (const node of list) {
			if (node.children?.length) {
				ids.push(node.path ?? node.name);
				walk(node.children);
			}
		}
	};
	walk(nodes);
	return ids;
}
