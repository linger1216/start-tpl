import { mutationOptions, queryOptions } from "@tanstack/react-query";
import { apiRequest } from "./client";

export type ImportParseColumn = {
	key: string;
	label: string;
};

export type ImportParseImage = {
	fileId: string;
	url: string;
	name: string;
	contentType: string;
};

/** 单元格：文本与图片放在一起，按列顺序与 columns 一一对应；空单元格为 null。 */
export type ImportParseCell = {
	text?: string;
	images?: ImportParseImage[];
};

export type ImportParseRow = {
	excelRow: number;
	cells: (ImportParseCell | null)[];
	flags: string[];
};

export type ImportParseColumnProfile = {
	type: string;
	nonEmpty: number;
	total: number;
	unique: number;
	imageCount: number;
	samples: string[];
};

export type ImportParseMergeSourceProfile = {
	type: string;
	nonEmpty: number;
	unique: number;
	samples: string[];
};

export type ImportParseMergeSource = {
	columnIndex: number;
	sourceLabel: string;
	targetKey: string;
	targetLabel: string;
	match: string;
	confidence: number;
	profile: ImportParseMergeSourceProfile;
};

export type ImportParseMergeSheet = {
	sheetIndex: number;
	sheetName: string;
	rowCount: number;
	columns: ImportParseMergeSource[];
};

export type ImportParseMergeColumn = {
	key: string;
	label: string;
	filledRows: number;
	totalRows: number;
	type: string;
	unique: number;
	imageCount: number;
	samples: string[];
	sourceCount: number;
	warnings: string[];
};

export type ImportParseMergePlan = {
	sheets: ImportParseMergeSheet[];
	columns: ImportParseMergeColumn[];
	sheetCount: number;
	templateCount: number;
	ignoredCount: number;
};

export type ImportParseMergeOverride = {
	sheetIndex: number;
	columnIndex: number;
	action: "ignore" | "separate" | "map";
	targetLabel: string;
};

export type ImportParseSheet = {
	index: number;
	name: string;
	hidden: boolean;
	rowCount: number;
	columnCount: number;
	included: boolean;
	headerStartRow: number;
	headerEndRow: number;
	dataStartRow: number;
	fillMerged: boolean;
	confidence: string;
	reasons: string[];
	headers: string[];
	summary: boolean;
};

export type ParseImportWorkbookResult = {
	sessionId: string;
	fileName: string;
	fileSize: number;
	sheets: ImportParseSheet[];
};

export type ImportParseSheetSetting = {
	index: number;
	included: boolean;
	headerStartRow: number;
	headerEndRow: number;
	dataStartRow: number;
	fillMerged: boolean;
};

export type ImportParseWarning = {
	sheet: string;
	row: number;
	code: string;
	message: string;
};

export type ImportParseReport = {
	sheetTotal: number;
	sheetIncluded: number;
	rowTotal: number;
	blankRows: number;
	summaryRows: number;
	warningCount: number;
	durationMs: number;
	warnings: ImportParseWarning[];
};

export type ImportParseDatasetSheet = {
	index: number;
	name: string;
	rowCount: number;
	columns: ImportParseColumn[];
	profiles: ImportParseColumnProfile[];
};

export type ImportParseDatasetView = {
	datasetId: string;
	fileName: string;
	fileSize: number;
	createdAt: string;
	report: ImportParseReport;
	sheets: ImportParseDatasetSheet[];
	activeSheetIndex: number;
	confirmed: boolean;
	merged: boolean;
	mergePlan?: ImportParseMergePlan | null;
	rows: ImportParseRow[];
	page: number;
	pageSize: number;
	totalRows: number;
};

const PARSE_TIMEOUT_MS = 300_000;

export const importParseApi = {
	parse: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: async ({ file, onProgress }: { file: File; onProgress?: (percent: number) => void }) => {
					const form = new FormData();
					form.append("file", file);
					return apiRequest<ParseImportWorkbookResult>("POST", "/import-parse/sessions", {
						body: form,
						timeoutMs: PARSE_TIMEOUT_MS,
						onUploadProgress: onProgress,
					});
				},
			}),
	},
	previewDataset: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: async ({
					sessionId,
					sheets,
					mergeSheets,
					excludeSummaryRows,
					mergeOverrides,
				}: {
					sessionId: string;
					sheets: ImportParseSheetSetting[];
					mergeSheets?: boolean;
					excludeSummaryRows?: boolean;
					mergeOverrides?: ImportParseMergeOverride[];
				}) =>
					apiRequest<ImportParseDatasetView>(
						"POST",
						`/import-parse/sessions/${encodeURIComponent(sessionId)}/previews`,
						{ body: { sheets, mergeSheets, excludeSummaryRows, mergeOverrides }, timeoutMs: PARSE_TIMEOUT_MS },
					),
			}),
	},
	confirmDataset: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: async ({
					datasetId,
					sheetIndex,
					page,
					pageSize,
				}: {
					datasetId: string;
					sheetIndex: number;
					page: number;
					pageSize: number;
				}) =>
					apiRequest<ImportParseDatasetView>(
						"POST",
						`/import-parse/datasets/${encodeURIComponent(datasetId)}/confirms`,
						{ query: { sheetIndex, page, pageSize }, timeoutMs: PARSE_TIMEOUT_MS },
					),
			}),
	},
	exportDataset: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: ({ datasetId }: { datasetId: string }) =>
					apiRequest<{ fileBase64: string; fileName: string }>(
						"POST",
						`/import-parse/datasets/${encodeURIComponent(datasetId)}/exports`,
						{ timeoutMs: PARSE_TIMEOUT_MS },
					),
			}),
	},
	dataset: {
		queryKey: (datasetId: string, sheetIndex: number, page: number, pageSize: number) => [
			"import-parse",
			"dataset",
			datasetId,
			sheetIndex,
			page,
			pageSize,
		],
		queryOptions: (datasetId: string, sheetIndex: number, page: number, pageSize: number) =>
			queryOptions({
				queryKey: importParseApi.dataset.queryKey(datasetId, sheetIndex, page, pageSize),
				queryFn: () =>
					apiRequest<ImportParseDatasetView>("GET", `/import-parse/datasets/${encodeURIComponent(datasetId)}`, {
						query: { sheetIndex, page, pageSize },
					}),
				enabled: Boolean(datasetId),
			}),
	},
};
