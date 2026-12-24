import * as L from "leaflet";
import { useEffect, useRef, useState } from "react";
import "leaflet/dist/leaflet.css";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import type { SubjectGeometryLayer } from "#/lib/api/data-system";
import { gcj02ToWgs84, type MapPolygon, wgs84ToGcj02 } from "#/lib/geo";
import { cn } from "#/lib/utils";

/**
 * 主体档案的地图:详情页看位置与上层面,编辑档案时选点、画面改面。
 *
 * 底图用高德栅格瓦片(GCJ-02),档案里的经纬度与 WKT 是 WGS-84,
 * 画上去之前转 GCJ-02,地图上点选/落点再转回 WGS-84,双向往返都在 `#/lib/geo`。
 */

const TILE_URL = "https://webrd0{s}.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=8&x={x}&y={y}&z={z}";
const DEFAULT_CENTER: [number, number] = [31.09, 121.49];

/** 上层面按类型分色:小区 teal、片区网格 violet、责任网格 amber(都是现有 token 色相)。 */
const LAYER_TONE: Record<string, { colorVar: string; dot: string }> = {
	community: { colorVar: "--hue-teal", dot: "bg-hue-teal" },
	grid_area: { colorVar: "--hue-violet", dot: "bg-hue-violet" },
	grid_owner: { colorVar: "--hue-amber", dot: "bg-hue-amber" },
};

const FALLBACK_TONE = { colorVar: "--hue-sky", dot: "bg-hue-sky" };

/** 图例圆点的 class(和地图上的面用同一套色相)。 */
export function subjectLayerDotClass(subjectType: string) {
	return (LAYER_TONE[subjectType] ?? FALLBACK_TONE).dot;
}

export type SubjectMapEditable = {
	/** 地图选点:点击地图后拿到 WGS-84 经纬度。 */
	onPickPoint?: (point: { lng: number; lat: number }) => void;
	/** 画面/改面:提交后拿到面;`null` 表示清除边界。 */
	onFaceChange?: (polygons: MapPolygon[] | null) => void;
};

type SubjectMapProps = {
	point?: { lng: number; lat: number } | null;
	face?: { polygons: MapPolygon[] } | null;
	layers?: SubjectGeometryLayer[];
	editable?: SubjectMapEditable;
	/** 换档案才重新适配视野;编辑中改了点位/面不跟着跳。 */
	fitKey: string;
	layerLabel?: (subjectType: string) => string;
	onOpenLayer?: (layer: SubjectGeometryLayer) => void;
	className?: string;
};

type MapPalette = {
	own: string;
	surface: string;
	layers: Record<string, string>;
};

let colorProbe: CanvasRenderingContext2D | null | undefined;

/** 把 CSS token(oklch / color-mix)交给 canvas 归一成可稳定消费的颜色值。 */
function normalizeColor(raw: string): string {
	if (!raw || typeof document === "undefined") return raw;
	if (colorProbe === undefined) colorProbe = document.createElement("canvas").getContext("2d");
	if (!colorProbe) return raw;
	colorProbe.fillStyle = "#000000";
	colorProbe.fillStyle = raw;
	const resolved = colorProbe.fillStyle;
	return typeof resolved === "string" && resolved !== "#000000" ? resolved : raw;
}

function readMapPalette(): MapPalette {
	if (typeof document === "undefined") {
		return { own: "#1e40af", surface: "#ffffff", layers: {} };
	}
	const style = getComputedStyle(document.documentElement);
	const read = (name: string) => normalizeColor(style.getPropertyValue(name).trim());
	const layers: Record<string, string> = {};
	for (const [type, tone] of Object.entries(LAYER_TONE)) layers[type] = read(tone.colorVar);
	return { own: read("--hue-blue"), surface: read("--paper-raised"), layers };
}

function layerColor(palette: MapPalette, subjectType: string) {
	return palette.layers[subjectType] || normalizeColor("#0369a1");
}

/** 档案坐标(WGS-84)→ 地图坐标(GCJ-02,Leaflet 的 [lat, lng])。 */
function toDisplay(lng: number, lat: number): [number, number] {
	const [gLng, gLat] = wgs84ToGcj02(lng, lat);
	return [gLat, gLng];
}

function polygonLatLngs(polygon: MapPolygon): [number, number][][] {
	return [polygon.outer, ...polygon.holes].map((ring) => ring.map(([lng, lat]) => toDisplay(lng, lat)));
}

/** 环去掉首尾重复的闭合点,变成可拖拽的顶点数组。 */
function openRing(ring: number[][]): number[][] {
	if (ring.length > 1) {
		const first = ring[0];
		const last = ring[ring.length - 1];
		if (first[0] === last[0] && first[1] === last[1]) return ring.slice(0, -1).map(([lng, lat]) => [lng, lat]);
	}
	return ring.map(([lng, lat]) => [lng, lat]);
}

