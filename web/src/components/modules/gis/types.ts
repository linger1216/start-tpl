import type { GisKind } from "#/lib/api/gis";

export type GisDetailTarget = { kind: GisKind; id: number };

export type GisMapFeature = {
	key: string;
	kind: GisKind;
	id: number;
	name: string;
	geometry?: string | null;
	lng?: number | null;
	lat?: number | null;
	tone?: GisTone;
	exttype?: string | null;
};

export type GisTone = "blue" | "violet" | "teal" | "amber" | "rose" | "emerald" | "sky" | "orange";

export type GisMapEditState = {
	kind: GisKind;
	id: number;
	mode: "view" | "point" | "polygon";
	/** 当前正在编辑的多面序号；等于面数量时表示新增面。 */
	partIndex: number;
	ring: number[][];
	geometry: string;
	lng: number | null;
	lat: number | null;
};

export type GisFitRequest = { key: string; kind?: GisKind; id?: number };

export const GIS_TONE_CLASS: Record<GisTone, string> = {
	blue: "bg-hue-blue",
	violet: "bg-hue-violet",
	teal: "bg-hue-teal",
	amber: "bg-hue-amber",
	rose: "bg-hue-rose",
	emerald: "bg-hue-emerald",
	sky: "bg-hue-sky",
	orange: "bg-hue-orange",
};

export function gisFeatureKey(kind: GisKind, id: number) {
	return `${kind}:${id}`;
}
