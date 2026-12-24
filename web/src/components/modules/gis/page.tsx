import { useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { Building2, FolderOpen, Home, Layers, LocateFixed, MapPin, Trash2 } from "lucide-react";
import { useMemo, useRef, useState } from "react";
import { toast } from "sonner";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { Button } from "#/components/ui/button";
import { Card } from "#/components/ui/card";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Tag } from "#/components/ui/tag";
import { toApiError } from "#/lib/api/error";
import {
	GIS_KIND_LABEL,
	type GisCommunity,
	type GisDetail,
	type GisGeometry,
	type GisKind,
	gisApi,
} from "#/lib/api/gis";
import { boundaryWkt, parseBoundaryPolygons } from "#/lib/geo";
import { cn } from "#/lib/utils";
import { GisDetailPanel } from "./gis-detail";
import { GisMap } from "./gis-map";
import { GisTree, type GisTreeTab } from "./gis-tree";
import {
	GIS_TONE_CLASS,
	type GisDetailTarget,
	type GisFitRequest,
	type GisMapEditState,
	type GisMapFeature,
	type GisTone,
	gisFeatureKey,
} from "./types";

type SelectedState = Record<GisKind, Set<number>>;

function emptySelected(): SelectedState {
	return {
		grid: new Set(),
		community: new Set(),
		building: new Set(),
		poi: new Set(),
		village: new Set(),
	};
}

function chunkIds(ids: number[], size = 180) {
	const chunks: number[][] = [];
	for (let index = 0; index < ids.length; index += size) chunks.push(ids.slice(index, index + size));
	return chunks;
}

function openRing(ring: number[][]) {
	if (ring.length > 1) {
		const first = ring[0];
		const last = ring[ring.length - 1];
		if (first[0] === last[0] && first[1] === last[1]) return ring.slice(0, -1).map(([lng, lat]) => [lng, lat]);
	}
	return ring.map(([lng, lat]) => [lng, lat]);
}

function geometryFeature(kind: GisKind, row: GisGeometry, tone: GisTone): GisMapFeature {
	return {
		key: gisFeatureKey(kind, row.id),
		kind,
		id: row.id,
		name: row.name || `#${row.id}`,
		geometry: row.geometry,
		lng: row.centerLng,
		lat: row.centerLat,
		tone,
	};
}

function useGeometryLayer(kind: GisKind, selectedIds: ReadonlySet<number>, tone: GisTone) {
	const ids = useMemo(() => Array.from(selectedIds).sort((a, b) => a - b), [selectedIds]);
	const chunks = useMemo(() => chunkIds(ids), [ids]);
	const queries = useQueries({
		queries: chunks.map((chunk) => gisApi.geometries.queryOptions(kind, chunk)),
	});
	const features = queries.flatMap((query) => (query.data ?? []).map((row) => geometryFeature(kind, row, tone)));
	const stamp = queries.map((query) => `${query.dataUpdatedAt}:${query.data?.length ?? 0}`).join(",");
	return { features, stamp, fetching: queries.some((query) => query.isFetching) };
}

function poiTone(exttype: string | null): GisTone {
	if (exttype === "AOI") return "rose";
	if (exttype === "BUILDING") return "orange";
	if (exttype === "FLOOR" || exttype === "ROOM") return "sky";
	return "blue";
}

const LEGEND: Array<{ label: string; tone: GisTone }> = [
	{ label: "网格", tone: "violet" },
	{ label: "小区", tone: "teal" },
	{ label: "楼栋", tone: "amber" },
	{ label: "村", tone: "emerald" },
	{ label: "POI", tone: "blue" },
	{ label: "POI 面(AOI)", tone: "rose" },
];

