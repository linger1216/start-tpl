import { mutationOptions, queryOptions } from "@tanstack/react-query";

import { apiRequest } from "./client";

export type NoticeTemplate = {
	id: string;
	code: string;
	name: string;
	title: string;
	body: string;
	path: string;
	level: "info" | "success" | "warn" | "danger";
	remark: string;
	status: number;
	createdAt: string | null;
	updatedAt: string | null;
};

export type NoticeTemplateInput = {
	code: string;
	name: string;
	title: string;
	body: string;
	path: string;
	level: NoticeTemplate["level"];
	remark: string;
	status: number;
};

export const noticeTemplateApi = {
	pathFilter: () => ({ queryKey: ["notice-template"] as const }),
	list: {
		queryOptions: (params: { keyword?: string; status?: number } = {}) =>
			queryOptions({
				queryKey: ["notice-template", "list", params],
				queryFn: async () =>
					(await apiRequest<{ rows: NoticeTemplate[] }>("GET", "/notice-templates", { query: params })).rows,
			}),
	},
	create: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (input: NoticeTemplateInput) =>
					apiRequest<NoticeTemplate>("POST", "/notice-templates", { body: input }),
			}),
	},
	update: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: ({ id, input }: { id: string; input: NoticeTemplateInput }) =>
					apiRequest<NoticeTemplate>("PUT", `/notice-templates/${id}`, { body: input }),
			}),
	},
	remove: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (id: string) => apiRequest("DELETE", `/notice-templates/${id}`),
			}),
	},
};

export type UserSessionItem = {
	id: string;
	ip: string;
	userAgent: string;
	createdAt: string | null;
	expiresAt: string | null;
	riskLevel: "low" | "medium" | "high";
	riskReasons: string[];
};

export const userSecurityApi = {
	sessions: {
		queryOptions: (userId: string) =>
			queryOptions({
				queryKey: ["user", "sessions", userId],
				queryFn: async () => (await apiRequest<{ rows: UserSessionItem[] }>("GET", `/users/${userId}/sessions`)).rows,
				enabled: Boolean(userId),
			}),
	},
	unlock: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (userId: string) => apiRequest<{ success: boolean }>("DELETE", `/users/${userId}/lockout`),
			}),
	},
	revokeAll: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (userId: string) => apiRequest<{ removed: number }>("DELETE", `/users/${userId}/sessions`),
			}),
	},
	revokeOne: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: ({ userId, sessionId }: { userId: string; sessionId: string }) =>
					apiRequest<{ success: boolean }>("DELETE", `/users/${userId}/sessions/${sessionId}`),
			}),
	},
};

export type ExportResource = "users" | "dicts" | "logs" | "notice_templates";

export const EXPORT_RESOURCE_LABELS: Record<ExportResource, string> = {
	users: "用户台账",
	dicts: "字典",
	logs: "审计日志",
	notice_templates: "通知模板",
};

export type ExportTask = {
	id: string;
	name: string;
	resource: ExportResource;
	filters: string;
	fileName: string;
	fileSize: number;
	taskStatus: "success" | "failed";
	errorMessage: string;
	createdAt: string | null;
	updatedAt: string | null;
};

export const exportTaskApi = {
	pathFilter: () => ({ queryKey: ["export-task"] as const }),
	page: {
		queryOptions: (params: { keyword?: string; page?: number; pageSize?: number }) =>
			queryOptions({
				queryKey: ["export-task", "page", params],
				queryFn: () => apiRequest<{ rows: ExportTask[]; total: number }>("GET", "/export-tasks", { query: params }),
			}),
	},
	create: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (input: { name: string; resource: ExportResource; filters: Record<string, string> }) =>
					apiRequest<ExportTask>("POST", "/export-tasks", { body: input }),
			}),
	},
	download: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (id: string) =>
					apiRequest<{ url: string; fileName: string }>("GET", `/export-tasks/${id}/download`),
			}),
	},
	remove: {
		mutationOptions: () =>
			mutationOptions({
				mutationFn: (id: string) => apiRequest("DELETE", `/export-tasks/${id}`),
			}),
	},
};
