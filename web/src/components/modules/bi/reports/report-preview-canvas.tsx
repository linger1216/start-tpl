import { useEffect, useMemo, useRef, useState } from "react";

import type { TimeRange } from "#/lib/api/bi";
import { contentHeightPx, gridPositionOf, type ReportConfig } from "./model";
import { ReportComponent } from "./report-component";
import { A4_PX, orientationFromSize } from "./size";

/** 报告预览分页: 画布宽 = config.width, 高按组件下沿与 config.height 取大; 按 A4 分页 frame 渲染。 */
export function ReportPreviewCanvas({ config, timeRange }: { config: ReportConfig; timeRange: TimeRange }) {
	const orientation = orientationFromSize(config.width, config.height);
	const pagePx = A4_PX[orientation];
	const reportHeight = useMemo(
		() => contentHeightPx(config.components, config.height ?? 0),
		[config.components, config.height],
	);
	const fitScale = pagePx.width / config.width;
	const scaledHeight = reportHeight * fitScale;
	const pageCount = Math.max(1, Math.ceil(scaledHeight / pagePx.height));
	const frameW = pagePx.width;
	const frameH = pagePx.height;

	const containerRef = useRef<HTMLDivElement>(null);
	const [currentPage, setCurrentPage] = useState(1);
	const components = config.components;

	// 滚动时计算最靠近容器顶部的 pageFrame = 当前页
	useEffect(() => {
		const container = containerRef.current;
		if (!container) return;
		const frames = Array.from(container.querySelectorAll<HTMLElement>("[data-page-frame]")).slice(0, pageCount);
		setCurrentPage(1);
		container.scrollTop = 0;
		if (frames.length === 0) return;
		const onScroll = () => {
			const containerTop = container.getBoundingClientRect().top;
			let bestIndex = 0;
			let bestDistance = Number.POSITIVE_INFINITY;
			frames.forEach((frame, index) => {
				const distance = Math.abs(frame.getBoundingClientRect().top - containerTop);
				if (distance < bestDistance) {
					bestDistance = distance;
					bestIndex = index;
				}
			});
			setCurrentPage(bestIndex + 1);
		};
		onScroll();
		container.addEventListener("scroll", onScroll, { passive: true });
		return () => container.removeEventListener("scroll", onScroll);
	}, [pageCount]);

	return (
		<div className="flex min-h-0 flex-1 flex-col overflow-hidden">
			<style>{`
				@media print {
					html, body { height: auto !important; overflow: visible !important; background: #fff !important; }
					body * { visibility: hidden !important; }
					.u417-main, .u417-panel, #main-content, .page-enter {
						position: static !important;
						overflow: visible !important;
						height: auto !important;
						padding: 0 !important;
						box-shadow: none !important;
					}
					.report-print-area, .report-print-area * {
						visibility: visible !important;
						-webkit-print-color-adjust: exact !important;
						print-color-adjust: exact !important;
					}
					.report-print-area {
						position: absolute !important;
						left: 0 !important;
						top: 0 !important;
						width: 100% !important;
						height: auto !important;
						overflow: visible !important;
						background: #fff !important;
						transform: none !important;
					}
					.report-print-area > div { display: block !important; padding: 0 !important; width: auto !important; min-width: 0 !important; }
					.report-page-frame {
						border: none !important;
						border-radius: 0 !important;
						box-shadow: none !important;
						margin: 0 auto !important;
						break-after: page;
						page-break-after: always;
					}
					.report-page-frame:last-child {
						break-after: auto;
						page-break-after: auto;
					}
					@page { size: A4 ${orientation}; margin: 0; }
				}
			`}</style>
			<div ref={containerRef} className="report-print-area min-h-0 flex-1 overflow-auto bg-background/60">
				<div className="flex w-max min-w-full flex-col items-center gap-6 py-6">
					{Array.from({ length: pageCount }).map((_, pageIndex) => (
						<div
							// biome-ignore lint/suspicious/noArrayIndexKey: 分页 frame 数量由页数决定且顺序固定
							key={`page-${pageIndex + 1}`}
							data-page-frame
							className="report-page-frame relative overflow-hidden rounded-sm border border-border bg-card shadow-raise-1"
							style={{ width: frameW, height: frameH }}
						>
							<div
								style={{
									position: "relative",
									width: config.width,
									height: reportHeight,
									transform: `translateY(-${pageIndex * pagePx.height}px) scale(${fitScale})`,
									transformOrigin: "top left",
								}}
							>
								<div className="absolute inset-0 z-0 bg-card" />
								{components.length === 0 ? (
									<div className="absolute inset-0 z-10 grid place-items-center px-4 text-center text-sm text-muted-foreground">
										这份报告还没有配置组件
									</div>
								) : (
									components.map((component) => {
										const position = gridPositionOf(component, config.width);
										return (
											<div
												key={component.id}
												className="absolute z-10"
												style={{
													left: position.left,
													top: position.top,
													width: position.width,
													height: position.height,
												}}
											>
												<ReportComponent component={component} timeRange={timeRange} editable={false} />
											</div>
										);
									})
								)}
							</div>
						</div>
					))}
				</div>
			</div>
			<footer className="flex h-9 shrink-0 items-center justify-center border-t border-border bg-card font-mono text-xs text-muted-foreground tabular-nums">
				页码 {currentPage} / {pageCount}
			</footer>
		</div>
	);
}
