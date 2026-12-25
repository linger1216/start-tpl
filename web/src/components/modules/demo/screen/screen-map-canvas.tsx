import * as L from "leaflet";
import { useCallback, useEffect, useRef } from "react";
import "leaflet/dist/leaflet.css";

import type { ScreenScatterLayer, ScreenScatterPoint } from "./data";

const TILE_URL = "https://webrd0{s}.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=8&x={x}&y={y}&z={z}";
const MAP_CENTER: [number, number] = [31.08, 121.51];
const MAP_ZOOM = 13;
const CLUSTER_RADIUS = 46;
const CLUSTER_MAX_ZOOM = 17;

type ScatterCluster = {
	x: number;
	y: number;
	weight: number;
	points: ScreenScatterPoint[];
};

function stopLeafletEvent(event: L.LeafletEvent) {
	const native = (event as unknown as { originalEvent?: Event }).originalEvent;
	if (native) L.DomEvent.stopPropagation(native);
}

function formatClusterCount(count: number) {
	if (count >= 10000) return `${(count / 10000).toFixed(1)}万`;
	return count.toLocaleString("zh-CN");
}

function buildClusters(map: L.Map, points: ScreenScatterPoint[]): ScatterCluster[] {
	const zoom = map.getZoom();
	const bounds = map.getBounds().pad(0.25);
	const clusters: ScatterCluster[] = [];
	const buckets = new Map<string, number[]>();
	for (const point of points) {
		const latlng = L.latLng(point.lat, point.lng);
		if (!bounds.contains(latlng)) continue;
		const projected = map.project(latlng, zoom);
		const cellX = Math.floor(projected.x / CLUSTER_RADIUS);
		const cellY = Math.floor(projected.y / CLUSTER_RADIUS);
		let found = -1;
		outer: for (let dx = -1; dx <= 1; dx += 1) {
			for (let dy = -1; dy <= 1; dy += 1) {
				const indexes = buckets.get(`${cellX + dx}:${cellY + dy}`);
				if (!indexes) continue;
				for (const index of indexes) {
					const cluster = clusters[index];
					if (Math.hypot(cluster.x - projected.x, cluster.y - projected.y) <= CLUSTER_RADIUS) {
						found = index;
						break outer;
					}
				}
			}
		}
		if (found >= 0) {
			const cluster = clusters[found];
			const previousWeight = cluster.weight;
			cluster.weight += point.weight;
			cluster.x = (cluster.x * previousWeight + projected.x * point.weight) / cluster.weight;
			cluster.y = (cluster.y * previousWeight + projected.y * point.weight) / cluster.weight;
			cluster.points.push(point);
		} else {
			const index = clusters.length;
			clusters.push({
				x: projected.x,
				y: projected.y,
				weight: point.weight,
				points: [point],
			});
			const key = `${cellX}:${cellY}`;
			const existing = buckets.get(key);
			if (existing) existing.push(index);
			else buckets.set(key, [index]);
		}
	}
	return clusters;
}

