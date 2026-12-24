import { useQuery } from "@tanstack/react-query";
import { Building2, ChevronDown, ChevronRight, FolderOpen, Home, Info, Layers, MapPin, Search } from "lucide-react";
import { useEffect, useMemo, useState } from "react";

import { ActionIconButton } from "#/components/ui/action-button";
import { Checkbox } from "#/components/ui/checkbox";
import { Input } from "#/components/ui/input";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonTree } from "#/components/ui/skeleton";
import { Switch } from "#/components/ui/switch";
import {
	type GisBuilding,
	type GisCommunity,
	type GisGrid,
	type GisKind,
	type GisPoi,
	type GisSummary,
	type GisVillage,
	gisApi,
} from "#/lib/api/gis";
import { cn } from "#/lib/utils";
import type { GisDetailTarget } from "./types";

export type GisTreeTab = "grid" | "community" | "poi" | "village";

const TAB_KIND: Record<GisTreeTab, GisKind> = {
	grid: "grid",
	community: "community",
	poi: "poi",
	village: "village",
};

const ALL = "all";
const POI_GROUP_RENDER_LIMIT = 180;

type TreeNode = {
	key: string;
	label: string;
	kind: GisKind | "group";
	id?: number;
	leafIds: number[];
	leafKind: GisKind;
	children: TreeNode[];
	badge?: string;
	hasGeometry?: boolean;
	lazyCommunity?: GisCommunity;
};

type GisTreeProps = {
	tab: GisTreeTab;
	onTabChange: (tab: GisTreeTab) => void;
	summary?: GisSummary;
	grids: GisGrid[];
	communities: GisCommunity[];
	pois: GisPoi[];
	villages: GisVillage[];
	loading: boolean;
	refreshing: boolean;
	onRefresh: () => void;
	selected: Record<GisKind, ReadonlySet<number>>;
	selectedDetail: GisDetailTarget | null;
	onSelectDetail: (target: GisDetailTarget) => void;
	onToggleItems: (kind: GisKind, ids: number[], checked: boolean) => void;
	onToggleCommunity: (community: GisCommunity, checked: boolean, withBuildings: boolean) => void;
	onClearKind: (kind: GisKind) => void;
	withBuildings: boolean;
	onWithBuildingsChange: (value: boolean) => void;
};

const TAB_META: Array<{ key: GisTreeTab; label: string; countKey: keyof GisSummary }> = [
	{ key: "grid", label: "网格", countKey: "grids" },
	{ key: "community", label: "小区", countKey: "communities" },
	{ key: "poi", label: "POI", countKey: "pois" },
	{ key: "village", label: "村", countKey: "villages" },
];

const POI_EXTTYPES = ["POI", "AOI", "BUILDING", "FLOOR", "ROOM"];
const EXTTYPE_ITEMS = [
	{ value: ALL, label: "全部要素类型" },
	...POI_EXTTYPES.map((item) => ({ value: item, label: item })),
];

function includesText(values: Array<string | null | undefined>, keyword: string) {
	return values.some((value) => (value ?? "").toLowerCase().includes(keyword));
}

function sortText(a: string, b: string) {
	return a.localeCompare(b, "zh-Hans-CN");
}

function uniqueIds(ids: number[]) {
	return Array.from(new Set(ids));
}

function groupByStreet<T>(rows: T[], getJiedao: (row: T) => string | null | undefined) {
	const groups = new Map<string, T[]>();
	for (const row of rows) {
		const street = getJiedao(row) || "未分街镇";
		const list = groups.get(street);
		if (list) list.push(row);
		else groups.set(street, [row]);
	}
	return Array.from(groups.entries()).sort(([a], [b]) => sortText(a, b));
}

function effectiveGridKind(item: GisGrid) {
	if (item.kind === "消防网格") return "消防网格";
	return item.level === 1 || item.kind === "片区网格" ? "片区网格" : "责任网格";
}

function gridMatches(item: GisGrid, keyword: string) {
	return includesText([item.name, item.code, item.jiedao, item.ztype, effectiveGridKind(item)], keyword);
}

