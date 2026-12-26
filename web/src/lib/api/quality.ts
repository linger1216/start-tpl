import { mutationOptions, queryOptions } from "@tanstack/react-query";

import { apiRequest } from "./client";

export type QualityStatus = "passed" | "failed" | "unverified";
export type QualityRunStatus = "running" | "success" | "failed" | "error";

export type QualityCaseItem = {
	id: string;
	title: string;
	checks: string;
	standard: string;
	latestStatus: QualityStatus | "";
	latestReason: string;
};

export type QualityCategoryItem = {
	category: string;
	name: string;
	standard: string;
	total: number;
	passed: number;
	failed: number;
	unverified: number;
	inventoryTotal: number;
	cases: QualityCaseItem[];
};

export type QualityInventoryItem = {
	id: string;
	category: string;
	source: "go" | "web" | "e2e" | string;
	file: string;
	name: string;
	title: string;
	latestStatus: QualityStatus | "";
	runCount: number;
	failCount: number;
};

export type QualityRunItem = {
	id: string;
	triggerScope: string;
	runStatus: QualityRunStatus;
	totalCount: number;
	passedCount: number;
	failedCount: number;
	unverifiedCount: number;
	testTotalCount: number;
	testPassedCount: number;
	testFailedCount: number;
	testUnverifiedCount: number;
	durationMs: number;
	errorMessage: string;
	progressTotal: number;
	progressDone: number;
	currentCaseId: string;
	currentCaseCategory: string;
	currentCaseTitle: string;
	progressDetail: string;
	startedAt: string | null;
	finishedAt: string | null;
	status: number;
	createdAt: string | null;
	updatedAt: string | null;
};

export type QualityReportCase = {
	id: string;
	title: string;
	checks: string;
	standard: string;
	status: QualityStatus;
	reason: string;
	evidence: string;
	durationMs: number;
	knowledge: Array<{ file: string; title: string }>;
	tests?: Array<{ id: string; status: QualityStatus }>;
};

export type QualityReportCategory = {
	category: string;
	name: string;
	standard: string;
	total: number;
	passed: number;
	failed: number;
	unverified: number;
	cases: QualityReportCase[];
};

export type QualityReport = {
	generatedAt: string;
	durationMs: number;
	summary: {
		total: number;
		passed: number;
		failed: number;
		unverified: number;
		detail?: { total: number; passed: number; failed: number; unverified: number };
		byCategory: Record<string, { name: string; total: number; passed: number; failed: number; unverified: number }>;
	};
	knowledgeTotal: number;
	categories: QualityReportCategory[];
};

export type QualityRunDetail = QualityRunItem & { report?: QualityReport | null };

export type QualityCatalog = {
	categories: QualityCategoryItem[];
	inventory: QualityInventoryItem[];
	inventoryTotal: number;
	knowledgeTotal: number;
	latestRun: QualityRunItem | null;
};

export type QualityKnowledgeItem = {
	file: string;
	case: string;
	title: string;
	content: string;
};

export const qualityApi = {
	pathFilter: () => ({ queryKey: ["quality"] as const }),
	catalog: {
		queryOptions: () =>
			queryOptions({
				queryKey: ["quality", "catalog"],
				queryFn: () => apiRequest<QualityCatalog>("GET", "/quality/catalog"),
			}),
	},
	runs: {
		queryOptions: (params: { page?: number; pageSize?: number } = {}) =>
			queryOptions({
				queryKey: ["quality", "runs", params],
				queryFn: () => apiRequest<{ rows: QualityRunItem[]; total: number }>("GET", "/quality/runs", { query: params }),
				refetchInterval: (query) => (query.state.data?.rows.some((row) => row.runStatus === "running") ? 1500 : false),
			}),
	},
	run: {
		queryOptions: (id: string) =>
			queryOptions({
				queryKey: ["quality", "run", id],
				queryFn: () => apiRequest<QualityRunDetail>("GET", `/quality/runs/${id}`),
				enabled: Boolean(id),
				refetchInterval: (query) => (query.state.data?.runStatus === "running" ? 1000 : false),
			}),
	},
	knowledge: {
		queryOptions: () =>
			queryOptions({
				queryKey: ["quality", "knowledge"],
				queryFn: async () => (await apiRequest<{ rows: QualityKnowledgeItem[] }>("GET", "/quality/knowledge")).rows,
			}),
	},
	startRun: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (input: { categories?: string[]; cases?: string[] }) =>
					apiRequest<QualityRunDetail>("POST", "/quality/runs", { body: input }),
			}),
	},
};
