import { LocateFixed, MapPinned, X } from "lucide-react";
import { type CSSProperties, type ReactNode, useEffect, useState } from "react";

import type { ThemePalette } from "#/lib/theme-palette";
import { cn } from "#/lib/utils";
import { SCREEN_SCATTER_LAYERS, SCREEN_SCATTER_POINTS, type ScreenScatterLayer, type ScreenScatterPoint } from "./data";
import { ScreenMapCanvas } from "./screen-map-canvas";

const LAYER_COLOR_KEY: Record<ScreenScatterLayer, keyof ThemePalette> = {
	dutyGrids: "sky",
	fireGrids: "orange",
	communities: "teal",
	buildings: "amber",
};

const EMPTY_POINTS: ScreenScatterPoint[] = [];

function layerLabel(layer: ScreenScatterLayer) {
	return SCREEN_SCATTER_LAYERS.find((item) => item.key === layer)?.label ?? "撒点";
}

function pointIndex(point: ScreenScatterPoint) {
	return Math.max(0, Number(point.id.split("-")[1]) - 1) || 0;
}

function buildPointMeta(point: ScreenScatterPoint) {
	const index = pointIndex(point);
	const base = [
		{ label: "点位类型", value: layerLabel(point.layer) },
		{ label: "所属片区", value: point.area },
	];
	if (point.layer === "dutyGrids") {
		return [
			...base,
			{ label: "今日事件", value: `${8 + (index % 27)} 件` },
			{ label: "按期办结率", value: `${(91 + (index % 78) / 10).toFixed(1)}%` },
			{ label: "网格员", value: `${1 + (index % 3)} 人` },
			{ label: "当前状态", value: point.status },
		];
	}
	if (point.layer === "fireGrids") {
		return [
			...base,
			{ label: "重点点位", value: `${4 + (index % 8)} 处` },
			{ label: "消防通道", value: "畅通" },
			{ label: "巡查力量", value: `${2 + (index % 3)} 人` },
			{ label: "当前状态", value: point.status },
		];
	}
	if (point.layer === "communities") {
		return [
			...base,
			{ label: "楼栋数量", value: `${8 + (index % 38)} 栋` },
			{ label: "常住人口", value: `${(1200 + (index % 70) * 90).toLocaleString("zh-CN")} 人` },
			{ label: "今日事件", value: `${index % 9} 件` },
			{ label: "当前状态", value: point.status },
		];
	}
	return [
		...base,
		{ label: "代表楼栋", value: `${point.weight} 栋` },
		{ label: "入住率", value: `${82 + (index % 17)}%` },
		{ label: "设备在线率", value: `${96 + (index % 39) / 10}%` },
		{ label: "当前状态", value: point.status },
	];
}

export function ScreenMap({ palette, variant }: { palette: ThemePalette; variant: "1920" | "3840" }) {
	const [activeLayer, setActiveLayer] = useState<ScreenScatterLayer | null>("dutyGrids");
	const [selectedPoint, setSelectedPoint] = useState<ScreenScatterPoint | null>(null);
	const [clusterPoints, setClusterPoints] = useState<ScreenScatterPoint[] | null>(null);
	const [resetKey, setResetKey] = useState(0);
	const points = activeLayer ? SCREEN_SCATTER_POINTS[activeLayer] : EMPTY_POINTS;
	const activeMeta = SCREEN_SCATTER_LAYERS.find((item) => item.key === activeLayer);
	const layerColor = activeLayer ? palette[LAYER_COLOR_KEY[activeLayer]] : palette.sky;

	useEffect(() => {
		if (!selectedPoint && !clusterPoints) return;
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.key === "Escape") {
				setSelectedPoint(null);
				setClusterPoints(null);
			}
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [selectedPoint, clusterPoints]);

	function handleLayerClick(layer: ScreenScatterLayer) {
		setActiveLayer((current) => (current === layer ? null : layer));
		setSelectedPoint(null);
		setClusterPoints(null);
	}

	function handleResetView() {
		setResetKey((value) => value + 1);
		setSelectedPoint(null);
		setClusterPoints(null);
	}

	return (
		<div
			className={cn("dv-screen-map", variant === "3840" && "is-3840")}
			style={{ "--scatter-color": layerColor } as CSSProperties}
		>
			<ScreenMapCanvas
				points={points}
				layer={activeLayer}
				resetKey={resetKey}
				onSelectPoint={setSelectedPoint}
				onSelectCluster={(cluster) => {
					setSelectedPoint(null);
					setClusterPoints(cluster);
				}}
			/>

			<div className="dv-screen-map-top">
				<div className="dv-screen-map-heading">
					<span className="dv-screen-map-eyebrow">FOCUS AREA · 浦锦街道</span>
					<strong>
						<MapPinned aria-hidden="true" />
						空间运行态势
					</strong>
				</div>
				<div className="dv-screen-map-chips">
					{SCREEN_SCATTER_LAYERS.map((layer) => (
						<button
							key={layer.key}
							type="button"
							aria-pressed={activeLayer === layer.key}
							className={cn("dv-screen-map-chip", activeLayer === layer.key && "is-active")}
							onClick={() => handleLayerClick(layer.key)}
						>
							<span>{layer.label}</span>
							<b>{layer.count.toLocaleString("zh-CN")}</b>
						</button>
					))}
				</div>
			</div>

			<div className="dv-screen-map-bottom">
				<div className="dv-screen-map-legend">
					<span className="dv-screen-map-legend-label">
						<i />
						{activeLayer ? `${layerLabel(activeLayer)}撒点` : "未选择撒点图层"}
					</span>
					<span className="dv-screen-map-hint">{activeLayer ? activeMeta?.hint : "点击右上角数字切换撒点图层"}</span>
					<span className="dv-screen-map-hint">点击散点看详情 · 点击聚合数字放大</span>
				</div>
				<button type="button" className="dv-screen-map-reset" onClick={handleResetView}>
					<LocateFixed aria-hidden="true" />
					复位视野
				</button>
			</div>

			{selectedPoint ? <ScatterPointDialog point={selectedPoint} onClose={() => setSelectedPoint(null)} /> : null}
			{clusterPoints ? (
				<ScatterClusterDialog
					points={clusterPoints}
					onSelectPoint={(point) => {
						setClusterPoints(null);
						setSelectedPoint(point);
					}}
					onClose={() => setClusterPoints(null)}
				/>
			) : null}
		</div>
	);
}

