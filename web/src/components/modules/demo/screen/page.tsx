import { Link } from "@tanstack/react-router";
import { Maximize2, Minimize2 } from "lucide-react";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { Button, buttonVariants } from "#/components/ui/button";
import { cn } from "#/lib/utils";

import { ScreenDashboard, type ScreenVariant } from "./screen-dashboard";

const SCREEN_SIZE: Record<ScreenVariant, { width: number; height: number; label: string }> = {
	"1920": { width: 1920, height: 1080, label: "1920 × 1080" },
	"3840": { width: 3840, height: 1080, label: "3840 × 1080" },
};

export function ScreenDemoPage({ variant }: { variant: ScreenVariant }) {
	const size = SCREEN_SIZE[variant];
	const viewportRef = useRef<HTMLDivElement | null>(null);
	const [scale, setScale] = useState(1);
	const [fullscreen, setFullscreen] = useState(false);

	useLayoutEffect(() => {
		const viewport = viewportRef.current;
		if (!viewport) return;
		const updateScale = () => {
			const next = Math.min(viewport.clientWidth / size.width, viewport.clientHeight / size.height);
			setScale(Number.isFinite(next) && next > 0 ? next : 1);
		};
		updateScale();
		const observer = new ResizeObserver(updateScale);
		observer.observe(viewport);
		return () => observer.disconnect();
	}, [size.height, size.width]);

	useEffect(() => {
		const onChange = () => setFullscreen(document.fullscreenElement === viewportRef.current);
		document.addEventListener("fullscreenchange", onChange);
		return () => document.removeEventListener("fullscreenchange", onChange);
	}, []);

	const toggleFullscreen = useCallback(async () => {
		const viewport = viewportRef.current;
		if (!viewport) return;
		try {
			if (document.fullscreenElement === viewport) {
				await document.exitFullscreen();
			} else {
				await viewport.requestFullscreen();
			}
		} catch {
			setFullscreen(false);
		}
	}, []);

	return (
		<PageFrame className="min-h-0">
			<PageHeader
				title={`城市运行大屏 · ${size.label}`}
				description={`Demo 大屏子页面：${size.label} 分辨率模拟数据展示；中间为支持图层撒点、聚合放大与详情弹窗的城市运行地图，两侧使用本地 UI 体系「ui/datav」的边框、装饰与数据组件。`}
				actions={
					<>
						<Link
							to={variant === "1920" ? "/demo/screen/3840" : "/demo/screen/1920"}
							className={buttonVariants({ variant: "outline", size: "sm" })}
						>
							切换到 {variant === "1920" ? "3840 × 1080" : "1920 × 1080"}
						</Link>
						<Button size="sm" variant="outline" onClick={() => void toggleFullscreen()}>
							{fullscreen ? <Minimize2 className="size-3.5" /> : <Maximize2 className="size-3.5" />}
							{fullscreen ? "退出全屏" : "全屏"}
						</Button>
					</>
				}
			/>
			<div
				ref={viewportRef}
				className={cn(
					"dv-screen-viewport flex min-h-0 flex-1 items-center justify-center overflow-hidden rounded-card border border-border",
					fullscreen && "rounded-none border-0",
				)}
			>
				<div className="dv-screen-stage" style={{ width: size.width * scale, height: size.height * scale }}>
					<div
						className="dv-screen-scaler"
						style={{ width: size.width, height: size.height, transform: `scale(${scale})` }}
					>
						<ScreenDashboard variant={variant} />
					</div>
				</div>
			</div>
		</PageFrame>
	);
}
