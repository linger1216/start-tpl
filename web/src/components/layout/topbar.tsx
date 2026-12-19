import { useQueryClient } from "@tanstack/react-query";
import { Link, useLocation, useRouter } from "@tanstack/react-router";
import { ChevronRight, Command, LogOut, Menu, Moon, Search, Sun, UserRound } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import { Avatar } from "#/components/ui/avatar";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuLabel,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { Tag } from "#/components/ui/tag";
import { clearAccessToken } from "#/lib/access-token";
import { apiRequest } from "#/lib/api/client";
import { APP_TITLE } from "#/lib/app-meta";
import { THEME_STORAGE_KEY } from "#/lib/constants";
import { CommandPalette, useCommandPaletteShortcut } from "./command-palette";
import { buildCrumbs } from "./nav-config";
import { useNavTrail } from "./nav-data";
import { NotificationBell } from "./notification-bell";

/** 当前登录用户(由 `(main)/route.tsx` 的 beforeLoad 在服务端取回,经外壳传下来) */
export type SessionUser = { id: string; name: string; email: string };

type ThemeMode = "light" | "dark";

/** 读主题偏好:有存储值就用它,否则回落到系统偏好 —— 与 __root.tsx 的引导脚本同规则。 */
function readTheme(): ThemeMode {
	if (typeof window === "undefined") return "light";
	let stored: string | null = null;
	try {
		stored = window.localStorage.getItem(THEME_STORAGE_KEY);
	} catch {
		// 隐私模式 / 禁用存储时读取会抛异常;主题回落到系统偏好,不能因此整页崩掉。
	}
	if (stored === "light" || stored === "dark") return stored;
	return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

export function Topbar({ user, onToggle }: { user: SessionUser; onToggle: () => void }) {
	const { pathname } = useLocation();
	const trail = useNavTrail(pathname);
	const crumbs = useMemo(() => buildCrumbs(trail, pathname), [trail, pathname]);
	const router = useRouter();
	const queryClient = useQueryClient();
	const [theme, setTheme] = useState<ThemeMode>("light");

	// 浏览器标签页跟随当前页面,多开时能区分;以页面自己的 h1 为准,
	// 这样菜单外的隐藏页(如个人资料)也不会退化成父级名称。登录页等壳外页面自己设置。
	// h1 可能在数据加载后才从占位值变成正式名称,所以订阅 DOM 变化,不只读首帧。
	// biome-ignore lint/correctness/useExhaustiveDependencies: 路由变化后要重新挂载观察器
	useEffect(() => {
		const syncTitle = () => {
			const current = document.querySelector("main h1")?.textContent?.trim();
			const next = current ? `${current} · ${APP_TITLE}` : APP_TITLE;
			if (document.title !== next) document.title = next;
		};
		syncTitle();
		const main = document.querySelector("main");
		if (!main) return;
		const observer = new MutationObserver(syncTitle);
		observer.observe(main, { childList: true, subtree: true, characterData: true });
		return () => observer.disconnect();
	}, [pathname]);

	// 与 __root.tsx 的主题引导脚本共用同一个键与同一条回落规则(无存储值 → 系统偏好),
	// 否则首屏会先按系统偏好渲染、再被这里纠正,出现闪烁。
	useEffect(() => {
		const initial = readTheme();
		setTheme(initial);
		document.documentElement.classList.toggle("dark", initial === "dark");
		document.documentElement.style.colorScheme = initial;
	}, []);

	const toggleTheme = () => {
		const next: ThemeMode = theme === "light" ? "dark" : "light";
		setTheme(next);
		document.documentElement.classList.toggle("dark", next === "dark");
		document.documentElement.style.colorScheme = next;
		try {
			window.localStorage.setItem(THEME_STORAGE_KEY, next);
		} catch {
			// 存不下就只影响下次打开时的偏好,本次切换已经生效。
		}
	};

	const palette = useCommandPaletteShortcut();

	const handleSignOut = async () => {
		try {
			// ⚠️ 这里必须 try/catch:authClient 返回 { error } 也会**抛**(网络/解析失败),
			// 只判 error 的话异常会变成一个没人管的 rejection —— 用户看到的就是"点了没反应"。
			await apiRequest("DELETE", "/auth/session");
		} catch (e) {
			toast.error(e instanceof Error ? e.message : "退出失败,请重试");
			return;
		}
		// 会话已清。**清空 query 缓存**:菜单(`menu.mine`)与权限是"认人"的,
		// 键里不带用户 —— 不清的话换个人登录会命中上一个人的缓存(以前 `menu.list` 是公开数据,所以不需要)。
		clearAccessToken();
		queryClient.clear();
		// 先 invalidate 把当前路由的数据/守卫结果作废,再**明确跳**登录页 ——
		// 不依赖"守卫因为 invalidate 而抛出重定向"这条路(那条依赖路由内部行为,不好保证)。
		await router.invalidate();
		window.location.assign("/login");
	};

	return (
		<header className="relative z-20 flex h-14 shrink-0 items-center justify-between gap-4 px-5">
			{/* ── 左:菜单 + 面包屑 ──────────────────────────────────────── */}
			<div className="flex min-w-0 items-center gap-3">
				<Button
					variant="ghost"
					size="icon"
					onClick={onToggle}
					aria-label="切换侧边栏"
					className="size-8 rounded-[11px]"
				>
					<Menu className="size-4" />
				</Button>
				{/* key=pathname:换页时整条面包屑重挂载一次,播放一次进场而不是"原地改字" */}
				<nav
					key={pathname}
					aria-label="breadcrumb"
					className="stagger hidden min-w-0 items-center gap-1 overflow-hidden text-sm text-muted-foreground lg:flex"
				>
					{crumbs.map((c, i) => (
						<span key={`${c.label}:${c.href ?? ""}`} className="flex shrink-0 items-center gap-1 whitespace-nowrap">
							{i > 0 && <ChevronRight className="size-3.5 opacity-40" aria-hidden="true" />}
							{c.href ? (
								<Link
									to={c.href}
									className="rounded-md px-1.5 py-0.5 transition-colors duration-150 hover:bg-muted hover:text-foreground"
								>
									{c.label}
								</Link>
							) : (
								<Tag className="border-0 bg-transparent px-1.5 font-medium text-foreground">{c.label}</Tag>
							)}
						</span>
					))}
				</nav>
			</div>

			{/* ── 右:通知 + 主题 + 用户 ────────────────────────────────── */}
			<div className="flex items-center gap-1.5">
				{/* ⌘K / Ctrl+K 命令面板入口(也可鼠标点):扁平化菜单树(`useNavNodes()`),关键词模糊命中,Enter 跳转。 */}
				<Button
					variant="ghost"
					size="sm"
					aria-label="打开快捷键面板"
					onClick={() => palette.setOpen(true)}
					className="hidden md:inline-flex h-8 gap-2 rounded-[11px] border border-border bg-secondary px-2.5 text-xs text-muted-foreground hover:bg-secondary/70"
				>
					<Search className="size-3.5" />
					<span>搜索</span>
					<kbd className="ml-1 inline-flex items-center gap-0.5 rounded border border-border bg-background px-1 text-xs font-mono">
						<Command className="size-2.5" />K
					</kbd>
				</Button>

				{/* 通知:未读数 + 点开看最近 10 条 + 点一条跳到对应页面(见 doc/通知中心.md) */}
				<NotificationBell />

				{/* 主题:切换时图标原地转着换出来(icon-swap 绑 key 重挂载) */}
				<Button
					variant="ghost"
					size="icon"
					aria-label="切换主题"
					onClick={toggleTheme}
					className="size-8 rounded-[11px]"
				>
					<span key={theme} className="icon-swap flex">
						{theme === "dark" ? <Sun className="size-4" /> : <Moon className="size-4" />}
					</span>
				</Button>

				{/* 切换用户(运维):只有拿到「切换用户」权限的人才会渲染 —— 见 lib/menu-spec.ts 的 IMPERSONATE_PERM */}
				<div className="mx-1 h-5 w-px bg-border" />

				{/* 用户菜单 —— 点开:显示姓名/邮箱 + 退出登录 */}
				<DropdownMenu>
					<DropdownMenuTrigger
						aria-label="用户菜单"
						className="flex cursor-pointer items-center gap-2 rounded-[11px] px-1.5 py-1 outline-none transition-colors duration-150 hover:bg-hover focus-visible:ring-2 focus-visible:ring-ring/40"
					>
						<Avatar name={user.name || user.email} size="md" aria-hidden />
						<span className="hidden max-w-32 truncate text-sm sm:block">{user.name || user.email}</span>
					</DropdownMenuTrigger>
					<DropdownMenuContent align="end" className="w-56">
						<DropdownMenuLabel className="font-normal">
							<div className="truncate text-sm font-medium text-foreground">{user.name || "(未填姓名)"}</div>
							<div className="truncate text-xs text-muted-foreground">{user.email}</div>
						</DropdownMenuLabel>
						<DropdownMenuSeparator />
						{/* 个人资料 —— 入口放在这里,而不是侧边栏:改自己的密码不该要求"系统设置"菜单授权 */}
						<DropdownMenuItem className="gap-2 text-sm" render={<Link to="/settings/profile" />}>
							<UserRound className="size-3.5" />
							个人资料
						</DropdownMenuItem>
						<DropdownMenuItem onClick={() => void handleSignOut()} className="gap-2 text-sm">
							<LogOut className="size-3.5" />
							退出登录
						</DropdownMenuItem>
					</DropdownMenuContent>
				</DropdownMenu>
			</div>

			<CommandPalette open={palette.open} onOpenChange={palette.setOpen} />
		</header>
	);
}