function vertexIcon(color: string, surface: string) {
	return L.divIcon({
		className: "",
		html: `<span style="display:block;width:12px;height:12px;border-radius:9999px;border:2px solid ${surface};background:${color};box-shadow:0 0 0 1px ${color}"></span>`,
		iconSize: [12, 12],
		iconAnchor: [6, 6],
	});
}

export function SubjectMap({
	point,
	face,
	layers,
	editable,
	fitKey,
	layerLabel,
	onOpenLayer,
	className,
}: SubjectMapProps) {
	const elementRef = useRef<HTMLDivElement | null>(null);
	const mapRef = useRef<L.Map | null>(null);
	const geometryGroupRef = useRef<L.LayerGroup | null>(null);
	const draftGroupRef = useRef<L.LayerGroup | null>(null);
	const fittedKeyRef = useRef<string | null>(null);
	const [ready, setReady] = useState(false);
	const [mode, setMode] = useState<"view" | "point" | "face">("view");
	const [draftRing, setDraftRing] = useState<number[][]>([]);

	// 事件回调与当前模式放在 ref 里:地图事件只绑定一次,不随每次渲染重绑。
	const interactiveRef = useRef({ mode, editable, onOpenLayer, layerLabel });
	interactiveRef.current = { mode, editable, onOpenLayer, layerLabel };

	useEffect(() => {
		const element = elementRef.current;
		if (!element) return;
		const map = L.map(element, { preferCanvas: true, zoomControl: true }).setView(DEFAULT_CENTER, 12);
		L.tileLayer(TILE_URL, {
			subdomains: ["1", "2", "3", "4"],
			attribution: "© 高德地图",
			maxZoom: 18,
		}).addTo(map);
		geometryGroupRef.current = L.layerGroup().addTo(map);
		draftGroupRef.current = L.layerGroup().addTo(map);
		map.on("click", (event: L.LeafletMouseEvent) => {
			const handlers = interactiveRef.current;
			if (!handlers.editable) return;
			const [lng, lat] = gcj02ToWgs84(event.latlng.lng, event.latlng.lat);
			if (handlers.mode === "point") {
				handlers.editable.onPickPoint?.({ lng, lat });
			} else if (handlers.mode === "face") {
				setDraftRing((previous) => [...previous, [lng, lat]]);
			}
		});
		mapRef.current = map;
		setReady(true);
		map.whenReady(() => map.invalidateSize());
		const observer = new ResizeObserver(() => map.invalidateSize());
		observer.observe(element);
		return () => {
			observer.disconnect();
			geometryGroupRef.current = null;
			draftGroupRef.current = null;
			mapRef.current = null;
			setReady(false);
			map.remove();
		};
	}, []);

	// 画自己的点/面与上层面。
	useEffect(() => {
		const map = mapRef.current;
		const group = geometryGroupRef.current;
		if (!ready || !map || !group) return;
		group.clearLayers();
		const palette = readMapPalette();
		// ownBounds 是档案自己的点/面;上层面(小区、网格)通常比档案大得多,
		// 取景以档案自己为准,只有档案自己没有几何时才退到上层面取景。
		const ownBounds = L.latLngBounds([]);
		const layerBounds = L.latLngBounds([]);
		const layerLabelOf = (subjectType: string) => interactiveRef.current.layerLabel?.(subjectType) || subjectType;

		// 上层面:后端按面积从小到大排,倒过来画,小面压在示意图上层。
		for (const layer of [...(layers ?? [])].reverse()) {
			const color = layerColor(palette, layer.subjectType);
			for (const polygon of layer.face.polygons) {
				const shape = L.polygon(polygonLatLngs(polygon), {
					color,
					weight: 1.5,
					opacity: 0.9,
					fillColor: color,
					fillOpacity: 0.06,
				});
				shape.addTo(group);
				shape.bindTooltip(`${layerLabelOf(layer.subjectType)} · ${layer.name}`, { sticky: true });
				const target = layer;
				shape.on("click", () => interactiveRef.current.onOpenLayer?.(target));
				layerBounds.extend(shape.getBounds());
			}
		}
		for (const polygon of face?.polygons ?? []) {
			const shape = L.polygon(polygonLatLngs(polygon), {
				color: palette.own,
				weight: 2,
				opacity: 1,
				fillColor: palette.own,
				fillOpacity: 0.16,
			});
			shape.addTo(group);
			ownBounds.extend(shape.getBounds());
		}
		if (point) {
			const latlng = toDisplay(point.lng, point.lat);
			L.circleMarker(latlng, {
				radius: 6,
				color: palette.surface,
				weight: 2,
				fillColor: palette.own,
				fillOpacity: 1,
			}).addTo(group);
			ownBounds.extend(latlng);
		}
		// 一份档案只取景一次:之后编辑时选点/改面不跟着跳视野。
		const bounds = ownBounds.isValid() ? ownBounds : layerBounds;
		if (fittedKeyRef.current !== fitKey) {
			fittedKeyRef.current = fitKey;
			if (bounds.isValid()) map.fitBounds(bounds, { padding: [24, 24], maxZoom: 17 });
		}
	}, [ready, point, face, layers, fitKey]);

	// 画面模式:草稿面 + 可拖拽的顶点(拖动即改面)。
	useEffect(() => {
		const map = mapRef.current;
		const group = draftGroupRef.current;
		if (!ready || !map || !group) return;
		group.clearLayers();
		if (mode !== "face") return;
		const palette = readMapPalette();
		const latlngs = draftRing.map(([lng, lat]) => toDisplay(lng, lat));
		if (latlngs.length >= 3) {
			L.polygon(latlngs, {
				color: palette.own,
				weight: 2,
				dashArray: "5 4",
				fillColor: palette.own,
				fillOpacity: 0.1,
			}).addTo(group);
		} else if (latlngs.length === 2) {
			L.polyline(latlngs, { color: palette.own, weight: 2, dashArray: "5 4" }).addTo(group);
		}
		latlngs.forEach((latlng, index) => {
			const marker = L.marker(latlng, {
				draggable: true,
				icon: vertexIcon(palette.own, palette.surface),
			}).addTo(group);
			marker.on("dragend", () => {
				const position = marker.getLatLng();
				const [lng, lat] = gcj02ToWgs84(position.lng, position.lat);
				setDraftRing((previous) => previous.map((item, itemIndex) => (itemIndex === index ? [lng, lat] : item)));
			});
		});
	}, [ready, mode, draftRing]);

	function startFace() {
		const firstOuter = face?.polygons?.[0]?.outer;
		setDraftRing(firstOuter ? openRing(firstOuter) : []);
		setMode("face");
	}
	function cancelFace() {
		setDraftRing([]);
		setMode("view");
	}
	function finishFace() {
		if (draftRing.length < 3) return;
		// 只改第一个面的外环:原本的洞与其余面原样保留,免得改一笔丢掉多面/洞。
		const existing = face?.polygons ?? [];
		const [first, ...rest] = existing;
		editable?.onFaceChange?.([{ outer: draftRing, holes: first?.holes ?? [] }, ...rest]);
		setDraftRing([]);
		setMode("view");
	}

	const canPickPoint = Boolean(editable?.onPickPoint);
	const canEditFace = Boolean(editable?.onFaceChange);
	const hint =
		mode === "point"
			? "点击地图选择点位,写回经纬度字段。"
			: mode === "face"
				? "依次点击地图落点,拖动圆点可微调;至少 3 个点后点「完成面」写回边界字段。"
				: "";

	return (
		<div className="space-y-2">
			{editable ? (
				<div className="flex flex-wrap items-center gap-2">
					{canPickPoint ? (
						<Button
							type="button"
							size="xs"
							variant={mode === "point" ? "default" : "outline"}
							onClick={() => {
								setDraftRing([]);
								setMode(mode === "point" ? "view" : "point");
							}}
						>
							{mode === "point" ? "结束选点" : "地图选点"}
						</Button>
					) : null}
					{canEditFace ? (
						mode === "face" ? (
							<>
								<Button type="button" size="xs" disabled={draftRing.length < 3} onClick={finishFace}>
									完成面
								</Button>
								<ActionButton
									disabled={draftRing.length === 0}
									onClick={() => setDraftRing((previous) => previous.slice(0, -1))}
								>
									撤销上一点
								</ActionButton>
								<ActionButton onClick={cancelFace}>取消画面</ActionButton>
							</>
						) : (
							<>
								<Button type="button" size="xs" variant="outline" onClick={startFace}>
									标注面
								</Button>
								{face?.polygons?.length ? (
									<ActionButton tone="danger" onClick={() => editable?.onFaceChange?.(null)}>
										清除面
									</ActionButton>
								) : null}
							</>
						)
					) : null}
					{hint ? <span className="text-xs text-muted-foreground">{hint}</span> : null}
				</div>
			) : null}
			{/* 外层只管尺寸与样式;Leaflet 会往容器上加自己的 class,不能和 React 控制的 className 抢同一个节点。 */}
			<div
				className={cn(
					"w-full overflow-hidden rounded-md border border-border",
					mode !== "view" && "cursor-crosshair",
					className,
				)}
			>
				<div ref={elementRef} className="size-full" />
			</div>
		</div>
	);
}