function communityMatches(item: GisCommunity, keyword: string) {
	return (
		includesText([item.name, item.regionXq, item.jiedao, item.regionJw, item.gridName, item.gridCode], keyword) ||
		includesText(item.addresses, keyword) ||
		includesText(item.alias, keyword)
	);
}

function poiMatches(item: GisPoi, keyword: string) {
	return includesText(
		[
			item.name,
			item.typeName,
			item.exttype,
			item.jiedao,
			item.regionJw,
			item.communityName,
			item.villageName,
			item.gridName,
			item.address,
		],
		keyword,
	);
}

function villageMatches(item: GisVillage, keyword: string) {
	return (
		includesText([item.name, item.jiedao, item.regionJw, item.gridName, item.gridCode], keyword) ||
		includesText(item.addresses, keyword) ||
		includesText(item.alias, keyword)
	);
}

function buildGridTree(rows: GisGrid[]): TreeNode[] {
	const nodes: TreeNode[] = [];
	for (const [street, streetRows] of groupByStreet(rows, (item) => item.jiedao)) {
		const areas = streetRows.filter((item) => effectiveGridKind(item) === "片区网格");
		const fires = streetRows.filter((item) => effectiveGridKind(item) === "消防网格");
		const duties = streetRows.filter((item) => effectiveGridKind(item) === "责任网格");
		const areaCodes = new Set(areas.map((item) => item.code));
		const fireCodes = new Set(fires.map((item) => item.code));
		const dutiesByFire = new Map<string, GisGrid[]>();
		const dutiesByArea = new Map<string, GisGrid[]>();
		const looseDuties: GisGrid[] = [];
		for (const duty of duties) {
			const parent = duty.parentCode ?? "";
			if (parent && fireCodes.has(parent)) {
				const list = dutiesByFire.get(parent) ?? [];
				list.push(duty);
				dutiesByFire.set(parent, list);
			} else if (parent && areaCodes.has(parent)) {
				const list = dutiesByArea.get(parent) ?? [];
				list.push(duty);
				dutiesByArea.set(parent, list);
			} else {
				looseDuties.push(duty);
			}
		}
		const makeNode = (item: GisGrid, children: TreeNode[] = []): TreeNode => ({
			key: `g:${item.id}`,
			label: item.name,
			kind: "grid",
			id: item.id,
			leafKind: "grid",
			leafIds: [item.id, ...children.flatMap((child) => child.leafIds)],
			children,
			badge: effectiveGridKind(item),
			hasGeometry: item.hasGeometry,
		});
		const fireNodesByArea = new Map<string, TreeNode[]>();
		const looseFireNodes: TreeNode[] = [];
		for (const fire of fires.slice().sort((a, b) => a.code.localeCompare(b.code))) {
			const childNodes = (dutiesByFire.get(fire.code) ?? [])
				.slice()
				.sort((a, b) => a.code.localeCompare(b.code))
				.map((item) => makeNode(item));
			const fireNode = makeNode(fire, childNodes);
			const parent = fire.parentCode ?? "";
			if (areaCodes.has(parent)) {
				const list = fireNodesByArea.get(parent) ?? [];
				list.push(fireNode);
				fireNodesByArea.set(parent, list);
			} else {
				looseFireNodes.push(fireNode);
			}
		}
		const areaNodes = areas
			.slice()
			.sort((a, b) => a.code.localeCompare(b.code))
			.map((area) => {
				const fireNodes = fireNodesByArea.get(area.code) ?? [];
				const dutyNodes = (dutiesByArea.get(area.code) ?? [])
					.slice()
					.sort((a, b) => a.code.localeCompare(b.code))
					.map((item) => makeNode(item));
				return makeNode(area, [...fireNodes, ...dutyNodes]);
			});
		const looseDutyNodes = looseDuties
			.slice()
			.sort((a, b) => a.code.localeCompare(b.code))
			.map((item) => makeNode(item));
		const children = [...areaNodes, ...looseFireNodes, ...looseDutyNodes];
		nodes.push({
			key: `gs:${street}`,
			label: street,
			kind: "group",
			leafKind: "grid",
			leafIds: uniqueIds(children.flatMap((child) => child.leafIds)),
			children,
		});
	}
	return nodes;
}
function buildCommunityTree(rows: GisCommunity[]): TreeNode[] {
	return groupByStreet(rows, (item) => item.jiedao).map(([street, list]) => {
		const streetRows = list.slice().sort((a, b) => sortText(a.name, b.name));
		const children: TreeNode[] = streetRows.map((item) => ({
			key: `c:${item.id}`,
			label: item.name,
			kind: "community",
			id: item.id,
			leafKind: "community",
			leafIds: [item.id],
			children: [],
			badge: `${item.buildingCount} 栋`,
			hasGeometry: item.hasGeometry,
			lazyCommunity: item,
		}));
		return {
			key: `cs:${street}`,
			label: street,
			kind: "group",
			leafKind: "community",
			leafIds: children.map((child) => child.id as number),
			children,
		};
	});
}

