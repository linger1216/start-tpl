import "react-grid-layout/css/styles.css";

import { Minus, Plus } from "lucide-react";
import {
	type DragEvent,
	type MouseEvent as ReactMouseEvent,
	useCallback,
	useEffect,
	useMemo,
	useRef,
	useState,
} from "react";
import { GridLayout, getCompactor, type Layout } from "react-grid-layout";
import { createScaledStrategy } from "react-grid-layout/core";
import { GridBackground } from "react-grid-layout/extras";

import { Button } from "#/components/ui/button";
import type { TimeRange } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import {
	type ComponentType,
	DEFAULT_CANVAS_HEIGHT,
	DEFAULT_CANVAS_WIDTH,
	GRID_GAP,
	gridCols,
	gridHeightPx,
	gridRowCount,
	isComponentType,
	type ReportConfig,
	ROW_HEIGHT,
	resolveLayoutOverlaps,
	snapLayout,
} from "./model";
import { ReportComponent } from "./report-component";
import { REPORT_COMPONENT_DRAG_MIME } from "./report-left-panel";
import { A4_PX, orientationFromSize } from "./size";

const SCALE_MIN = 0.25;
const SCALE_MAX = 3;
const SCALE_STEP = 0.1;
const RESIZE_HANDLES = ["se", "s", "e"] as const;
const compactor = getCompactor("vertical", true, true);

function clampScale(value: number): number {
	return Math.min(SCALE_MAX, Math.max(SCALE_MIN, value));
}

function columnWidthOf(width: number, cols: number): number {
	return (width - GRID_GAP[0] * (cols - 1)) / cols;
}

