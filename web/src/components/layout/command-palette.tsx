/**
 * 全局快捷键面板(⌘K / Ctrl+K)。
 *
 * 设计原则:
 *  1. **不依赖 `cmdk` 包**:pnpm store 在沙箱里读不到,绕开 —— 自己实现「按词模糊 + 命中权重」,
 *     模板里要的功能(关键词分组、上/下/回车)足够用。
 *  2. **数据源与侧边栏同源**:`useNavNodes()`(`menu.mine`,已按当前用户角色过滤)——
 *     授权不到的页面不会出现在这里(否则 ⌘K 会变成绕过菜单授权的后门)。
 *  3. **键盘约定**:Mac ⌘K,Win/Linux Ctrl+K 都能打开;ESC 关闭;↑↓ 选择;Enter 跳转;
 *     `onClose` 用 Radix `onOpenChange` 串起来,避免状态分裂。
 *  4. **不带记忆/搜索历史**:模板不需要;派生新项目再加(常见做法是 localStorage 缓存最近 10 条)。
 */
import { useNavigate } from "@tanstack/react-router";
import { Layers, Search, SearchX } from "lucide-react";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Dialog, DialogContent, DialogTitle } from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { DocDot, MetaRow } from "#/components/ui/typography";
import { readRecentSearches, readRecentVisits, recordRecentSearch, recordRecentVisit } from "#/lib/search-history";
import { cn } from "#/lib/utils.ts";
import { NAV_ICON_MAP, type NavNode } from "./nav-config";
import { useNavNodes } from "./nav-data";

type Item = { id: string; name: string; path: string; icon: string; group: string; description?: string };
type FlatRow = { item: Item; flatIndex: number }; // flatIndex = 在扁平列表里的序号(键盘跳第 N 条要用)

/** 扁平化导航树为一条「可跳转」列表。父菜单(无 path 但有 children)只用作分组。 */
function flattenNav(nodes: NavNode[]): Item[] {
	const out: Item[] = [];
	const walk = (list: NavNode[], group: string) => {
		for (const node of list) {
			if (node.path) {
				out.push({
					id: `${group}::${node.path}`,
					name: node.name,
					path: node.path,
					icon: node.icon,
					group,
					description: node.description,
				});
			}
			if (node.children) walk(node.children, node.name);
		}
	};
	for (const node of nodes) walk(node.children ? node.children : [node], node.name);
	return out;
}

/**
 * 简单模糊匹配 + 命中权重:
 *  - 完全包含(子串)按「越靠前 + 名字越短」打分;
 *  - 拆分多关键词(空格分隔),全部命中才返回;
 *  - 没命中 ⇒ 排到末尾但保留(`group.includes` 仍可命中搜索词)。
 */
function score(item: Item, tokens: string[]): number {
	if (tokens.length === 0) return 1; // 空查询全展示
	const haystack = `${item.name} ${item.path} ${item.group} ${item.description ?? ""}`.toLowerCase();
	for (const t of tokens) {
		if (!haystack.includes(t)) return -1;
	}
	// 命中得分 = 「名字前缀命中」权重 + 「命中位置」
	const idx = item.name.toLowerCase().indexOf(tokens[0] ?? "");
	return 1000 - (idx < 0 ? 999 : idx) - item.name.length;
}