function MapDialogFrame({
	eyebrow,
	title,
	closeLabel,
	onClose,
	className,
	footer,
	children,
}: {
	eyebrow: string;
	title: string;
	closeLabel: string;
	onClose: () => void;
	className?: string;
	footer: ReactNode;
	children: ReactNode;
}) {
	return (
		// biome-ignore lint/a11y/noStaticElementInteractions: 点击遮罩关闭是大屏撒点弹窗交互
		// biome-ignore lint/a11y/useKeyWithClickEvents: 遮罩点击关闭，键盘 Esc 已由父级监听
		<div className="dv-screen-map-dialog-backdrop" onClick={onClose}>
			{/* biome-ignore lint/a11y/useKeyWithClickEvents: 阻止弹窗内容点击冒泡到遮罩 */}
			<section
				className={cn("dv-screen-map-dialog", className)}
				role="dialog"
				aria-modal="true"
				aria-label={title}
				onClick={(event) => event.stopPropagation()}
			>
				<header className="dv-screen-map-dialog-head">
					<div>
						<span className="dv-screen-map-dialog-eyebrow">{eyebrow}</span>
						<h3>{title}</h3>
					</div>
					<button type="button" className="dv-screen-map-dialog-close" aria-label={closeLabel} onClick={onClose}>
						<X aria-hidden="true" />
					</button>
				</header>
				{children}
				<footer className="dv-screen-map-dialog-foot">{footer}</footer>
			</section>
		</div>
	);
}

function ScatterPointDialog({ point, onClose }: { point: ScreenScatterPoint; onClose: () => void }) {
	return (
		<MapDialogFrame
			eyebrow={`SCATTER DETAIL · ${layerLabel(point.layer)}`}
			title={point.name}
			closeLabel="关闭详情弹窗"
			onClose={onClose}
			footer={
				<>
					<span className="dv-screen-map-dialog-status">
						<i />
						实时监测中
					</span>
					<span>{point.layer === "buildings" ? `代表楼栋 ${point.weight} 栋` : `点位编号 ${point.id}`}</span>
				</>
			}
		>
			<div className="dv-screen-map-dialog-grid">
				{buildPointMeta(point).map((field) => (
					<div key={field.label} className="dv-screen-map-dialog-field">
						<span>{field.label}</span>
						<strong>{field.value}</strong>
					</div>
				))}
			</div>
			<p className="dv-screen-map-dialog-desc">
				点位位于 {point.area}，坐标 {point.lng.toFixed(4)}, {point.lat.toFixed(4)}；已纳入浦锦街道
				{layerLabel(point.layer)}实时监测，支持点击聚合点位继续放大查看周边散点。
			</p>
		</MapDialogFrame>
	);
}

function ScatterClusterDialog({
	points,
	onSelectPoint,
	onClose,
}: {
	points: ScreenScatterPoint[];
	onSelectPoint: (point: ScreenScatterPoint) => void;
	onClose: () => void;
}) {
	const first = points[0];
	return (
		<MapDialogFrame
			eyebrow={`CLUSTER LIST · ${first ? layerLabel(first.layer) : "撒点"}`}
			title={`聚合点位 · ${points.length} 个`}
			closeLabel="关闭聚合弹窗"
			onClose={onClose}
			className="is-cluster"
			footer={
				<>
					<span className="dv-screen-map-dialog-status">
						<i />
						点击点位查看详情
					</span>
					<span>聚合 {points.length} 个点位</span>
				</>
			}
		>
			<div className="dv-screen-map-cluster-list">
				{points.slice(0, 24).map((point) => (
					<button
						key={point.id}
						type="button"
						className="dv-screen-map-cluster-row"
						onClick={() => onSelectPoint(point)}
					>
						<span>{point.name}</span>
						<small>{point.area}</small>
						<b>{point.status}</b>
					</button>
				))}
			</div>
		</MapDialogFrame>
	);
}