function buildPoiTree(rows: GisPoi[]): TreeNode[] {
	return groupByStreet(rows, (item) => item.jiedao).map(([street, streetRows]) => {
		const byType = new Map<string, GisPoi[]>();
		for (const item of streetRows) {
			const top = (item.typeName ?? "").split("|")[0].trim() || "未分类";
			const list = byType.get(top) ?? [];
			list.push(item);
			byType.set(top, list);
		}
		const typeNodes: TreeNode[] = Array.from(byType.entries())
			.sort(([a], [b]) => sortText(a, b))
			.map(([typeName, list]) => {
				const sorted = list.slice().sort((a, b) => sortText(a.name ?? a.uid, b.name ?? b.uid));
				const children: TreeNode[] = sorted.map((item) => ({
					key: `p:${item.id}`,
					label: item.name || item.address || item.uid,
					kind: "poi",
					id: item.id,
					leafKind: "poi",
					leafIds: [item.id],
					children: [],
					badge: item.exttype ?? undefined,
				}));
				return {
					key: `pt:${street}:${typeName}`,
					label: typeName,
					kind: "group",
					leafKind: "poi",
					leafIds: sorted.map((item) => item.id),
					children,
					badge: `${sorted.length}`,
				};
			});
		return {
			key: `ps:${street}`,
			label: street,
			kind: "group",
			leafKind: "poi",
			leafIds: uniqueIds(typeNodes.flatMap((node) => node.leafIds)),
			children: typeNodes,
		};
	});
}

function buildVillageTree(rows: GisVillage[]): TreeNode[] {
	return groupByStreet(rows, (item) => item.jiedao).map(([street, list]) => {
		const streetRows = list.slice().sort((a, b) => sortText(a.name, b.name));
		const children: TreeNode[] = streetRows.map((item) => ({
			key: `v:${item.id}`,
			label: item.name,
			kind: "village",
			id: item.id,
			leafKind: "village",
			leafIds: [item.id],
			children: [],
			badge: item.poiCount > 0 ? `${item.poiCount} POI` : undefined,
			hasGeometry: item.hasGeometry,
		}));
		return {
			key: `vs:${street}`,
			label: street,
			kind: "group",
			leafKind: "village",
			leafIds: children.map((child) => child.id as number),
			children,
		};
	});
}

function NodeIcon({ kind }: { kind: GisKind | "group" }) {
	const className = "size-3.5 shrink-0 text-muted-foreground";
	if (kind === "grid") return <Layers className={className} />;
	if (kind === "community") return <Home className={className} />;
	if (kind === "building") return <Building2 className={className} />;
	if (kind === "poi") return <MapPin className={className} />;
	if (kind === "village") return <FolderOpen className={className} />;
	return <FolderOpen className={className} />;
}

function DetailAction({ active, onClick }: { active: boolean; onClick: () => void }) {
	return (
		<ActionIconButton
			label="查看详情"
			className={cn(
				"size-5 transition-opacity",
				active ? "opacity-100" : "opacity-60 md:opacity-0 md:group-hover:opacity-100 md:focus-visible:opacity-100",
			)}
			onClick={(event) => {
				event.stopPropagation();
				onClick();
			}}
		>
			<Info className="size-3" />
		</ActionIconButton>
	);
}

