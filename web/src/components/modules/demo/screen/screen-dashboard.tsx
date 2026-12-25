import { useEffect, useMemo, useState } from "react";
import { Decoration3, Decoration8 } from "#/components/ui/datav";
import { type ThemePalette, useThemePalette } from "#/lib/theme-palette";
import { formatLocalDateTime } from "#/lib/time";
import { cn } from "#/lib/utils";
import { SCREEN_SUMMARY } from "./data";
import { ScreenMap } from "./screen-map";
import { LEFT_PANEL_SPECS, RIGHT_PANEL_SPECS, ScreenPanel, ScreenPanelContent } from "./screen-panels";
import "./screen.css";

export type ScreenVariant = "1920" | "3840";

function ScreenHeader({ palette, variant }: { palette: ThemePalette; variant: ScreenVariant }) {
	const [now, setNow] = useState(() => new Date());
	useEffect(() => {
		const timer = window.setInterval(() => setNow(new Date()), 1000);
		return () => window.clearInterval(timer);
	}, []);
	const dateText = formatLocalDateTime(now).slice(0, 10);
	const timeText = formatLocalDateTime(now).slice(11);
	return (
		<header className="dv-screen-header">
			<div className="dv-screen-header-side">
				<span className="dv-screen-live-dot" />
				<span>实时监测</span>
				<span className="dv-screen-header-sep" />
				<span>{dateText}</span>
			</div>
			<div className="dv-screen-title-wrap">
				<Decoration8 reverse color={[palette.sky, palette.blue]} className="dv-screen-title-deco" />
				<div className="dv-screen-title">
					<h1>闵行区城市运行一屏统管</h1>
					<p>MINHANG URBAN OPERATION COMMAND CENTER · {variant === "3840" ? "3840 × 1080" : "1920 × 1080"}</p>
				</div>
				<Decoration8 color={[palette.sky, palette.blue]} className="dv-screen-title-deco" />
			</div>
			<div className="dv-screen-header-side is-right">
				<span className="dv-screen-header-badge">浦锦街道</span>
				<span className="dv-screen-header-sep" />
				<span className="dv-screen-clock">{timeText}</span>
			</div>
		</header>
	);
}

function ScreenFooter({ palette, variant }: { palette: ThemePalette; variant: ScreenVariant }) {
	return (
		<footer className="dv-screen-footer">
			<div className="dv-screen-footer-left">
				<span className="dv-screen-footer-tag">数据更新 · 实时</span>
				<span>责任网格 {SCREEN_SUMMARY.dutyGrids}</span>
				<span>小区 {SCREEN_SUMMARY.communities}</span>
				<span>楼栋 {SCREEN_SUMMARY.buildings.toLocaleString("zh-CN")}</span>
			</div>
			<div className="dv-screen-footer-center">
				<Decoration3 color={[palette.sky, "transparent"]} className="dv-screen-footer-deco" />
				<span>模拟数据 · 仅用于大屏展示 · {variant === "3840" ? "超宽双栏" : "标准单栏"}</span>
			</div>
			<div className="dv-screen-footer-right">
				<span>在线率 {SCREEN_SUMMARY.onlineRate}%</span>
				<span>值班 142 人</span>
			</div>
		</footer>
	);
}

function SidePanels({
	specs,
	palette,
	variant,
}: {
	specs: typeof LEFT_PANEL_SPECS;
	palette: ThemePalette;
	variant: ScreenVariant;
}) {
	const visible = variant === "1920" ? specs.slice(0, 3) : specs;
	return (
		<aside className="dv-screen-side">
			{visible.map((spec, index) => (
				<ScreenPanel key={spec.key} spec={spec} index={index} palette={palette}>
					<ScreenPanelContent kind={spec.key} palette={palette} />
				</ScreenPanel>
			))}
		</aside>
	);
}

export function ScreenDashboard({ variant }: { variant: ScreenVariant }) {
	const palette = useThemePalette();
	const leftSpecs = useMemo(() => LEFT_PANEL_SPECS, []);
	const rightSpecs = useMemo(() => RIGHT_PANEL_SPECS, []);
	return (
		<div className={cn("dv-screen", variant === "3840" && "is-3840")}>
			<ScreenHeader palette={palette} variant={variant} />
			<main className="dv-screen-main">
				<SidePanels specs={leftSpecs} palette={palette} variant={variant} />
				<section className="dv-screen-center">
					<ScreenMap palette={palette} variant={variant} />
				</section>
				<SidePanels specs={rightSpecs} palette={palette} variant={variant} />
			</main>
			<ScreenFooter palette={palette} variant={variant} />
		</div>
	);
}
