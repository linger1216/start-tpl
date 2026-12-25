import { useEffect, useState } from "react";

export type ThemePalette = {
	text: string;
	ink: string;
	sky: string;
	teal: string;
	blue: string;
	violet: string;
	amber: string;
	orange: string;
	rose: string;
	emerald: string;
};

const FALLBACK: ThemePalette = {
	text: "#f6f7f9",
	ink: "#17191e",
	sky: "#3d9be9",
	teal: "#2a8f97",
	blue: "#3a5fa8",
	violet: "#7a5fb0",
	amber: "#b08a3e",
	orange: "#c47a3d",
	rose: "#b85a66",
	emerald: "#3f9470",
};

function normalizeColor(raw: string, fallback: string): string {
	if (!raw || typeof document === "undefined") return fallback;
	const canvas = document.createElement("canvas");
	canvas.width = 1;
	canvas.height = 1;
	const ctx = canvas.getContext("2d", { willReadFrequently: true });
	if (!ctx) return raw;
	ctx.clearRect(0, 0, 1, 1);
	ctx.fillStyle = raw;
	ctx.fillRect(0, 0, 1, 1);
	const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data;
	if (a === 0) return fallback;
	return `rgb(${r}, ${g}, ${b})`;
}

export function readThemePalette(): ThemePalette {
	if (typeof document === "undefined") return FALLBACK;
	const style = getComputedStyle(document.documentElement);
	const read = (name: string, fallback: string) => normalizeColor(style.getPropertyValue(name).trim(), fallback);
	return {
		text: read("--paper", FALLBACK.text),
		ink: read("--ink", FALLBACK.ink),
		sky: read("--hue-sky", FALLBACK.sky),
		teal: read("--hue-teal", FALLBACK.teal),
		blue: read("--hue-blue", FALLBACK.blue),
		violet: read("--hue-violet", FALLBACK.violet),
		amber: read("--hue-amber", FALLBACK.amber),
		orange: read("--hue-orange", FALLBACK.orange),
		rose: read("--hue-rose", FALLBACK.rose),
		emerald: read("--hue-emerald", FALLBACK.emerald),
	};
}

export function useThemePalette(): ThemePalette {
	const [palette, setPalette] = useState<ThemePalette>(() => readThemePalette());
	useEffect(() => {
		setPalette(readThemePalette());
	}, []);
	return palette;
}

export function withAlpha(color: string, alpha: number): string {
	const hex = color.match(/^#([0-9a-f]{6})$/i);
	if (hex) {
		const value = Number.parseInt(hex[1], 16);
		const r = (value >> 16) & 255;
		const g = (value >> 8) & 255;
		const b = value & 255;
		return `rgba(${r}, ${g}, ${b}, ${alpha})`;
	}
	const rgb = color.match(/^rgba?\(([^)]+)\)$/i);
	if (rgb) {
		const parts = rgb[1].split(",").map((part) => part.trim());
		return `rgba(${parts[0]}, ${parts[1]}, ${parts[2]}, ${alpha})`;
	}
	return `color-mix(in oklab, ${color} ${Math.round(alpha * 100)}%, transparent)`;
}