export function ScreenMapCanvas({
	points,
	layer,
	resetKey,
	onSelectPoint,
	onSelectCluster,
}: {
	points: ScreenScatterPoint[];
	layer: ScreenScatterLayer | null;
	resetKey: number;
	onSelectPoint: (point: ScreenScatterPoint) => void;
	onSelectCluster: (points: ScreenScatterPoint[]) => void;
}) {
	const elementRef = useRef<HTMLDivElement | null>(null);
	const mapRef = useRef<L.Map | null>(null);
	const groupRef = useRef<L.LayerGroup | null>(null);
	const pointsRef = useRef(points);
	const layerRef = useRef(layer);
	const onSelectPointRef = useRef(onSelectPoint);
	const onSelectClusterRef = useRef(onSelectCluster);
	onSelectPointRef.current = onSelectPoint;
	onSelectClusterRef.current = onSelectCluster;

	const renderScatterLayer = useCallback(() => {
		const map = mapRef.current;
		const group = groupRef.current;
		if (!map || !group) return;
		group.clearLayers();
		const activeLayer = layerRef.current;
		if (!activeLayer) return;
		const clusters = buildClusters(map, pointsRef.current);
		const zoom = map.getZoom();
		if (elementRef.current) {
			elementRef.current.dataset.scatterZoom = String(zoom);
			elementRef.current.dataset.scatterMarkers = String(clusters.length);
		}
		for (const cluster of clusters) {
			if (cluster.points.length === 1) {
				const point = cluster.points[0];
				const icon = L.divIcon({
					className: "dv-screen-scatter-marker-wrap",
					html: `<span class="dv-screen-scatter-point" data-layer="${point.layer}"></span>`,
					iconSize: [22, 22],
					iconAnchor: [11, 11],
				});
				const marker = L.marker([point.lat, point.lng], { icon, keyboard: false });
				marker.bindTooltip(point.name, {
					direction: "top",
					offset: [0, -8],
					className: "dv-screen-scatter-tooltip",
				});
				marker.on("click", (event) => {
					stopLeafletEvent(event);
					onSelectPointRef.current(point);
				});
				marker.addTo(group);
				continue;
			}
			const center = map.unproject(L.point(cluster.x, cluster.y), zoom);
			const count = formatClusterCount(cluster.weight);
			const size = cluster.weight < 10 ? 32 : cluster.weight < 100 ? 38 : cluster.weight < 1000 ? 44 : 50;
			const icon = L.divIcon({
				className: "dv-screen-scatter-cluster-wrap",
				html: `<span class="dv-screen-scatter-cluster" style="width:${size}px;height:${size}px"><b>${count}</b></span>`,
				iconSize: [size, size],
				iconAnchor: [size / 2, size / 2],
			});
			const marker = L.marker(center, { icon, keyboard: false });
			marker.bindTooltip(`聚合点位 ${count} · 点击放大`, {
				direction: "top",
				offset: [0, -8],
				className: "dv-screen-scatter-tooltip",
			});
			marker.on("click", (event) => {
				stopLeafletEvent(event);
				const bounds = L.latLngBounds(cluster.points.map((point) => L.latLng(point.lat, point.lng)));
				const tiny = !bounds.isValid() || bounds.getNorthEast().equals(bounds.getSouthWest());
				if (zoom >= CLUSTER_MAX_ZOOM || tiny) {
					onSelectClusterRef.current(cluster.points);
					return;
				}
				map.fitBounds(bounds, { padding: [80, 80], maxZoom: CLUSTER_MAX_ZOOM, animate: true });
			});
			marker.addTo(group);
		}
	}, []);

	useEffect(() => {
		const element = elementRef.current;
		if (!element) return;
		const map = L.map(element, {
			preferCanvas: true,
			zoomControl: true,
			attributionControl: true,
			minZoom: 10,
			maxZoom: 19,
		}).setView(MAP_CENTER, MAP_ZOOM);
		L.tileLayer(TILE_URL, {
			subdomains: ["1", "2", "3", "4"],
			attribution: "© 高德地图",
			maxNativeZoom: 18,
			maxZoom: 19,
		}).addTo(map);
		const group = L.layerGroup().addTo(map);
		mapRef.current = map;
		groupRef.current = group;
		const handleMove = () => renderScatterLayer();
		map.on("moveend zoomend", handleMove);
		const observer = new ResizeObserver(() => {
			map.invalidateSize();
			renderScatterLayer();
		});
		observer.observe(element);
		map.whenReady(() => {
			map.invalidateSize();
			renderScatterLayer();
		});
		return () => {
			observer.disconnect();
			map.off("moveend zoomend", handleMove);
			groupRef.current = null;
			mapRef.current = null;
			map.remove();
		};
	}, [renderScatterLayer]);

	useEffect(() => {
		pointsRef.current = points;
		layerRef.current = layer;
		renderScatterLayer();
	}, [points, layer, renderScatterLayer]);

	useEffect(() => {
		if (!resetKey) return;
		const map = mapRef.current;
		if (!map) return;
		map.setView(MAP_CENTER, MAP_ZOOM, { animate: false });
		renderScatterLayer();
	}, [resetKey, renderScatterLayer]);

	return (
		<div className="dv-screen-map-canvas">
			<div ref={elementRef} className="size-full" />
		</div>
	);
}