export function ReportCanvas({
	config,
	timeRange,
	selectedIds,
	onLayoutChange,
	onChangeSelection,
	onRemove,
	onDuplicate,
	onDropComponent,
	onPatchData,
}: {
	config: ReportConfig;
	timeRange: TimeRange;
	selectedIds: string[];
	onLayoutChange: (layout: Layout) => void;
	onChangeSelection: (ids: string[]) => void;
	onRemove: (id: string) => void;
	onDuplicate: (id: string) => void;
	onDropComponent?: (type: ComponentType, position: { x: number; y: number }) => void;
	onPatchData?: (componentId: string, recipe: (draft: Record<string, unknown>) => void) => void;
}) {
	const components = config.components;
	const canvasWidth = config.width || DEFAULT_CANVAS_WIDTH;
	const canvasHeight = config.height || DEFAULT_CANVAS_HEIGHT;
	const rowStride = ROW_HEIGHT + GRID_GAP[1];
	const cols = gridCols(canvasWidth);
	const rows = Math.max(gridRowCount(components), Math.ceil(canvasHeight / rowStride));
	const gridLayoutWidth = canvasWidth;
	const gridLayoutHeight = gridHeightPx(rows);

	// ─── A4 分页参考线 (编辑态; 画布坐标系下的页边界 Y 数组) ───
	const pageBreaks = useMemo(() => {
		const orientation = orientationFromSize(canvasWidth, canvasHeight);
		const pagePx = A4_PX[orientation];
		const fitScale = pagePx.width / canvasWidth;
		const step = pagePx.height / fitScale;
		const out: number[] = [];
		for (let y = step; y < gridLayoutHeight - 1; y += step) out.push(y);
		return out;
	}, [canvasWidth, canvasHeight, gridLayoutHeight]);

	// ─── 缩放 ──────────────────────────────────────────
	const [scale, setScale] = useState(1);
	const positionStrategy = useMemo(() => (scale === 1 ? undefined : createScaledStrategy(scale)), [scale]);

	const outerRef = useRef<HTMLDivElement>(null);
	const scaledRef = useRef<HTMLDivElement>(null);
	const [dragging, setDragging] = useState(false);

	const setScaleClamped = useCallback((updater: (previous: number) => number) => {
		setScale((previous) => clampScale(updater(previous)));
	}, []);

	useEffect(() => {
		const handler = (event: WheelEvent) => {
			if (!event.ctrlKey && !event.metaKey) return;
			const canvas = outerRef.current;
			if (!canvas || !canvas.contains(event.target as Node)) return;
			event.preventDefault();
			const factor = Math.exp(-event.deltaY * 0.0025);
			setScale((previous) => clampScale(previous * factor));
		};
		document.addEventListener("wheel", handler, { passive: false });
		return () => document.removeEventListener("wheel", handler);
	}, []);

	// ─── 多选: 框选 + Ctrl+A + Delete ────────────────────
	const [selectRect, setSelectRect] = useState<{ left: number; top: number; width: number; height: number } | null>(
		null,
	);
	const boxStartRef = useRef({ x: 0, y: 0 });
	const boxMovedRef = useRef(false);
	const [boxing, setBoxing] = useState(false);

	useEffect(() => {
		if (!boxing) return;
		const onMove = (event: globalThis.MouseEvent) => {
			boxMovedRef.current = true;
			const start = boxStartRef.current;
			const left = Math.min(start.x, event.clientX);
			const top = Math.min(start.y, event.clientY);
			const width = Math.abs(event.clientX - start.x);
			const height = Math.abs(event.clientY - start.y);
			setSelectRect({ left, top, width, height });
			const canvas = outerRef.current;
			if (!canvas) return;
			const right = left + width;
			const bottom = top + height;
			const ids: string[] = [];
			canvas.querySelectorAll<HTMLElement>("[data-id]").forEach((element) => {
				const rect = element.getBoundingClientRect();
				if (rect.left < right && rect.right > left && rect.top < bottom && rect.bottom > top) {
					if (element.dataset.id) ids.push(element.dataset.id);
				}
			});
			onChangeSelection(ids);
		};
		const onUp = () => {
			if (!boxMovedRef.current) onChangeSelection([]);
			setBoxing(false);
			setSelectRect(null);
		};
		document.addEventListener("mousemove", onMove);
		document.addEventListener("mouseup", onUp);
		return () => {
			document.removeEventListener("mousemove", onMove);
			document.removeEventListener("mouseup", onUp);
		};
	}, [boxing, onChangeSelection]);

	useEffect(() => {
		const isEditableTarget = (target: EventTarget | null) => {
			const element = target as HTMLElement | null;
			if (!element) return false;
			const tag = element.tagName;
			return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || element.isContentEditable;
		};
		const onKey = (event: KeyboardEvent) => {
			if (isEditableTarget(event.target)) return;
			if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "a") {
				event.preventDefault();
				onChangeSelection(components.map((component) => component.id));
				return;
			}
			if (event.key === "Escape") {
				onChangeSelection([]);
				return;
			}
			if (
				(event.key === "Delete" || event.key === "Backspace") &&
				selectedIds.length > 0 &&
				!event.metaKey &&
				!event.ctrlKey
			) {
				event.preventDefault();
				for (const id of selectedIds) onRemove(id);
				onChangeSelection([]);
			}
		};
		document.addEventListener("keydown", onKey);
		return () => document.removeEventListener("keydown", onKey);
	}, [components, selectedIds, onChangeSelection, onRemove]);

	// ─── 群组拖动 (自定义拖拽) ──────────────────────────
	const dragRef = useRef<{
		startMouse: { x: number; y: number };
		starts: Map<string, { x: number; y: number; w: number; h: number }>;
		group: Set<string>;
	} | null>(null);
	const componentsRef = useRef(components);
	componentsRef.current = components;

	useEffect(() => {
		const onMove = (event: globalThis.MouseEvent) => {
			const drag = dragRef.current;
			if (!drag) return;
			const dx = Math.round(
				(event.clientX - drag.startMouse.x) / scale / (columnWidthOf(canvasWidth, cols) + GRID_GAP[0]),
			);
			const dy = Math.round((event.clientY - drag.startMouse.y) / scale / rowStride);
			if (dx === 0 && dy === 0) return;
			const next = componentsRef.current.map((component) => {
				const start = drag.starts.get(component.id);
				if (!start) {
					return { i: component.id, x: component.x ?? 0, y: component.y ?? 0, w: component.w, h: component.h };
				}
				const moved = drag.group.has(component.id);
				return {
					i: component.id,
					x: moved ? Math.max(0, Math.min(start.x + dx, cols - component.w)) : start.x,
					y: moved ? Math.max(0, start.y + dy) : start.y,
					w: start.w,
					h: start.h,
				};
			});
			onLayoutChange(snapLayout(resolveLayoutOverlaps(next, drag.group)));
		};
		const onUp = () => {
			if (!dragRef.current) return;
			dragRef.current = null;
			setDragging(false);
		};
		document.addEventListener("mousemove", onMove);
		document.addEventListener("mouseup", onUp);
		return () => {
			document.removeEventListener("mousemove", onMove);
			document.removeEventListener("mouseup", onUp);
		};
	}, [onLayoutChange, canvasWidth, cols, scale, rowStride]);

	const layoutItems = components.map((component) => ({
		i: component.id,
		x: component.x ?? 0,
		y: component.y ?? 0,
		w: component.w,
		h: component.h,
		minW: 1,
		minH: 2,
		maxW: cols,
		isDraggable: false,
		isResizable: true,
	}));

	const toggleSelection = (id: string) => {
		onChangeSelection(selectedIds.includes(id) ? selectedIds.filter((item) => item !== id) : [...selectedIds, id]);
	};

	const handleSelect = (id: string, event: ReactMouseEvent) => {
		if (event.metaKey || event.ctrlKey || event.shiftKey) {
			toggleSelection(id);
			return;
		}
		if (!selectedIds.includes(id)) onChangeSelection([id]);
	};

	const startDrag = (id: string, event: ReactMouseEvent) => {
		if (event.button !== 0) return;
		const target = event.target as HTMLElement;
		if (
			target.closest("button") ||
			target.closest("a") ||
			target.closest(".react-resizable-handle") ||
			target.closest("input, textarea, select") ||
			target.isContentEditable
		) {
			return;
		}
		if (event.metaKey || event.ctrlKey || event.shiftKey) {
			if (target.closest(".cursor-move")) {
				event.preventDefault();
				toggleSelection(id);
			}
			return;
		}
		const group = selectedIds.includes(id) ? selectedIds : [id];
		if (!selectedIds.includes(id)) onChangeSelection(group);
		dragRef.current = {
			startMouse: { x: event.clientX, y: event.clientY },
			starts: new Map(
				components.map((component) => [
					component.id,
					{ x: component.x ?? 0, y: component.y ?? 0, w: component.w, h: component.h },
				]),
			),
			group: new Set(group),
		};
		setDragging(true);
		event.preventDefault();
	};

	const handleDrop = (event: DragEvent<HTMLDivElement>) => {
		event.preventDefault();
		const type = event.dataTransfer.getData(REPORT_COMPONENT_DRAG_MIME);
		if (!isComponentType(type) || !onDropComponent) return;
		const rect = scaledRef.current?.getBoundingClientRect();
		if (!rect) {
			onDropComponent(type, { x: 0, y: 0 });
			return;
		}
		const colStride = columnWidthOf(canvasWidth, cols) + GRID_GAP[0];
		const localX = (event.clientX - rect.left) / scale;
		const localY = (event.clientY - rect.top) / scale;
		const x = Math.max(0, Math.min(cols - 1, Math.round(localX / colStride)));
		const y = Math.max(0, Math.round(localY / rowStride));
		onDropComponent(type, { x, y });
	};

	return (
		<div
			className={cn("report-canvas relative flex min-h-0 flex-1 flex-col overflow-hidden", dragging && "is-dragging")}
		>
			<style>{`
				.report-canvas .react-grid-item > .react-resizable-handle {
					background-image: none !important;
					padding: 0 !important;
					width: 16px;
					height: 16px;
					opacity: 0;
				}
				.report-canvas .react-grid-item:hover > .react-resizable-handle,
				.report-canvas .react-grid-item:focus-within > .react-resizable-handle,
				.report-canvas .react-grid-item.is-selected > .react-resizable-handle {
					opacity: 1;
				}
				.report-canvas .react-grid-item > .react-resizable-handle::after {
					border-color: var(--primary);
					width: 5px;
					height: 5px;
					opacity: 0.85;
				}
				.report-canvas.is-dragging .react-grid-item {
					transition: none;
				}
				.report-canvas .react-grid-item.react-grid-placeholder {
					background: var(--primary);
					opacity: 0.12;
					border-radius: 10px;
				}
			`}</style>
			{/* biome-ignore lint/a11y/noStaticElementInteractions: 画布空白区域用于框选与拖放组件, 键盘操作由组件库按钮和右侧面板承担 */}
			<div
				ref={outerRef}
				className="relative min-h-0 flex-1 overflow-auto bg-background/60"
				onPointerDown={(event) => {
					const target = event.target as HTMLElement;
					if (target.closest(".react-grid-item") || target.closest("button")) return;
					boxMovedRef.current = false;
					boxStartRef.current = { x: event.clientX, y: event.clientY };
					setBoxing(true);
					setSelectRect({ left: event.clientX, top: event.clientY, width: 0, height: 0 });
				}}
				onDragOver={(event) => {
					if (!event.dataTransfer.types.includes(REPORT_COMPONENT_DRAG_MIME)) return;
					event.preventDefault();
					event.dataTransfer.dropEffect = "copy";
				}}
				onDrop={handleDrop}
			>
				<div className="mx-auto p-6" style={{ width: gridLayoutWidth * scale + 48 }}>
					<div
						style={{
							width: gridLayoutWidth * scale,
							height: gridLayoutHeight * scale,
							position: "relative",
						}}
					>
						<div
							ref={scaledRef}
							style={{
								position: "absolute",
								left: 0,
								top: 0,
								width: gridLayoutWidth,
								height: gridLayoutHeight,
								transform: `scale(${scale})`,
								transformOrigin: "top left",
								transition: dragging ? undefined : "transform 0.18s ease-out",
							}}
						>
							<div
								className={cn("absolute left-0 top-0 z-0", config.canvas !== "transparent" && "bg-card")}
								style={{ width: gridLayoutWidth, height: gridLayoutHeight }}
							>
								{config.canvas === "grid" ? (
									<GridBackground
										width={gridLayoutWidth}
										cols={cols}
										rowHeight={ROW_HEIGHT}
										margin={GRID_GAP}
										containerPadding={[0, 0]}
										height={gridLayoutHeight}
										rows="auto"
										color="var(--border)"
										borderRadius={2}
										className="pointer-events-none z-0"
									/>
								) : null}
								{config.canvas === "dot" ? (
									<div
										className="pointer-events-none absolute inset-0 z-0"
										style={{
											backgroundImage: "radial-gradient(circle, var(--line-strong) 1px, transparent 1px)",
											backgroundSize: `${ROW_HEIGHT + GRID_GAP[0]}px ${rowStride}px`,
										}}
									/>
								) : null}
							</div>

							{pageBreaks.length > 0 ? (
								<div className="pointer-events-none absolute inset-0 z-[5]">
									{pageBreaks.map((y, index) => (
										<div
											key={`break-${y}`}
											className="absolute inset-x-0 h-0 border-t-2 border-dashed border-warn/60"
											style={{ top: y }}
										>
											<span className="absolute left-2 top-0 inline-block -translate-y-1/2 rounded-md border border-warn/25 bg-warn-soft px-1.5 py-0.5 text-[10px] font-medium text-warn-fg">
												分页 · 第 {index + 2} 页起
											</span>
										</div>
									))}
								</div>
							) : null}

							<div className="absolute inset-0 z-10">
								<GridLayout
									width={gridLayoutWidth}
									layout={layoutItems}
									gridConfig={{
										cols,
										rowHeight: ROW_HEIGHT,
										margin: GRID_GAP,
										containerPadding: [0, 0],
										maxRows: 10000,
									}}
									positionStrategy={positionStrategy}
									compactor={compactor}
									style={{ height: gridLayoutHeight, position: "relative" }}
									dragConfig={{ enabled: false }}
									resizeConfig={{ enabled: true, handles: RESIZE_HANDLES }}
									onLayoutChange={onLayoutChange}
								>
									{components.map((component) => (
										<div
											key={component.id}
											data-id={component.id}
											className={cn(
												"report-grid-item drag-handle h-full w-full min-w-0",
												selectedIds.includes(component.id) && "is-selected",
											)}
											onMouseDownCapture={(event) => startDrag(component.id, event)}
										>
											<ReportComponent
												component={component}
												timeRange={timeRange}
												selected={selectedIds.includes(component.id)}
												editable
												onSelect={(event) => handleSelect(component.id, event)}
												onRemove={() => onRemove(component.id)}
												onDuplicate={() => onDuplicate(component.id)}
												onPatchData={(recipe) => onPatchData?.(component.id, recipe)}
											/>
										</div>
									))}
								</GridLayout>
							</div>
						</div>
					</div>
				</div>
			</div>

			{components.length === 0 ? (
				<div className="pointer-events-none absolute inset-0 z-20 flex items-center justify-center p-6 pb-16">
					<div className="flex max-w-sm flex-col items-center gap-2 rounded-xl border border-dashed border-border bg-card/95 px-6 py-8 text-center shadow-raise-1 backdrop-blur-sm">
						<span className="grid size-10 place-items-center rounded-full bg-primary/10 text-primary">
							<Plus className="size-5" aria-hidden="true" />
						</span>
						<p className="text-sm font-medium text-foreground">从左侧组件库添加组件</p>
						<p className="text-xs leading-relaxed text-muted-foreground">支持图表、指标卡、文本与表格</p>
					</div>
				</div>
			) : null}

			<div className="pointer-events-auto absolute bottom-4 right-4 z-30 flex items-center gap-1 rounded-md border border-border bg-popover p-1 shadow-raise-2">
				<Button
					type="button"
					variant="ghost"
					size="xs"
					className="h-7 w-7 px-0"
					aria-label="缩小画布"
					title="缩小"
					onClick={() => setScaleClamped((previous) => previous - SCALE_STEP)}
				>
					<Minus className="size-3.5" aria-hidden="true" />
				</Button>
				<Button
					type="button"
					variant="ghost"
					size="xs"
					className="h-7 min-w-14 px-2 text-xs tabular-nums"
					aria-label="重置缩放"
					title="点击重置 100%"
					onClick={() => setScale(1)}
				>
					{Math.round(scale * 100)}%
				</Button>
				<Button
					type="button"
					variant="ghost"
					size="xs"
					className="h-7 w-7 px-0"
					aria-label="放大画布"
					title="放大"
					onClick={() => setScaleClamped((previous) => previous + SCALE_STEP)}
				>
					<Plus className="size-3.5" aria-hidden="true" />
				</Button>
			</div>

			{selectRect ? (
				<div
					className="pointer-events-none fixed z-40 border border-primary bg-primary/10"
					style={{
						left: selectRect.left,
						top: selectRect.top,
						width: selectRect.width,
						height: selectRect.height,
					}}
				/>
			) : null}
		</div>
	);
}