export function GisTree({
	tab,
	onTabChange,
	summary,
	grids,
	communities,
	pois,
	villages,
	loading,
	refreshing,
	onRefresh,
	selected,
	selectedDetail,
	onSelectDetail,
	onToggleItems,
	onToggleCommunity,
	onClearKind,
	withBuildings,
	onWithBuildingsChange,
}: GisTreeProps) {
	const [keyword, setKeyword] = useState("");
	const [jiedao, setJiedao] = useState(ALL);
	const [exttype, setExttype] = useState(ALL);
	const [onlyGeometry, setOnlyGeometry] = useState(false);
	const [expanded, setExpanded] = useState<Set<string>>(new Set());
	const [limits, setLimits] = useState<Record<string, number>>({});

	const trimmedKeyword = keyword.trim().toLowerCase();
	const currentKind = TAB_KIND[tab];

	const streetOptions = useMemo(() => {
		const source =
			tab === "grid"
				? grids.map((item) => item.jiedao)
				: tab === "community"
					? communities.map((item) => item.jiedao ?? "")
					: tab === "poi"
						? pois.map((item) => item.jiedao ?? "")
						: villages.map((item) => item.jiedao ?? "");
		return Array.from(new Set(source.filter(Boolean))).sort(sortText);
	}, [tab, grids, communities, pois, villages]);

	const streetItems = useMemo(
		() => [{ value: ALL, label: "全部街镇" }, ...streetOptions.map((item) => ({ value: item, label: item }))],
		[streetOptions],
	);

	const filteredNodes = useMemo<TreeNode[]>(() => {
		if (tab === "grid") {
			const rows = grids.filter((item) => !trimmedKeyword || gridMatches(item, trimmedKeyword));
			return buildGridTree(rows);
		}
		if (tab === "community") {
			const rows = communities.filter(
				(item) =>
					(jiedao === ALL || item.jiedao === jiedao) &&
					(!onlyGeometry || item.hasGeometry) &&
					(!trimmedKeyword || communityMatches(item, trimmedKeyword)),
			);
			return buildCommunityTree(rows);
		}
		if (tab === "poi") {
			const rows = pois.filter(
				(item) =>
					(exttype === ALL || item.exttype === exttype) &&
					(jiedao === ALL || item.jiedao === jiedao) &&
					(!trimmedKeyword || poiMatches(item, trimmedKeyword)),
			);
			return buildPoiTree(rows);
		}
		const rows = villages.filter(
			(item) =>
				(jiedao === ALL || item.jiedao === jiedao) &&
				(!onlyGeometry || item.hasGeometry) &&
				(!trimmedKeyword || villageMatches(item, trimmedKeyword)),
		);
		return buildVillageTree(rows);
	}, [tab, grids, communities, pois, villages, jiedao, exttype, onlyGeometry, trimmedKeyword]);

	// 有关键字时自动展开筛选出的分组，省去逐层点开；社区节点不带 children，不会连带加载楼栋。
	useEffect(() => {
		if (!trimmedKeyword) return;
		const keys: string[] = [];
		const walk = (nodes: TreeNode[]) => {
			for (const node of nodes) {
				if (node.children.length > 0) keys.push(node.key);
				if (node.children.length > 0) walk(node.children);
			}
		};
		walk(filteredNodes);
		if (keys.length === 0) return;
		setExpanded((previous) => {
			const next = new Set(previous);
			for (const key of keys) next.add(key);
			return next;
		});
	}, [trimmedKeyword, filteredNodes]);

	const leafIds = useMemo(() => uniqueIds(filteredNodes.flatMap((node) => node.leafIds)), [filteredNodes]);
	const selectedSet = selected[currentKind];

	function toggleExpanded(key: string) {
		setExpanded((previous) => {
			const next = new Set(previous);
			if (next.has(key)) next.delete(key);
			else next.add(key);
			return next;
		});
	}

	function checkState(node: TreeNode): { all: boolean; some: boolean } {
		if (node.leafIds.length === 0) return { all: false, some: false };
		const set = selected[node.leafKind];
		const hit = node.leafIds.filter((id) => set.has(id)).length;
		return { all: hit === node.leafIds.length, some: hit > 0 };
	}

	function toggleNodeSelection(node: TreeNode) {
		const set = selected[node.leafKind];
		const allChecked = node.leafIds.length > 0 && node.leafIds.every((id) => set.has(id));
		if (node.lazyCommunity) {
			onToggleCommunity(node.lazyCommunity, !allChecked, withBuildings);
			return;
		}
		onToggleItems(node.leafKind, node.leafIds, !allChecked);
	}

	/** 有子节点：点击行展开/收起；无子节点：点击行直接选中/取消选中。 */
	function activateNode(node: TreeNode, hasChildren: boolean) {
		if (hasChildren) toggleExpanded(node.key);
		else toggleNodeSelection(node);
	}

	function changeTab(nextTab: GisTreeTab) {
		onTabChange(nextTab);
		setExpanded(new Set());
		setJiedao(ALL);
		setExttype(ALL);
		setOnlyGeometry(false);
		setLimits({});
	}

	function renderNode(node: TreeNode, depth: number): React.ReactNode {
		const hasChildren = node.children.length > 0 || Boolean(node.lazyCommunity);
		const isExpanded = expanded.has(node.key);
		const state = checkState(node);
		const isSelectedDetail = Boolean(
			selectedDetail && node.kind !== "group" && node.kind === selectedDetail.kind && node.id === selectedDetail.id,
		);
		const childLimit = limits[node.key] ?? POI_GROUP_RENDER_LIMIT;
		const shownChildren = node.key.startsWith("pt:") ? node.children.slice(0, childLimit) : node.children;
		return (
			<div key={node.key}>
				<div
					role="treeitem"
					aria-expanded={hasChildren ? isExpanded : undefined}
					className={cn(
						"group flex min-h-7 cursor-pointer items-center gap-1 rounded-sm px-1.5 py-0.5 hover:bg-secondary/70",
						isSelectedDetail && "bg-hue-blue-soft",
					)}
					style={{ paddingLeft: `${depth * 13 + 4}px` }}
					tabIndex={0}
					onClick={() => activateNode(node, hasChildren)}
					onKeyDown={(event) => {
						if (event.target !== event.currentTarget) return;
						if (event.key !== "Enter" && event.key !== " ") return;
						event.preventDefault();
						activateNode(node, hasChildren);
					}}
				>
					{hasChildren ? (
						<button
							type="button"
							aria-label={isExpanded ? "收起" : "展开"}
							className="grid size-4 shrink-0 place-items-center rounded text-muted-foreground hover:text-foreground"
							onClick={(event) => {
								event.stopPropagation();
								toggleExpanded(node.key);
							}}
						>
							{isExpanded ? <ChevronDown className="size-3.5" /> : <ChevronRight className="size-3.5" />}
						</button>
					) : (
						<span className="size-4 shrink-0" />
					)}
					<Checkbox
						className="shrink-0"
						aria-label={`勾选 ${node.label}`}
						checked={state.all}
						indeterminate={state.some && !state.all}
						onClick={(event) => event.stopPropagation()}
						onCheckedChange={() => toggleNodeSelection(node)}
					/>
					<NodeIcon kind={node.kind} />
					<span className="min-w-0 flex-1 truncate text-xs leading-5 text-foreground">{node.label}</span>
					{node.badge ? (
						<span className="shrink-0 text-[10px] leading-4 text-muted-foreground">{node.badge}</span>
					) : null}
					{node.hasGeometry === false ? <span className="shrink-0 text-[10px] leading-4 text-warn">无面</span> : null}
					{node.kind !== "group" && node.id ? (
						<DetailAction
							active={isSelectedDetail}
							onClick={() => {
								if (node.kind !== "group" && node.id) onSelectDetail({ kind: node.kind, id: node.id });
							}}
						/>
					) : null}
				</div>
				{hasChildren && isExpanded ? (
					<fieldset className="m-0 min-w-0 border-0 p-0">
						{node.lazyCommunity ? (
							<BuildingBranch
								communityId={node.lazyCommunity.id}
								keyword={trimmedKeyword}
								depth={depth + 1}
								selectedBuilding={selected.building}
								selectedDetail={selectedDetail}
								onSelectDetail={onSelectDetail}
								onToggleItems={onToggleItems}
							/>
						) : (
							<>
								{shownChildren.map((child) => renderNode(child, depth + 1))}
								{node.key.startsWith("pt:") && node.children.length > shownChildren.length ? (
									<div className="px-2 py-1" style={{ paddingLeft: `${(depth + 1) * 13 + 28}px` }}>
										<button
											type="button"
											className="text-xs text-primary hover:underline"
											onClick={() =>
												setLimits((previous) => ({
													...previous,
													[node.key]: childLimit + POI_GROUP_RENDER_LIMIT,
												}))
											}
										>
											显示更多（剩余 {node.children.length - shownChildren.length}）
										</button>
									</div>
								) : null}
							</>
						)}
					</fieldset>
				) : null}
			</div>
		);
	}

	return (
		<div className="flex min-h-0 flex-1 flex-col">
			<div className="flex items-center justify-between gap-2 border-b border-border p-3">
				<div className="flex min-w-0 flex-wrap items-center gap-1.5">
					{TAB_META.map((meta) => {
						const active = tab === meta.key;
						return (
							<button
								key={meta.key}
								type="button"
								aria-pressed={active}
								onClick={() => changeTab(meta.key)}
								className={cn(
									"inline-flex h-7 items-center gap-1 rounded-full border px-2.5 text-xs whitespace-nowrap transition-colors",
									active
										? "border-primary/30 bg-primary font-medium text-primary-foreground"
										: "border-border bg-card text-muted-foreground hover:bg-secondary hover:text-foreground",
								)}
							>
								{meta.label}
								<span className={cn("text-[10px]", active ? "text-primary-foreground/80" : "text-muted-foreground")}>
									{summary ? summary[meta.countKey].toLocaleString() : ""}
								</span>
							</button>
						);
					})}
				</div>
				<RefreshButton busy={refreshing} onClick={onRefresh} />
			</div>

			<div className="space-y-2 border-b border-border p-3">
				<div className="relative">
					<Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
					<Input
						value={keyword}
						onChange={(event) => setKeyword(event.target.value)}
						placeholder="按名称 / 编码 / 地址 / 分类过滤…"
						className="h-8 pl-8 text-xs"
					/>
				</div>
				{tab !== "grid" ? (
					<div className="grid grid-cols-2 gap-2">
						{tab === "poi" ? (
							<Select items={EXTTYPE_ITEMS} value={exttype} onValueChange={(value) => setExttype(value ?? ALL)}>
								<SelectTrigger size="sm" className="w-full min-w-0">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{EXTTYPE_ITEMS.map((item) => (
										<SelectItem key={item.value} value={item.value}>
											{item.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						) : (
							<div />
						)}
						<Select items={streetItems} value={jiedao} onValueChange={(value) => setJiedao(value ?? ALL)}>
							<SelectTrigger size="sm" className="w-full min-w-0">
								<SelectValue />
							</SelectTrigger>
							<SelectContent>
								{streetItems.map((item) => (
									<SelectItem key={item.value} value={item.value}>
										{item.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
					</div>
				) : null}
				{tab === "community" ? (
					<div className="flex flex-wrap items-center gap-x-4 gap-y-2">
						<Switch checked={withBuildings} onCheckedChange={onWithBuildingsChange} label="选小区连带楼栋" />
						<Switch checked={onlyGeometry} onCheckedChange={setOnlyGeometry} label="只看有面" />
					</div>
				) : tab === "village" ? (
					<Switch checked={onlyGeometry} onCheckedChange={setOnlyGeometry} label="只看有面" />
				) : null}
				<div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground">
					<span>
						筛选出 {leafIds.length.toLocaleString()} 条，已选 {selectedSet.size.toLocaleString()} 条
					</span>
					<div className="flex items-center gap-2">
						<button
							type="button"
							className="text-primary hover:underline disabled:opacity-40"
							disabled={leafIds.length === 0}
							onClick={() => onToggleItems(currentKind, leafIds, true)}
						>
							全选结果
						</button>
						<button
							type="button"
							className="text-primary hover:underline disabled:opacity-40"
							disabled={selectedSet.size === 0}
							onClick={() => onClearKind(currentKind)}
						>
							取消本类
						</button>
					</div>
				</div>
			</div>

			<div className="min-h-0 flex-1 overflow-y-auto p-1.5" role="tree" aria-label="GIS 空间数据树">
				{loading && filteredNodes.length === 0 ? (
					<SkeletonTree className="p-2" />
				) : filteredNodes.length === 0 ? (
					<div className="px-3 py-10 text-center text-xs text-muted-foreground">
						{trimmedKeyword ? "没有匹配的节点，换个关键字试试" : "当前分类暂无数据"}
					</div>
				) : (
					filteredNodes.map((node) => renderNode(node, 0))
				)}
			</div>
		</div>
	);
}

function BuildingBranch({
	communityId,
	keyword,
	depth,
	selectedBuilding,
	selectedDetail,
	onSelectDetail,
	onToggleItems,
}: {
	communityId: number;
	keyword: string;
	depth: number;
	selectedBuilding: ReadonlySet<number>;
	selectedDetail: GisDetailTarget | null;
	onSelectDetail: (target: GisDetailTarget) => void;
	onToggleItems: (kind: GisKind, ids: number[], checked: boolean) => void;
}) {
	const query = useQuery(gisApi.buildings.queryOptions(communityId));
	const rows: GisBuilding[] = useMemo(() => {
		const all = query.data ?? [];
		if (!keyword) return all;
		return all.filter((item) =>
			includesText([item.buildingNo, item.uid, item.communityName, item.gridName, item.gridCode], keyword),
		);
	}, [query.data, keyword]);

	if (query.isLoading) {
		return (
			<div className="px-2 py-1 text-[11px] text-muted-foreground" style={{ paddingLeft: `${depth * 13 + 28}px` }}>
				加载楼栋…
			</div>
		);
	}
	if (query.isError) {
		return (
			<div className="px-2 py-1 text-[11px] text-destructive" style={{ paddingLeft: `${depth * 13 + 28}px` }}>
				楼栋加载失败
			</div>
		);
	}
	if (rows.length === 0) {
		return (
			<div className="px-2 py-1 text-[11px] text-muted-foreground" style={{ paddingLeft: `${depth * 13 + 28}px` }}>
				{keyword ? "没有匹配的楼栋" : "暂无楼栋"}
			</div>
		);
	}
	return (
		<>
			{rows.map((item) => {
				const checked = selectedBuilding.has(item.id);
				const selected = selectedDetail?.kind === "building" && selectedDetail.id === item.id;
				return (
					<div
						key={`b:${item.id}`}
						role="treeitem"
						className={cn(
							"group flex min-h-7 cursor-pointer items-center gap-1 rounded-sm px-1.5 py-0.5 hover:bg-secondary/70",
							selected && "bg-hue-blue-soft",
						)}
						style={{ paddingLeft: `${depth * 13 + 20}px` }}
						tabIndex={0}
						onClick={() => onToggleItems("building", [item.id], !checked)}
						onKeyDown={(event) => {
							if (event.target !== event.currentTarget) return;
							if (event.key !== "Enter" && event.key !== " ") return;
							event.preventDefault();
							onToggleItems("building", [item.id], !checked);
						}}
					>
						<span className="size-4 shrink-0" />
						<Checkbox
							className="shrink-0"
							aria-label={`勾选 ${item.buildingNo ?? item.uid}`}
							checked={checked}
							onClick={(event) => event.stopPropagation()}
							onCheckedChange={(state) => onToggleItems("building", [item.id], state === true)}
						/>
						<Building2 className="size-3.5 shrink-0 text-muted-foreground" />
						<span className="min-w-0 flex-1 truncate text-xs leading-5">{item.buildingNo || item.uid}</span>
						{item.hasGeometry ? null : <span className="shrink-0 text-[10px] text-warn">无面</span>}
						<DetailAction active={selected} onClick={() => onSelectDetail({ kind: "building", id: item.id })} />
					</div>
				);
			})}
		</>
	);
}
