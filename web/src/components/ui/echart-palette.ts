import { useMemo, useSyncExternalStore } from "react";

import { withAlpha } from "#/lib/theme-palette";

export type EChartPalette = {
	series: string[];
	ink: string;
	inkSoft: string;
	line: string;
	surface: string;
	panel: string;
	paper: string;
	primary: string;
	success: string;
	warn: string;
	danger: string;
	fontFamily: string;
	dark: boolean;
};

const FALLBACK: EChartPalette = {
	series: ["#3a5fa8", "#2a8f97", "#b08a3e", "#7a5fb0", "#3d9be9", "#c47a3d", "#b85a66", "#3f9470"],
	ink: "#17191e",
	inkSoft: "#5a606b",
	line: "#e4e7ec",
	surface: "#ffffff",
	panel: "#f1f3f6",
	paper: "#f6f7f9",
	primary: "#3a5fa8",
	success: "#2f7a55",
	warn: "#8a6100",
	danger: "#a83a3a",
	fontFamily: "system-ui, sans-serif",
	dark: false,
};

const APP_HUE_VARS = [
	"--hue-blue",
	"--hue-teal",
	"--hue-amber",
	"--hue-violet",
	"--hue-sky",
	"--hue-orange",
	"--hue-rose",
	"--hue-emerald",
] as const;

const DATAV_HUE_VARS = [
	"--hue-sky",
	"--hue-teal",
	"--hue-amber",
	"--hue-violet",
	"--hue-blue",
	"--hue-orange",
	"--hue-rose",
	"--hue-emerald",
] as const;

let probe: CanvasRenderingContext2D | null | undefined;

/** 把 CSS token（可能是 oklch / color-mix）归一成 rgb/rgba —— ECharts 内部色值插值只认经典写法。 */
function normalizeColor(raw: string, fallback: string): string {
	if (!raw || typeof document === "undefined") return fallback;
	if (probe === undefined) {
		probe = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
	}
	if (!probe) return fallback;
	probe.clearRect(0, 0, 1, 1);
	probe.fillStyle = raw;
	probe.fillRect(0, 0, 1, 1);
	const [r, g, b, a] = probe.getImageData(0, 0, 1, 1).data;
	if (a === 0) return fallback;
	return a === 255 ? `rgb(${r}, ${g}, ${b})` : `rgba(${r}, ${g}, ${b}, ${a / 255})`;
}

export type EChartPaletteTone = "app" | "datav";

function mixRaw(a: string, pct: number, b: string) {
	return `color-mix(in oklab, ${a} ${pct}%, ${b})`;
}

/**
 * 两套取色口径:
 *  - `app`:跟随当前应用亮暗主题(纸墨白底 / 夜墨暗底),Demo 图表画廊使用;
 *  - `datav`:跟随 DataV 深色大屏面板的口径 —— 文字取 `--paper`、反白文字取 `--ink`、
 *    系列色从天空蓝起排,保证在 `--ink` 面板底色上对比稳定。
 */
export function readEChartPalette(tone: EChartPaletteTone = "app"): EChartPalette {
	if (typeof document === "undefined") return FALLBACK;
	const root = document.documentElement;
	const style = getComputedStyle(root);
	const raw = (name: string, fallback: string) => style.getPropertyValue(name).trim() || fallback;
	const readHue = (name: string, fallback: string) => normalizeColor(raw(name, fallback), fallback);
	const fontFamily = getComputedStyle(document.body).fontFamily || FALLBACK.fontFamily;

	if (tone === "datav") {
		const paperRaw = raw("--paper", "#f6f7f9");
		const inkRaw = raw("--ink", "#17191e");
		const skyRaw = raw("--hue-sky", "#3d9be9");
		const blueRaw = raw("--hue-blue", "#3a5fa8");
		const series = DATAV_HUE_VARS.map((name, index) => readHue(name, FALLBACK.series[index] ?? FALLBACK.series[0]));
		return {
			series,
			ink: normalizeColor(paperRaw, FALLBACK.ink),
			inkSoft: normalizeColor(mixRaw(paperRaw, 62, skyRaw), FALLBACK.inkSoft),
			line: normalizeColor(mixRaw(skyRaw, 24, "transparent"), FALLBACK.line),
			surface: normalizeColor(mixRaw(inkRaw, 92, blueRaw), FALLBACK.surface),
			panel: normalizeColor(inkRaw, FALLBACK.panel),
			paper: normalizeColor(inkRaw, FALLBACK.paper),
			primary: normalizeColor(skyRaw, FALLBACK.primary),
			success: normalizeColor(raw("--success", FALLBACK.success), FALLBACK.success),
			warn: normalizeColor(raw("--warn", FALLBACK.warn), FALLBACK.warn),
			danger: normalizeColor(raw("--danger-fg", FALLBACK.danger), FALLBACK.danger),
			fontFamily,
			dark: true,
		};
	}

	const series = APP_HUE_VARS.map((name, index) => readHue(name, FALLBACK.series[index] ?? FALLBACK.series[0]));
	if (series.length < 2) series.push(...FALLBACK.series.slice(series.length));
	return {
		series,
		ink: readHue("--ink", FALLBACK.ink),
		inkSoft: readHue("--ink-soft", FALLBACK.inkSoft),
		line: readHue("--line", FALLBACK.line),
		surface: readHue("--paper-raised", FALLBACK.surface),
		panel: readHue("--paper-panel", FALLBACK.panel),
		paper: readHue("--paper", FALLBACK.paper),
		primary: readHue("--hue-blue", FALLBACK.primary),
		success: readHue("--success", FALLBACK.success),
		warn: readHue("--warn", FALLBACK.warn),
		danger: readHue("--danger-fg", FALLBACK.danger),
		fontFamily,
		dark: root.classList.contains("dark"),
	};
}

function subscribeColorScheme(onStoreChange: () => void) {
	if (typeof document === "undefined") return () => undefined;
	const observer = new MutationObserver(onStoreChange);
	observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class", "style"] });
	return () => observer.disconnect();
}

function getColorSchemeSnapshot() {
	if (typeof document === "undefined") return "";
	return `${document.documentElement.className}|${document.documentElement.style.colorScheme}`;
}

export function useEChartPalette(tone: EChartPaletteTone = "app"): EChartPalette {
	const snapshot = useSyncExternalStore(subscribeColorScheme, getColorSchemeSnapshot, () => "");
	// snapshot 变化（明暗主题切换）时重建配色。
	return useMemo(() => readEChartPalette(tone), [snapshot, tone]);
}

export { withAlpha };
