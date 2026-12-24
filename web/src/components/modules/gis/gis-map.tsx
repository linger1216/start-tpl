import * as L from "leaflet";
import { useEffect, useRef, useState } from "react";
import "leaflet/dist/leaflet.css";

import type { GisKind } from "#/lib/api/gis";
import { gcj02ToWgs84, parseBoundaryPolygons, wgs84ToGcj02 } from "#/lib/geo";
import { cn } from "#/lib/utils";
import type { GisFitRequest, GisMapEditState, GisMapFeature, GisTone } from "./types";
import { gisFeatureKey } from "./types";

const TILE_URL = "https://webrd0{s}.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=8&x={x}&y={y}&z={z}";
const DEFAULT_CENTER: [number, number] = [31.11, 121.39];

type Palette = Record<GisTone, string> & { surface: string; ink: string };

function normalizeColor(raw: string): string {
	if (!raw || typeof document === "undefined") return raw;
	const canvas = document.createElement("canvas").getContext("2d");
	if (!canvas) return raw;
	canvas.fillStyle = "#000000";
	canvas.fillStyle = raw;
	const resolved = canvas.fillStyle;
	return typeof resolved === "string" && resolved !== "#000000" ? resolved : raw;
}

function readPalette(): Palette {
	if (typeof document === "undefined") {
		return {
			blue: "#1e40af",
			violet: "#6d28d9",
			teal: "#0f766e",
			amber: "#b45309",
			rose: "#be123c",
			emerald: "#047857",
			sky: "#0369a1",
			orange: "#c2410c",
			surface: "#ffffff",
			ink: "#17191e",
		};
	}
	const style = getComputedStyle(document.documentElement);
	const read = (name: string) => normalizeColor(style.getPropertyValue(name).trim());
	return {
		blue: read("--hue-blue"),
		violet: read("--hue-violet"),
		teal: read("--hue-teal"),
		amber: read("--hue-amber"),
		rose: read("--hue-rose"),
		emerald: read("--hue-emerald"),
		sky: read("--hue-sky"),
		orange: read("--hue-orange"),
		surface: read("--paper-raised"),
		ink: read("--ink"),
	};
}

function toDisplay(lng: number, lat: number): [number, number] {
	const [gLng, gLat] = wgs84ToGcj02(lng, lat);
	return [gLat, gLng];
}

function ringToDisplay(ring: number[][]): [number, number][] {
	return ring.map(([lng, lat]) => toDisplay(lng, lat));
}

function escapeHtml(value: string) {
	return value.replace(/[&<>"']/g, (char) => {
		switch (char) {
			case "&":
				return "&amp;";
			case "<":
				return "&lt;";
			case ">":
				return "&gt;";
			case '"':
				return "&quot;";
			default:
				return "&#39;";
		}
	});
}

function vertexIcon(color: string, surface: string) {
	return L.divIcon({
		className: "",
		html: `<span style="display:block;width:12px;height:12px;border-radius:9999px;border:2px solid ${surface};background:${color};box-shadow:0 0 0 1px ${color}"></span>`,
		iconSize: [12, 12],
		iconAnchor: [6, 6],
	});
}

function featureToneColor(palette: Palette, feature: GisMapFeature) {
	if (feature.tone) return palette[feature.tone];
	if (feature.kind === "grid") return palette.violet;
	if (feature.kind === "community") return palette.teal;
	if (feature.kind === "building") return palette.amber;
	if (feature.kind === "village") return palette.emerald;
	if (feature.exttype === "AOI") return palette.rose;
	if (feature.exttype === "BUILDING") return palette.orange;
	if (feature.exttype === "FLOOR" || feature.exttype === "ROOM") return palette.sky;
	return palette.blue;
}

type GisMapProps = {
	features: GisMapFeature[];
	/** 要素数据版本：页面用它判定是否真的需要重绘，避免编辑拖点时反复清图层。 */
	featuresVersion: string;
	selectedKey?: string | null;
	onSelectFeature?: (kind: GisKind, id: number) => void;
	edit?: GisMapEditState | null;
	onPickPoint?: (lng: number, lat: number) => void;
	onAddPolygonPoint?: (lng: number, lat: number) => void;
	onMovePolygonVertex?: (index: number, lng: number, lat: number) => void;
	/** 编辑多面几何时，点击地图上的某个面切换当前编辑对象。 */
	onSelectEditPart?: (index: number) => void;
	fitRequest?: GisFitRequest | null;
	className?: string;
};

