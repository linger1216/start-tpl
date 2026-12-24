import { mutationOptions, queryOptions } from "@tanstack/react-query";

import { apiRequest } from "./client";

export type GisKind = "grid" | "community" | "building" | "poi" | "village";
export type GisKindPath = "grids" | "communities" | "buildings" | "pois" | "villages";

export const GIS_KIND_PATH: Record<GisKind, GisKindPath> = {
	grid: "grids",
	community: "communities",
	building: "buildings",
	poi: "pois",
	village: "villages",
};

export const GIS_KIND_LABEL: Record<GisKind, string> = {
	grid: "网格",
	community: "小区",
	building: "楼栋",
	poi: "POI",
	village: "村",
};

export type GisSummary = {
	grids: number;
	areaGrids: number;
	fireGrids: number;
	dutyGrids: number;
	communities: number;
	buildings: number;
	pois: number;
	villages: number;
};

export type GisGrid = {
	id: number;
	kind: string;
	level: number;
	code: string;
	name: string;
	parentCode: string | null;
	jiedao: string;
	ztype: string | null;
	areaMeters: number | null;
	centerLng: number | null;
	centerLat: number | null;
	geometry?: string;
	attrs?: string | null;
	hasGeometry: boolean;
};

export type GisCommunity = {
	id: number;
	name: string;
	regionXq: string | null;
	jiedao: string | null;
	typeName: string;
	source: string | null;
	addresses: string[];
	centerLng: number | null;
	centerLat: number | null;
	geometry?: string;
	gridName: string | null;
	gridCode: string | null;
	alias: string[];
	regionJw: string | null;
	updatedAt: string;
	hasGeometry: boolean;
	buildingCount: number;
	poiCount: number;
};

export type GisBuilding = {
	id: number;
	uid: string;
	buildingNo: string | null;
	typeName: string;
	centerLng: number | null;
	centerLat: number | null;
	geometry?: string;
	gridName: string | null;
	gridCode: string | null;
	communityId: number | null;
	communityName: string | null;
	villageId: number | null;
	villageName: string | null;
	updatedAt: string;
	hasGeometry: boolean;
};

export type GisPoi = {
	id: number;
	uid: string;
	name: string | null;
	typeName: string | null;
	exttype: string | null;
	addresses: string[];
	alias: string[];
	jiedao: string | null;
	regionJw: string | null;
	gridCode: string | null;
	gridName: string | null;
	lng: number | null;
	lat: number | null;
	pointX: number | null;
	pointY: number | null;
	communityId: number | null;
	communityName: string | null;
	villageId: number | null;
	villageName: string | null;
	address?: string | null;
	updatedAt: string;
};

export type GisVillage = {
	id: number;
	name: string;
	jiedao: string | null;
	typeName: string;
	source: string | null;
	addresses: string[];
	centerLng: number | null;
	centerLat: number | null;
	geometry?: string;
	gridName: string | null;
	gridCode: string | null;
	alias: string[];
	regionJw: string | null;
	updatedAt: string;
	hasGeometry: boolean;
	poiCount: number;
};

export type GisGeometry = {
	id: number;
	kind: string;
	name: string;
	geometry: string;
	centerLng: number | null;
	centerLat: number | null;
};

export type GisItem = GisGrid | GisCommunity | GisBuilding | GisPoi | GisVillage;
export type GisDetail = GisItem & { geometry?: string };

export type GisCollectResult = { ok: boolean; message: string };

const GIS_KEY = ["gis"] as const;

export const gisApi = {
	pathFilter: () => ({ queryKey: GIS_KEY }),
	summary: {
		queryOptions: () =>
			queryOptions({
				queryKey: [...GIS_KEY, "summary"],
				queryFn: ({ signal }) => apiRequest<GisSummary>("GET", "/gis/summary", { signal }),
			}),
	},
	grids: {
		queryOptions: (params: { keyword?: string; kind?: string; jiedao?: string } = {}) =>
			queryOptions({
				queryKey: [...GIS_KEY, "grids", params],
				queryFn: async ({ signal }) =>
					(await apiRequest<{ rows: GisGrid[] }>("GET", "/gis/grids", { query: params, signal })).rows,
			}),
	},
	communities: {
		queryOptions: (params: { keyword?: string; jiedao?: string } = {}) =>
			queryOptions({
				queryKey: [...GIS_KEY, "communities", params],
				queryFn: async ({ signal }) =>
					(await apiRequest<{ rows: GisCommunity[] }>("GET", "/gis/communities", { query: params, signal })).rows,
			}),
	},
	buildings: {
		queryOptions: (communityId: number, params: { keyword?: string } = {}) =>
			queryOptions({
				queryKey: [...GIS_KEY, "buildings", communityId, params],
				queryFn: async ({ signal }) =>
					(
						await apiRequest<{ rows: GisBuilding[] }>("GET", `/gis/communities/${communityId}/buildings`, {
							query: params,
							signal,
						})
					).rows,
				enabled: communityId > 0,
			}),
	},
	pois: {
		queryOptions: (params: { keyword?: string; exttype?: string; jiedao?: string; typeName?: string } = {}) =>
			queryOptions({
				queryKey: [...GIS_KEY, "pois", params],
				queryFn: async ({ signal }) =>
					(await apiRequest<{ rows: GisPoi[] }>("GET", "/gis/pois", { query: params, signal })).rows,
			}),
	},
	villages: {
		queryOptions: (params: { keyword?: string; jiedao?: string } = {}) =>
			queryOptions({
				queryKey: [...GIS_KEY, "villages", params],
				queryFn: async ({ signal }) =>
					(await apiRequest<{ rows: GisVillage[] }>("GET", "/gis/villages", { query: params, signal })).rows,
			}),
	},
	detail: {
		queryOptions: (kind: GisKind, id: number) =>
			queryOptions({
				queryKey: [...GIS_KEY, kind, id],
				queryFn: ({ signal }) => apiRequest<GisDetail>("GET", `/gis/${GIS_KIND_PATH[kind]}/${id}`, { signal }),
				enabled: id > 0,
			}),
	},
	geometries: {
		queryOptions: (kind: GisKind, ids: number[]) =>
			queryOptions({
				queryKey: [...GIS_KEY, "geometries", kind, ids.join(",")],
				queryFn: async ({ signal }) =>
					(
						await apiRequest<{ rows: GisGeometry[] }>("GET", "/gis/geometries", {
							query: { kind, ids: ids.join(",") },
							signal,
						})
					).rows,
				enabled: ids.length > 0,
			}),
	},
	update: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: ({ kind, id, input }: { kind: GisKind; id: number; input: Record<string, unknown> }) =>
					apiRequest<GisDetail>("PUT", `/gis/${GIS_KIND_PATH[kind]}/${id}`, { body: input }),
			}),
	},
	collect: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: ({ kind, id }: { kind: GisKind; id: number }) =>
					apiRequest<GisCollectResult>("POST", `/gis/${GIS_KIND_PATH[kind]}/${id}/collect`),
			}),
	},
	remove: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: ({ kind, id }: { kind: GisKind; id: number }) =>
					apiRequest<{ removed: number }>("DELETE", `/gis/${GIS_KIND_PATH[kind]}/${id}`),
			}),
	},
};