export function GisPage() {
	const queryClient = useQueryClient();
	const [tab, setTab] = useState<GisTreeTab>("grid");
	const [selected, setSelected] = useState<SelectedState>(emptySelected);
	const [selectionRev, setSelectionRev] = useState(0);
	const [detailTarget, setDetailTarget] = useState<GisDetailTarget | null>(null);
	const [withBuildings, setWithBuildings] = useState(true);
	const [mapEdit, setMapEdit] = useState<GisMapEditState | null>(null);
	const [fitRequest, setFitRequest] = useState<GisFitRequest | null>({ key: "init" });
	const fitSeq = useRef(0);

	const summaryQuery = useQuery(gisApi.summary.queryOptions());
	const gridsQuery = useQuery({
		...gisApi.grids.queryOptions(),
		enabled: tab === "grid" || selected.grid.size > 0,
	});
	const communitiesQuery = useQuery({
		...gisApi.communities.queryOptions(),
		enabled: tab === "community" || selected.community.size > 0,
	});
	const poisQuery = useQuery({
		...gisApi.pois.queryOptions(),
		enabled: tab === "poi" || selected.poi.size > 0,
	});
	const villagesQuery = useQuery({
		...gisApi.villages.queryOptions(),
		enabled: tab === "village" || selected.village.size > 0,
	});

	const gridLayer = useGeometryLayer("grid", selected.grid, "violet");
	const communityLayer = useGeometryLayer("community", selected.community, "teal");
	const buildingLayer = useGeometryLayer("building", selected.building, "amber");
	const villageLayer = useGeometryLayer("village", selected.village, "emerald");

	const poiFeatures = useMemo<GisMapFeature[]>(() => {
		if (!poisQuery.data || selected.poi.size === 0) return [];
		const byId = new Map(poisQuery.data.map((item) => [item.id, item]));
		const out: GisMapFeature[] = [];
		for (const id of selected.poi) {
			const item = byId.get(id);
			if (!item) continue;
			out.push({
				key: gisFeatureKey("poi", item.id),
				kind: "poi",
				id: item.id,
				name: item.name || item.address || item.uid,
				lng: item.lng,
				lat: item.lat,
				exttype: item.exttype,
				tone: poiTone(item.exttype),
			});
		}
		return out;
	}, [selected.poi, poisQuery.data]);

	const features = [
		...gridLayer.features,
		...communityLayer.features,
		...buildingLayer.features,
		...villageLayer.features,
		...poiFeatures,
	];
	const featuresVersion = [
		selectionRev,
		gridLayer.stamp,
		communityLayer.stamp,
		buildingLayer.stamp,
		villageLayer.stamp,
		poisQuery.dataUpdatedAt,
	].join("|");
	const geometryFetching =
		gridLayer.fetching || communityLayer.fetching || buildingLayer.fetching || villageLayer.fetching;

	const selectedCount =
		selected.grid.size + selected.community.size + selected.building.size + selected.poi.size + selected.village.size;

	const activeQueryLoading =
		tab === "grid"
			? gridsQuery.isLoading
			: tab === "community"
				? communitiesQuery.isLoading
				: tab === "poi"
					? poisQuery.isLoading
					: villagesQuery.isLoading;
	const refreshing =
		summaryQuery.isFetching ||
		gridsQuery.isFetching ||
		communitiesQuery.isFetching ||
		poisQuery.isFetching ||
		villagesQuery.isFetching;

	const statItems: StatItem[] = [
		{
			key: "grids",
			label: "网格",
			value: summaryQuery.data?.grids ?? 0,
			description: summaryQuery.data
				? `片区 ${summaryQuery.data.areaGrids} · 消防 ${summaryQuery.data.fireGrids} · 责任 ${summaryQuery.data.dutyGrids}`
				: undefined,
			Icon: Layers,
			tone: "bg-hue-violet-soft text-hue-violet-fg",
			unit: "个",
		},
		{
			key: "communities",
			label: "小区",
			value: summaryQuery.data?.communities ?? 0,
			Icon: Home,
			tone: "bg-hue-teal-soft text-hue-teal-fg",
			unit: "个",
		},
		{
			key: "buildings",
			label: "楼栋",
			value: summaryQuery.data?.buildings ?? 0,
			Icon: Building2,
			tone: "bg-hue-amber-soft text-hue-amber-fg",
			unit: "栋",
		},
		{
			key: "pois",
			label: "POI",
			value: summaryQuery.data?.pois ?? 0,
			Icon: MapPin,
			tone: "bg-hue-blue-soft text-hue-blue-fg",
			unit: "条",
		},
		{
			key: "villages",
			label: "村",
			value: summaryQuery.data?.villages ?? 0,
			Icon: FolderOpen,
			tone: "bg-hue-emerald-soft text-hue-emerald-fg",
			unit: "个",
		},
	];

	function requestFit(kind?: GisKind, id?: number) {
		fitSeq.current += 1;
		setFitRequest({ key: `fit-${fitSeq.current}`, kind, id });
	}

	function refreshAll() {
		void queryClient.invalidateQueries({ queryKey: gisApi.pathFilter().queryKey });
	}

	function selectDetail(target: GisDetailTarget, fit: boolean) {
		if (mapEdit && (mapEdit.kind !== target.kind || mapEdit.id !== target.id)) {
			setMapEdit(null);
		}
		setDetailTarget(target);
		let added = false;
		setSelected((previous) => {
			if (previous[target.kind].has(target.id)) return previous;
			added = true;
			const next = new Set(previous[target.kind]);
			next.add(target.id);
			return { ...previous, [target.kind]: next };
		});
		if (added) setSelectionRev((value) => value + 1);
		if (fit) requestFit(target.kind, target.id);
	}

	function toggleItems(kind: GisKind, ids: number[], checked: boolean) {
		if (ids.length === 0) return;
		setSelected((previous) => {
			const next = new Set(previous[kind]);
			for (const id of ids) {
				if (checked) next.add(id);
				else next.delete(id);
			}
			return { ...previous, [kind]: next };
		});
		setSelectionRev((value) => value + 1);
		// 单个节点上图时直接放大定位到它（楼栋面很小，跟着整个选区取景会看不见）；批量选择才看全部。
		if (checked && ids.length === 1) requestFit(kind, ids[0]);
		else requestFit();
		// 上图即看：勾选/点击上图后自动打开详情，不再需要再点一次「详情」。
		if (checked) selectDetail({ kind, id: ids[0] }, false);
	}

	async function toggleCommunity(community: GisCommunity, checked: boolean, includeBuildings: boolean) {
		let buildingIds: number[] = [];
		if (includeBuildings && community.buildingCount > 0) {
			try {
				const rows = await queryClient.fetchQuery(gisApi.buildings.queryOptions(community.id));
				buildingIds = rows.map((row) => row.id);
			} catch (error) {
				toast.error(toApiError(error).message);
			}
		}
		setSelected((previous) => {
			const nextCommunity = new Set(previous.community);
			if (checked) nextCommunity.add(community.id);
			else nextCommunity.delete(community.id);
			const nextBuilding = new Set(previous.building);
			for (const id of buildingIds) {
				if (checked) nextBuilding.add(id);
				else nextBuilding.delete(id);
			}
			return { ...previous, community: nextCommunity, building: nextBuilding };
		});
		setSelectionRev((value) => value + 1);
		if (checked) requestFit("community", community.id);
		else requestFit();
		if (checked) selectDetail({ kind: "community", id: community.id }, false);
	}

	function clearKind(kind: GisKind) {
		setSelected((previous) => ({ ...previous, [kind]: new Set() }));
		setSelectionRev((value) => value + 1);
		requestFit();
	}

	function clearMap() {
		setSelected(emptySelected());
		setSelectionRev((value) => value + 1);
		setMapEdit(null);
		setFitRequest(null);
	}

	function handleStartEdit(detail: GisDetail) {
		if (!detailTarget) return;
		const kind = detailTarget.kind;
		const typed = detail as unknown as {
			geometry?: string;
			centerLng?: number | null;
			centerLat?: number | null;
			lng?: number | null;
			lat?: number | null;
		};
		setMapEdit({
			kind,
			id: detail.id,
			mode: "view",
			partIndex: 0,
			ring: [],
			geometry: kind === "poi" ? "" : (typed.geometry ?? ""),
			lng: kind === "poi" ? (typed.lng ?? null) : (typed.centerLng ?? null),
			lat: kind === "poi" ? (typed.lat ?? null) : (typed.centerLat ?? null),
		});
	}

	function handleStartPolygon(useExisting: boolean) {
		setMapEdit((previous) => {
			if (!previous) return previous;
			const polygons = parseBoundaryPolygons(previous.geometry);
			const partIndex = Math.min(Math.max(previous.partIndex, 0), Math.max(polygons.length - 1, 0));
			if (!useExisting) return { ...previous, mode: "polygon", ring: [], partIndex };
			return { ...previous, mode: "polygon", ring: openRing(polygons[partIndex]?.outer ?? []), partIndex };
		});
	}

	function handleStartNewPolygon() {
		setMapEdit((previous) => {
			if (!previous) return previous;
			const polygons = parseBoundaryPolygons(previous.geometry);
			return { ...previous, mode: "polygon", ring: [], partIndex: polygons.length };
		});
	}

	function handleSelectEditPart(index: number) {
		setMapEdit((previous) => {
			if (!previous) return previous;
			const polygons = parseBoundaryPolygons(previous.geometry);
			const partIndex = Math.min(Math.max(index, 0), Math.max(polygons.length - 1, 0));
			return { ...previous, partIndex, mode: "view", ring: [] };
		});
	}

	function handleDeletePart() {
		setMapEdit((previous) => {
			if (!previous) return previous;
			const existing = parseBoundaryPolygons(previous.geometry);
			if (existing.length === 0) return previous;
			const index = Math.min(Math.max(previous.partIndex, 0), existing.length - 1);
			const remaining = existing.filter((_, partIndex) => partIndex !== index);
			if (remaining.length === 0) {
				return { ...previous, geometry: "", mode: "view", ring: [], partIndex: 0 };
			}
			return {
				...previous,
				geometry: boundaryWkt(remaining),
				mode: "view",
				ring: [],
				partIndex: Math.min(index, remaining.length - 1),
			};
		});
	}

	function handleFinishPolygon() {
		setMapEdit((previous) => {
			if (!previous || previous.ring.length < 3) return previous;
			const existing = parseBoundaryPolygons(previous.geometry);
			const index = previous.partIndex;
			let polygons: typeof existing;
			if (index >= existing.length) {
				polygons = [...existing, { outer: previous.ring, holes: [] }];
			} else {
				polygons = existing.map((polygon, partIndex) =>
					partIndex === index ? { outer: previous.ring, holes: polygon.holes } : polygon,
				);
			}
			return {
				...previous,
				geometry: boundaryWkt(polygons),
				mode: "view",
				ring: [],
				partIndex: Math.min(index, polygons.length - 1),
			};
		});
	}

	function handleMapEditChange(patch: Partial<GisMapEditState>) {
		setMapEdit((previous) => {
			if (!previous) return previous;
			const next = { ...previous, ...patch };
			const count = parseBoundaryPolygons(next.geometry).length;
			if (next.mode === "view" && next.ring.length === 0 && next.partIndex >= count) {
				next.partIndex = Math.max(count - 1, 0);
			}
			return next;
		});
	}

	function handleDeleted(target: GisDetailTarget) {
		setSelected((previous) => {
			const next = new Set(previous[target.kind]);
			next.delete(target.id);
			return { ...previous, [target.kind]: next };
		});
		setSelectionRev((value) => value + 1);
		if (detailTarget?.kind === target.kind && detailTarget.id === target.id) setDetailTarget(null);
		setMapEdit(null);
	}

	const detailOpen = Boolean(detailTarget);
	const editHint = mapEdit
		? mapEdit.mode === "polygon"
			? `正在画面 · ${GIS_KIND_LABEL[mapEdit.kind]} #${mapEdit.id}（点击地图加点，右下角操作栏完成）`
			: mapEdit.mode === "point"
				? `正在选点 · ${GIS_KIND_LABEL[mapEdit.kind]} #${mapEdit.id}`
				: `正在编辑 · ${GIS_KIND_LABEL[mapEdit.kind]} #${mapEdit.id}`
		: null;

	return (
		<PageFrame className="min-h-0">
			<PageHeader
				title="GIS管理"
				description="按网格、小区（含楼栋）、POI、村组织空间基础数据：左侧树多选上图、关键字与类型过滤，右侧查看详情并重新采集点位/面或手工编辑。"
				actions={<RefreshButton busy={refreshing} onClick={refreshAll} />}
			/>
			<StatCards items={statItems} />

			<div
				className={cn(
					"grid min-h-0 flex-1 gap-3 lg:grid-cols-[300px_minmax(0,1fr)]",
					detailOpen ? "xl:grid-cols-[320px_minmax(0,1fr)_360px]" : "xl:grid-cols-[320px_minmax(0,1fr)]",
				)}
			>
				<Card className="flex min-h-[420px] min-w-0 flex-col overflow-hidden p-0 xl:min-h-0">
					<GisTree
						tab={tab}
						onTabChange={setTab}
						summary={summaryQuery.data}
						grids={gridsQuery.data ?? []}
						communities={communitiesQuery.data ?? []}
						pois={poisQuery.data ?? []}
						villages={villagesQuery.data ?? []}
						loading={activeQueryLoading}
						refreshing={refreshing}
						onRefresh={refreshAll}
						selected={selected}
						selectedDetail={detailTarget}
						onSelectDetail={(target) => selectDetail(target, true)}
						onToggleItems={toggleItems}
						onToggleCommunity={toggleCommunity}
						onClearKind={clearKind}
						withBuildings={withBuildings}
						onWithBuildingsChange={setWithBuildings}
					/>
				</Card>

				<Card className="flex min-h-[420px] min-w-0 flex-col overflow-hidden p-0 xl:min-h-0">
					<div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-3 py-2">
						<div className="flex flex-wrap items-center gap-1.5">
							<Tag variant="secondary">已选节点 {selectedCount.toLocaleString()}</Tag>
							<Tag variant="outline">已上图 {features.length.toLocaleString()}</Tag>
							{geometryFetching ? <span className="text-[11px] text-muted-foreground">几何加载中…</span> : null}
							{editHint ? <span className="text-[11px] text-primary">{editHint}</span> : null}
						</div>
						<div className="flex items-center gap-2">
							<Button
								type="button"
								size="xs"
								variant="outline"
								disabled={selectedCount === 0}
								onClick={() => requestFit()}
							>
								<LocateFixed className="size-3.5" /> 定位全部
							</Button>
							<Button type="button" size="xs" variant="outline" disabled={selectedCount === 0} onClick={clearMap}>
								<Trash2 className="size-3.5" /> 清除上图
							</Button>
						</div>
					</div>
					<div className="relative min-h-[360px] flex-1">
						<GisMap
							features={features}
							featuresVersion={featuresVersion}
							selectedKey={detailTarget ? gisFeatureKey(detailTarget.kind, detailTarget.id) : null}
							onSelectFeature={(kind, id) => {
								if (mapEdit) return;
								selectDetail({ kind, id }, false);
							}}
							edit={mapEdit}
							onPickPoint={(lng, lat) => handleMapEditChange({ lng, lat })}
							onAddPolygonPoint={(lng, lat) =>
								setMapEdit((previous) => (previous ? { ...previous, ring: [...previous.ring, [lng, lat]] } : previous))
							}
							onMovePolygonVertex={(index, lng, lat) =>
								setMapEdit((previous) =>
									previous
										? {
												...previous,
												ring: previous.ring.map((point, pointIndex) => (pointIndex === index ? [lng, lat] : point)),
											}
										: previous,
								)
							}
							onSelectEditPart={handleSelectEditPart}
							fitRequest={fitRequest}
						/>
						<div className="pointer-events-none absolute bottom-3 left-3 z-[400] flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md border border-border bg-card/90 px-2 py-1.5 text-[11px] text-muted-foreground shadow-xs backdrop-blur-xs">
							{LEGEND.map((item) => (
								<span key={item.label} className="inline-flex items-center gap-1">
									<span className={cn("size-2 rounded-full", GIS_TONE_CLASS[item.tone])} />
									{item.label}
								</span>
							))}
						</div>
					</div>
				</Card>

				{detailTarget ? (
					<Card
						className={cn(
							"flex min-h-0 min-w-0 flex-col overflow-hidden p-0",
							"max-xl:fixed max-xl:top-20 max-xl:right-4 max-xl:bottom-4 max-xl:z-40 max-xl:w-[min(360px,calc(100vw-2rem))] max-xl:shadow-lg",
						)}
					>
						<GisDetailPanel
							key={`${detailTarget.kind}:${detailTarget.id}`}
							target={detailTarget}
							mapEdit={mapEdit}
							onStartEdit={handleStartEdit}
							onStopEdit={() => setMapEdit(null)}
							onMapEditChange={handleMapEditChange}
							onStartPolygon={handleStartPolygon}
							onStartNewPolygon={handleStartNewPolygon}
							onSelectEditPart={handleSelectEditPart}
							onDeletePart={handleDeletePart}
							onFinishPolygon={handleFinishPolygon}
							onUndoRing={() =>
								setMapEdit((previous) => (previous ? { ...previous, ring: previous.ring.slice(0, -1) } : previous))
							}
							onClearGeometry={() =>
								setMapEdit((previous) =>
									previous ? { ...previous, geometry: "", mode: "view", ring: [], partIndex: 0 } : previous,
								)
							}
							onLocate={(target) => {
								const added = !selected[target.kind].has(target.id);
								if (added) {
									setSelected((previous) => {
										const next = new Set(previous[target.kind]);
										next.add(target.id);
										return { ...previous, [target.kind]: next };
									});
									setSelectionRev((value) => value + 1);
								}
								requestFit(target.kind, target.id);
							}}
							onDeleted={handleDeleted}
							onSaved={refreshAll}
							onClose={() => {
								setDetailTarget(null);
								setMapEdit(null);
							}}
						/>
					</Card>
				) : null}
			</div>
		</PageFrame>
	);
}