export function GisMap({
	features,
	featuresVersion,
	selectedKey,
	onSelectFeature,
	edit,
	onPickPoint,
	onAddPolygonPoint,
	onMovePolygonVertex,
	onSelectEditPart,
	fitRequest,
	className,
}: GisMapProps) {
	const elementRef = useRef<HTMLDivElement | null>(null);
	const mapRef = useRef<L.Map | null>(null);
	const featureGroupRef = useRef<L.LayerGroup | null>(null);
	const draftGroupRef = useRef<L.LayerGroup | null>(null);
	const lastFitKeyRef = useRef<string | null>(null);
	const lastFitVersionRef = useRef<string | null>(null);
	const [ready, setReady] = useState(false);

	const featuresRef = useRef(features);
	featuresRef.current = features;
	const interactiveRef = useRef({
		edit,
		onSelectFeature,
		onPickPoint,
		onAddPolygonPoint,
		onMovePolygonVertex,
		onSelectEditPart,
	});
	interactiveRef.current = {
		edit,
		onSelectFeature,
		onPickPoint,
		onAddPolygonPoint,
		onMovePolygonVertex,
		onSelectEditPart,
	};

	useEffect(() => {
		const element = elementRef.current;
		if (!element) return;
		const map = L.map(element, { preferCanvas: true, zoomControl: true, maxZoom: 20 }).setView(DEFAULT_CENTER, 11);
		L.tileLayer(TILE_URL, {
			subdomains: ["1", "2", "3", "4"],
			attribution: "© 高德地图",
			maxNativeZoom: 18,
			maxZoom: 20,
		}).addTo(map);
		featureGroupRef.current = L.layerGroup().addTo(map);
		draftGroupRef.current = L.layerGroup().addTo(map);
		map.on("click", (event: L.LeafletMouseEvent) => {
			const activeEdit = interactiveRef.current.edit;
			if (!activeEdit) return;
			const [lng, lat] = gcj02ToWgs84(event.latlng.lng, event.latlng.lat);
			if (activeEdit.mode === "point") interactiveRef.current.onPickPoint?.(lng, lat);
			if (activeEdit.mode === "polygon") interactiveRef.current.onAddPolygonPoint?.(lng, lat);
		});
		mapRef.current = map;
		setReady(true);
		map.whenReady(() => map.invalidateSize());
		const observer = new ResizeObserver(() => map.invalidateSize());
		observer.observe(element);
		return () => {
			observer.disconnect();
			featureGroupRef.current = null;
			draftGroupRef.current = null;
			mapRef.current = null;
			setReady(false);
			map.remove();
		};
	}, []);

	const editingKey = edit ? gisFeatureKey(edit.kind, edit.id) : null;

	// 已勾选要素：面与点按类型分色，点击可直接打开详情。
	useEffect(() => {
		void featuresVersion;
		const map = mapRef.current;
		const group = featureGroupRef.current;
		if (!ready || !map || !group) return;
		group.clearLayers();
		const palette = readPalette();

		for (const feature of featuresRef.current) {
			const key = gisFeatureKey(feature.kind, feature.id);
			if (editingKey && key === editingKey) continue;
			const color = featureToneColor(palette, feature);
			const isSelected = key === selectedKey;
			const polygons = parseBoundaryPolygons(feature.geometry ?? "");
			let drawn = false;
			for (const polygon of polygons) {
				const rings = [polygon.outer, ...polygon.holes].map(ringToDisplay);
				const shape = L.polygon(rings, {
					color,
					weight: isSelected ? 2.8 : 1.5,
					opacity: isSelected ? 1 : 0.88,
					fillColor: color,
					fillOpacity: isSelected ? 0.22 : 0.1,
				});
				shape.addTo(group);
				shape.bindTooltip(escapeHtml(feature.name || `#${feature.id}`), { sticky: true });
				shape.on("click", (event) => {
					L.DomEvent.stopPropagation(event);
					interactiveRef.current.onSelectFeature?.(feature.kind, feature.id);
				});
				drawn = true;
			}
			if (drawn) continue;
			if (feature.lng != null && feature.lat != null && Number.isFinite(feature.lng) && Number.isFinite(feature.lat)) {
				const marker = L.circleMarker(toDisplay(feature.lng, feature.lat), {
					radius: isSelected ? 7 : feature.kind === "poi" ? 4 : 6,
					color: palette.surface,
					weight: isSelected ? 2 : 1,
					fillColor: color,
					fillOpacity: isSelected ? 1 : 0.85,
				});
				marker.addTo(group);
				marker.bindTooltip(escapeHtml(feature.name || `#${feature.id}`), { direction: "top" });
				marker.on("click", (event) => {
					L.DomEvent.stopPropagation(event);
					interactiveRef.current.onSelectFeature?.(feature.kind, feature.id);
				});
			}
		}
	}, [ready, featuresVersion, selectedKey, editingKey]);

	// 编辑态：画出当前草稿面/点与可拖拽顶点。
	useEffect(() => {
		const map = mapRef.current;
		const group = draftGroupRef.current;
		if (!ready || !map || !group) return;
		group.clearLayers();
		if (!edit) return;
		const palette = readPalette();
		const color = palette.blue;

		if (edit.geometry.trim()) {
			for (const [partIndex, polygon] of parseBoundaryPolygons(edit.geometry).entries()) {
				const rings = [polygon.outer, ...polygon.holes].map(ringToDisplay);
				const active = partIndex === edit.partIndex;
				const shape = L.polygon(rings, {
					color,
					weight: active ? 2.8 : 1.6,
					opacity: active ? 1 : 0.55,
					fillColor: color,
					fillOpacity: active ? 0.22 : 0.06,
				});
				shape.addTo(group);
				shape.bindTooltip(`面 ${partIndex + 1}`, { sticky: true });
				if (edit.mode === "view") {
					shape.on("click", (event) => {
						L.DomEvent.stopPropagation(event);
						interactiveRef.current.onSelectEditPart?.(partIndex);
					});
				}
			}
		}
		if (edit.lng != null && edit.lat != null && Number.isFinite(edit.lng) && Number.isFinite(edit.lat)) {
			L.circleMarker(toDisplay(edit.lng, edit.lat), {
				radius: 6,
				color: palette.surface,
				weight: 2,
				fillColor: color,
				fillOpacity: 1,
			}).addTo(group);
		}
		if (edit.mode === "polygon") {
			const latlngs = edit.ring.map(([lng, lat]) => toDisplay(lng, lat));
			if (latlngs.length >= 3) {
				L.polygon(latlngs, {
					color,
					weight: 2,
					dashArray: "5 4",
					fillColor: color,
					fillOpacity: 0.08,
				}).addTo(group);
			} else if (latlngs.length === 2) {
				L.polyline(latlngs, { color, weight: 2, dashArray: "5 4" }).addTo(group);
			}
			latlngs.forEach((latlng, index) => {
				const marker = L.marker(latlng, {
					draggable: true,
					icon: vertexIcon(color, palette.surface),
				}).addTo(group);
				marker.on("dragend", () => {
					const position = marker.getLatLng();
					const [lng, lat] = gcj02ToWgs84(position.lng, position.lat);
					interactiveRef.current.onMovePolygonVertex?.(index, lng, lat);
				});
			});
		}
	}, [ready, edit]);

	// 取景：勾选变化或点「定位」时把视野落到全部/单个要素。
	useEffect(() => {
		void featuresVersion;
		const map = mapRef.current;
		if (!ready || !map || !fitRequest) return;
		if (lastFitKeyRef.current === fitRequest.key && lastFitVersionRef.current === featuresVersion) return;
		const bounds = L.latLngBounds([]);
		const targetKey = fitRequest.kind && fitRequest.id ? gisFeatureKey(fitRequest.kind, fitRequest.id) : null;
		for (const feature of featuresRef.current) {
			const key = gisFeatureKey(feature.kind, feature.id);
			if (targetKey && key !== targetKey) continue;
			const polygons = parseBoundaryPolygons(feature.geometry ?? "");
			for (const polygon of polygons) {
				for (const [lng, lat] of polygon.outer) {
					bounds.extend(toDisplay(lng, lat));
				}
			}
			if (polygons.length === 0 && feature.lng != null && feature.lat != null) {
				if (Number.isFinite(feature.lng) && Number.isFinite(feature.lat)) {
					bounds.extend(toDisplay(feature.lng, feature.lat));
				}
			}
		}
		if (!bounds.isValid()) return;
		lastFitKeyRef.current = fitRequest.key;
		lastFitVersionRef.current = featuresVersion;
		// 楼栋面通常只有几米宽，17 级时只有几个像素；放大到 19 级才能看清单体轮廓。
		map.fitBounds(bounds, { padding: [32, 32], maxZoom: 19 });
	}, [ready, featuresVersion, fitRequest]);

	const editing = edit && (edit.mode === "point" || edit.mode === "polygon");

	return (
		<div className={cn("relative size-full overflow-hidden", editing && "cursor-crosshair", className)}>
			<div ref={elementRef} className="size-full" />
		</div>
	);
}