export function CommandPalette({
	open,
	onOpenChange,
	userId,
}: {
	open: boolean;
	onOpenChange: (next: boolean) => void;
	userId: string;
}) {
	const navigate = useNavigate();
	const [query, setQuery] = useState("");
	const [highlight, setHighlight] = useState(0);
	const inputRef = useRef<HTMLInputElement | null>(null);
	const listRef = useRef<HTMLDivElement | null>(null);
	// 各行 DOM 引用表 —— 「跳到第 N 条」/「选中滚到可见」都用它。
	const itemRefs = useRef<(HTMLLIElement | null)[]>([]);
	const [plate, setPlate] = useState<{ top: number; left: number; width: number; height: number } | null>(null);
	const [recentSearches, setRecentSearches] = useState<string[]>([]);
	const [recentVisits, setRecentVisits] = useState<Array<{ path: string; label: string }>>([]);

	const nodes = useNavNodes();
	const items = useMemo(() => flattenNav(nodes), [nodes]);
	const filtered = useMemo(() => {
		const tokens = query.trim().toLowerCase().split(/\s+/).filter(Boolean);
		const matched = items
			.map((item) => ({ item, s: score(item, tokens) }))
			.filter((x) => x.s >= 0)
			.sort((a, b) => b.s - a.s)
			.slice(0, 20)
			.map((x) => x.item);
		if (tokens.length > 0) return matched;
		const visitItems: Item[] = recentVisits.map((visit) => {
			const existing = items.find((item) => item.path === visit.path);
			return (
				existing ?? {
					id: `recent:${visit.path}`,
					name: visit.label,
					path: visit.path,
					icon: "file-text",
					group: "最近访问",
					description: "最近访问",
				}
			);
		});
		const recentIds = new Set(visitItems.map((item) => item.path));
		return [...visitItems, ...matched.filter((item) => !recentIds.has(item.path))];
	}, [items, query, recentVisits]);

	// 按 group 顺序聚合 ——
	// 排序后第一个 group 不一定就是菜单里出现顺序的第一个 group,所以先按 group 名稳定排序再列。
	const grouped = useMemo(() => {
		const order: string[] = [];
		const map = new Map<string, Item[]>();
		for (const item of filtered) {
			const list = map.get(item.group);
			if (list) list.push(item);
			else {
				order.push(item.group);
				map.set(item.group, [item]);
			}
		}
		// 给扁平行表 + 头部标记 —— 后续键盘/滚动/highlight 都按 flatIndex 算。
		const rows: FlatRow[] = [];
		for (const g of order) {
			for (const it of map.get(g) ?? []) rows.push({ item: it, flatIndex: rows.length });
		}
		return { order, map, rows };
	}, [filtered]);

	// 打开时聚焦输入框 + 重置选中项 + 清空查询
	useEffect(() => {
		if (open) {
			setQuery("");
			setHighlight(0);
			setRecentSearches(readRecentSearches(userId).map((item) => item.query));
			setRecentVisits(readRecentVisits(userId).map((item) => ({ path: item.path, label: item.label })));
			// 用 rAF 让 Dialog 把 portal 渲染出来后再 focus
			requestAnimationFrame(() => inputRef.current?.focus());
		}
	}, [open, userId]);

	// 命中变化时回正 selected
	useEffect(() => {
		if (highlight >= grouped.rows.length) setHighlight(0);
	}, [grouped, highlight]);

	// 选中项滚到可见 —— 用 block:nearest(就差一点点也只滚一点点),避免列表抖。
	useEffect(() => {
		const node = itemRefs.current[highlight];
		node?.scrollIntoView({ block: "nearest" });
	}, [highlight]);

	// 选中底板跟随当前项滑动(与侧栏 / 分段控件同一套位移语言)。
	useLayoutEffect(() => {
		if (!open) {
			setPlate(null);
			return;
		}
		const measure = () => {
			const list = listRef.current;
			const current = grouped.rows[highlight];
			const row = current ? itemRefs.current[highlight]?.querySelector<HTMLElement>("button") : null;
			if (!list || !row) {
				setPlate(null);
				return;
			}
			// 用 offset 几何而不是 getBoundingClientRect:弹窗打开时有 zoom-in-95 的 150ms 缩放动画,
			// 首帧量到的矩形会带着缩放(底板偏小/错位),动画结束后又不会自动重算。
			// offsetTop/offsetWidth 不受祖先 transform 影响,打开首帧就是最终布局。
			setPlate({
				top: row.offsetTop,
				left: row.offsetLeft,
				width: row.offsetWidth,
				height: row.offsetHeight,
			});
		};
		measure();
		const raf = window.requestAnimationFrame(measure);
		return () => window.cancelAnimationFrame(raf);
	}, [open, highlight, grouped]);

	const choose = (idx: number) => {
		const target = grouped.rows[idx]?.item;
		if (!target) return;
		if (query.trim()) recordRecentSearch(userId, query);
		recordRecentVisit(userId, target.path, target.name);
		onOpenChange(false);
		void navigate({ to: target.path });
	};

	// 「跳到第 N 条」:Mac 模式 ⌘1-⌘9;Win/Linux 用 Ctrl+1-Ctrl+9。
	// Nth = 当下查询结果里的第 N 行(flatIndex)。
	const handleKey = (e: React.KeyboardEvent<HTMLInputElement>) => {
		if (e.key === "ArrowDown") {
			e.preventDefault();
			setHighlight((h) => (grouped.rows.length === 0 ? 0 : (h + 1) % grouped.rows.length));
		} else if (e.key === "ArrowUp") {
			e.preventDefault();
			setHighlight((h) => (grouped.rows.length === 0 ? 0 : (h - 1 + grouped.rows.length) % grouped.rows.length));
		} else if (e.key === "Enter") {
			e.preventDefault();
			choose(highlight);
		} else if ((e.metaKey || e.ctrlKey) && /^[1-9]$/.test(e.key)) {
			const n = Number(e.key) - 1;
			if (n < grouped.rows.length) {
				e.preventDefault();
				choose(n);
			}
		}
	};

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent
				className="grid max-h-[80vh] grid-rows-[auto_minmax(0,1fr)_auto] gap-0 overflow-hidden rounded-card border border-border bg-popover p-0 shadow-raise-3 sm:max-w-2xl"
				aria-describedby={undefined}
			>
				<DialogTitle className="sr-only">快捷键面板</DialogTitle>
				<div className="flex items-center gap-3 border-b border-border py-3 pr-14 pl-4">
					<span
						aria-hidden
						className="inline-grid size-8 shrink-0 place-items-center rounded-md bg-secondary text-muted-foreground"
					>
						<Search className="size-4" />
					</span>
					<Input
						ref={inputRef}
						aria-label="搜索页面或菜单"
						value={query}
						onChange={(e) => {
							setQuery(e.target.value);
							setHighlight(0);
						}}
						onKeyDown={handleKey}
						placeholder="搜页面或菜单(空格分多关键词;⌘1-9 跳第 N 条)..."
						className="h-9 flex-1 border-0 bg-transparent px-0 text-[15px] shadow-none focus-visible:ring-0"
					/>
				</div>
				{query.trim() === "" && recentSearches.length > 0 ? (
					<div className="flex flex-wrap items-center gap-1.5 border-b border-border px-4 py-2">
						<span className="text-xs text-muted-foreground">最近搜索</span>
						{recentSearches.map((term) => (
							<button
								key={term}
								type="button"
								className="rounded-full border border-border bg-secondary/60 px-2.5 py-1 text-xs text-foreground hover:border-border-strong"
								onClick={() => {
									setQuery(term);
									setHighlight(0);
									requestAnimationFrame(() => inputRef.current?.focus());
								}}
							>
								{term}
							</button>
						))}
					</div>
				) : null}
				<div
					ref={listRef}
					className="relative max-h-120 min-h-0 overflow-auto py-1.5"
					role="listbox"
					aria-label="可跳转菜单项"
				>
					{plate ? (
						<span
							aria-hidden
							className="pointer-events-none absolute left-0 top-0 z-0 rounded-md border border-primary/25 bg-primary/8 transition-[transform,width,height] duration-200 ease-brand"
							style={{
								transform: `translate(${plate.left}px, ${plate.top}px)`,
								width: plate.width,
								height: plate.height,
							}}
						/>
					) : null}
					{grouped.rows.length === 0 ? (
						<li className="flex flex-col items-center gap-2.5 px-4 py-14">
							<span
								aria-hidden
								className="inline-grid size-9 place-items-center rounded-md bg-secondary text-muted-foreground"
							>
								<SearchX className="size-4" />
							</span>
							<span className="text-xs tracking-wider text-muted-foreground">没搜到相关页面 —— 换个关键词试试</span>
						</li>
					) : (
						grouped.order.map((groupName) => {
							const list = grouped.map.get(groupName) ?? [];
							return (
								<div key={groupName}>
									{/* 分组头 = 版记行:细线上界 + 加宽字距,钉在滚动区顶 */}
									<div className="sticky top-0 z-10 flex items-center gap-2 border-b border-border/20 bg-popover/95 px-4 py-1.5 backdrop-blur-sm">
										<span className="text-xs font-medium tracking-[0.08em] text-muted-foreground">{groupName}</span>
									</div>
									<ul>
										{list.map((item) => {
											const flatIndex = grouped.rows.findIndex((r) => r.item.id === item.id);
											const isHighlight = flatIndex === highlight;
											const Icon = NAV_ICON_MAP[item.icon as keyof typeof NAV_ICON_MAP] ?? Layers;
											return (
												<li
													key={item.id}
													ref={(el) => {
														itemRefs.current[flatIndex] = el;
													}}
													className="mx-2 my-0.5 first:mt-1.5"
												>
													<button
														type="button"
														role="option"
														aria-selected={isHighlight}
														onMouseEnter={() => setHighlight(flatIndex)}
														onClick={() => choose(flatIndex)}
														className="relative z-10 flex w-full items-center gap-3 rounded-md px-3 py-2 text-left transition-colors duration-150 ease-brand outline-none focus-visible:ring-1 focus-visible:ring-primary/20"
													>
														<span
															className={cn(
																"grid size-7 shrink-0 place-items-center rounded-md transition-colors duration-150 ease-brand",
																isHighlight ? "bg-primary/10 text-primary" : "bg-secondary text-muted-foreground",
															)}
														>
															<Icon className="size-3.5" aria-hidden />
														</span>
														<span className="min-w-0 flex-1">
															<span className="block truncate text-sm font-medium text-foreground">{item.name}</span>
															{item.description ? (
																<span className="mt-0.5 block truncate text-xs text-muted-foreground">
																	{item.description}
																</span>
															) : null}
														</span>
														<span className="hidden shrink-0 font-mono text-xs text-muted-foreground sm:block">
															{item.path}
														</span>
														{flatIndex < 9 ? (
															<kbd className="hidden shrink-0 rounded-md border border-border bg-secondary/60 px-1.5 py-0.5 text-[11px] text-muted-foreground sm:inline-flex">
																⌘{flatIndex + 1}
															</kbd>
														) : null}
													</button>
												</li>
											);
										})}
									</ul>
								</div>
							);
						})
					)}
				</div>
				<div className="border-t border-border px-4 py-2">
					<MetaRow className="justify-between">
						<span className="flex items-center gap-3">
							<span className="flex items-center gap-1.5">
								<kbd className="rounded-[2px] border border-border bg-secondary/60 px-1 text-[11px]">↑↓</kbd>
								选择
							</span>
							<DocDot />
							<span className="flex items-center gap-1.5">
								<kbd className="rounded-[2px] border border-border bg-secondary/60 px-1 text-[11px]">Enter</kbd>
								跳转
							</span>
							<DocDot />
							<span className="flex items-center gap-1.5">
								<kbd className="rounded-[2px] border border-border bg-secondary/60 px-1 text-[11px]">⌘1-9</kbd>
								跳第 N 条
							</span>
							<DocDot />
							<span className="flex items-center gap-1.5">
								<kbd className="rounded-[2px] border border-border bg-secondary/60 px-1 text-[11px]">ESC</kbd>
								关闭
							</span>
						</span>
						<span className="tabular-nums">{grouped.rows.length} 条结果</span>
					</MetaRow>
				</div>
			</DialogContent>
		</Dialog>
	);
}

/** 全局快捷键监听:`⌘K`(Mac)或 `Ctrl+K`(其它)切换开关。挂到根组件。 */
export function useCommandPaletteShortcut(): {
	open: boolean;
	setOpen: (next: boolean) => void;
} {
	const [open, setOpen] = useState(false);
	useEffect(() => {
		const onKey = (e: KeyboardEvent) => {
			if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
				e.preventDefault();
				setOpen((cur) => !cur);
			}
		};
		window.addEventListener("keydown", onKey);
		return () => window.removeEventListener("keydown", onKey);
	}, []);
	return { open, setOpen };
}
