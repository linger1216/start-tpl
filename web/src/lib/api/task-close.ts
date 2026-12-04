/**
 * 任务闭环 REST 适配:保留旧 `trpc.taskClose.*` 的调用形状,实际走 `/api/v1`。
 *
 * 后端 `data` 直接是对象 / 数组(列表是 `{items,total,...}`、模板是 `{rows}`),
 * 旧组件按 tRPC 的输出形状消费;形状不一致的地方在这里收口,调用点不各自转换。
 */
import { mutationOptions, queryOptions, type UseMutationOptions } from "@tanstack/react-query";
import type { WorkflowPayload, WorkflowStatus } from "#/lib/task/close-spec";
import type { TaskReminderConfig } from "#/lib/task/reminder-spec";
import type { ReportValue, TaskReportSchema } from "#/lib/task/report-spec";
import { apiRequest } from "./client";

type QueryExtra = Record<string, unknown>;
type ReportFilterInput = { field: string; value: unknown };

/** 旧组件的任务卡片 / 详情子任务需要的字段。 */
export type TaskBriefItem = {
	id: string;
	name: string;
	description: string;
	status: string;
	statusLabel: string;
	creatorId: string;
	creatorName: string | null;
	executorName: string | null;
	dueAt: string | null;
	createdAt: string | null;
	priority: number | null;
	terminal: boolean;
	childCount: number;
	hasMyAction: boolean;
	canRemove: boolean;
};

export type TaskListResult = {
	items: TaskBriefItem[];
	total: number;
	stats: {
		total: number;
		recentCreated: number;
		dueSoon: number;
		overdue: number;
		pendingMine: number;
	};
};

export type TaskListInput = {
	status?: string;
	startTime?: string;
	endTime?: string;
	keyword?: string;
	mine?: boolean;
	pending?: boolean;
	priority?: number[];
	deadline?: "soon" | "overdue";
	page?: number;
	pageSize?: number;
};

export type TaskDetailChild = {
	id: string;
	name: string;
	description: string;
	status: string;
	statusLabel: string;
	creatorId: string;
	creatorName: string | null;
	executorName: string | null;
	dueAt: string | null;
	createdAt: string | null;
	priority: number | null;
	terminal: boolean;
	childCount: number;
};

export type TaskActionItem = {
	id: string;
	rootActionId: string;
	isLocking: boolean;
	fromStatus: string | null;
	toStatus: string | null;
	creatorId: string;
	creatorName: string | null;
	assigneeId: string;
	assigneeName: string | null;
	status: string;
};

export type TaskPermissions = {
	isAdmin: boolean;
	locked: boolean;
	transitions: string[];
	actionTargets: string[];
	isParticipant: boolean;
	canInitiateConsult: boolean;
	canDispatch: boolean;
	canManage: boolean;
	canRemoveChildren: boolean;
	canTransfer: boolean;
};

export type TaskDetailData = {
	task: {
		id: string;
		name: string;
		description: string;
		status: string;
		statusLabel: string;
		creatorId: string;
		creatorName: string | null;
		executorId: string | null;
		executorName: string | null;
		parentId: string | null;
		dueAt: string | null;
		createdAt: string | null;
		updatedAt: string | null;
		priority: number | null;
		terminal: boolean;
		payload: unknown;
		workflow: WorkflowPayload;
		reportSchema: unknown;
		reminderConfig: TaskReminderConfig;
	};
	links: Array<{ kind: "link"; url: string }>;
	attachments: TaskAttachmentRow[];
	own: {
		links: Array<{ kind: "link"; url: string }>;
		attachments: TaskAttachmentRow[];
		attachmentIds: string[];
	};
	children: TaskDetailChild[];
	childrenCount: number;
	members: Array<{ userId: string; name: string | null }>;
	actions: TaskActionItem[];
	reached: Array<{ status: string; at: string | null }>;
	permissions: TaskPermissions;
	meId: string;
};

export type TaskAttachmentRow = {
	id: string;
	name: string;
	size: number;
	contentType?: string | null;
};

/** 填报详情(`reportGet`)的形状;`null` = 这条任务没绑填报。 */
export type TaskReportData = {
	report: {
		id: string;
		taskId: string;
		draft: unknown;
		synced: unknown;
		revision: number;
		createdAt: string | null;
		updatedAt: string | null;
	};
	template: { id: string; schema: TaskReportSchema };
	files: TaskAttachmentRow[];
	canEdit: boolean;
	canSubmitToParent: boolean;
	syncedChildren: Array<{
		taskId: string;
		name: string;
		executorName: string | null;
		payload: unknown;
		submitted: boolean;
		filter: ReportFilterInput[];
	}>;
	parentParticipates: boolean;
	composed: Array<{
		row: Record<string, ReportValue>;
		owner: string | null;
		ownerName: string;
		status: "parent" | "submitted" | "pending";
	}>;
	hasChildren: boolean;
	allocationRows: Array<Record<string, ReportValue>>;
	excelSources: Array<{ taskId: string; ownerName: string; fileId: string; submitted: boolean }>;
};

export type TaskReportTemplateRow = {
	id: string;
	name: string;
	creator_id: string;
	payload: unknown;
	shared: number;
	canManage: boolean;
	createdAt: string | null;
	updatedAt: string | null;
};

export type TaskWorkflowRow = {
	id: string;
	name: string;
	payload: {
		name?: string;
		statuses: WorkflowStatus[];
		initial: string;
		edges: Array<{ from: string; to: string; who: string[]; via: "direct" | "action" }>;
	};
	builtin: boolean;
	createdAt: string | null;
	updatedAt: string | null;
};

type TaskWorkflowInput = {
	name: string;
	statuses: WorkflowStatus[];
	initial: string;
	edges: Array<{ from: string; to: string; who: string[]; via: "direct" | "action" }>;
};

type TaskMemberInput = { userId: string; role: "participant" | "executor"; filter?: unknown };

type TaskCreateInput = {
	name: string;
	description?: string | null;
	dueAt?: string | null;
	priority?: number | null;
	workflowId: string;
	members?: TaskMemberInput[];
	payload?: { links: Array<{ kind: string; url: string }>; attachments: string[] };
	report?: { reportId: string; rows?: unknown; filter?: ReportFilterInput[] };
	reminderConfig?: TaskReminderConfig;
};

type TaskUpdateInput = {
	id: string;
	name: string;
	description?: string | null;
	dueAt?: string | null;
	priority?: number | null;
	payload?: { links: Array<{ kind: string; url: string }>; attachments: string[] };
	expectedPayload?: unknown;
	reminderConfig?: TaskReminderConfig;
};

type DispatchTargetInput = {
	userId: string;
	mode?: "filter" | "manual";
	filter?: ReportFilterInput[];
	rowIndexes?: number[];
};

type ReminderPreviewInput = {
	executor: {
		cadence: string;
		time: string;
		daysBefore: number;
		channels: readonly string[];
	};
	dueAt: string;
};

type ReportTemplateRaw = {
	id: string;
	name: string;
	payload: unknown;
	shared: boolean;
	creatorId: string;
	canManage: boolean;
	createdAt: string | null;
	updatedAt: string | null;
};

type ReportExcelIssue = {
	row?: number | null;
	field?: string;
	message: string;
	excelRow?: number | null;
};

type ReportExcelResult = {
	value: unknown;
	issues: ReportExcelIssue[];
	excel?: { sheetName: string; rowCount: number; sheetNames: string[] };
};

type ReportExcelSource = ({ taskId: string } | { reportId: string }) & { templateOnly?: boolean };
type ReportPreviewSource = ({ taskId: string } | { reportId: string }) & { fileBase64: string };

/** 查询项带 `queryFilter`:旧组件用 `xxx.queryFilter(input)` 做 invalidate。 */
const taskQuery = <T>(key: unknown[], queryFn: () => Promise<T>) => queryOptions({ queryKey: key, queryFn });

const taskMutation =
	<TInput, TResult>(mutationFn: (input: TInput) => Promise<TResult>) =>
	(options?: Omit<UseMutationOptions<TResult, Error, TInput>, "mutationFn">) =>
		mutationOptions<TResult, Error, TInput>({ mutationFn, ...options });

const reportExcelBody = (input: ReportExcelSource) =>
	input.templateOnly === undefined ? {} : { templateOnly: input.templateOnly };

export const taskCloseTables = {
	pathFilter: () => ({ queryKey: ["taskClose"] }),

	taskList: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "taskList"] }),
		queryOptions: (input: TaskListInput, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "taskList", input], () =>
				apiRequest<TaskListResult>("GET", "/tasks", {
					query: {
						...input,
						priority: input.priority?.length ? input.priority.join(",") : undefined,
					},
				}),
			),
			...options,
		}),
	},
	taskGet: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "taskGet"] }),
		queryOptions: (input: { id: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "taskGet", input], () => apiRequest<TaskDetailData>("GET", `/tasks/${input.id}`)),
			...options,
		}),
	},
	taskChildrenList: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "taskChildrenList"] }),
		queryOptions: (
			input: { taskId: string; keyword?: string; page?: number; pageSize?: number },
			options?: QueryExtra,
		) => ({
			...taskQuery(["taskClose", "taskChildrenList", input], () =>
				apiRequest<{ items: TaskDetailChild[]; total: number }>("GET", `/tasks/${input.taskId}/children`, {
					query: { keyword: input.keyword, page: input.page, pageSize: input.pageSize },
				}),
			),
			...options,
		}),
	},
	taskDefaults: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "taskDefaults"] }),
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(["taskClose", "taskDefaults"], () =>
				apiRequest<{ dueAt: string | null; priority: number }>("GET", "/tasks/defaults"),
			),
			...options,
		}),
	},
	reportFileUrl: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "reportFileUrl"] }),
		queryOptions: (input: { fileId: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "reportFileUrl", input], () =>
				apiRequest<{
					url: string;
					originName: string;
					contentType: string | null;
					size: number;
					ext: string | null;
				}>("GET", `/task-report-files/${input.fileId}/url`),
			),
			...options,
		}),
	},
	menuBadge: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "menuBadge"] }),
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(["taskClose", "menuBadge"], () => apiRequest<{ count: number }>("GET", "/task-actions/badge")),
			...options,
		}),
	},
	attachmentUrl: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "attachmentUrl"] }),
		queryOptions: (input: { taskId: string; fileId: string; download?: boolean }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "attachmentUrl", input], () =>
				apiRequest<{
					url: string;
					originName: string;
					contentType: string | null;
					size: number;
					ext: string | null;
				}>("GET", `/tasks/${input.taskId}/attachments/${input.fileId}/url`, {
					query: { download: input.download },
				}),
			),
			...options,
		}),
	},

	taskCreate: {
		mutationOptions: taskMutation((input: TaskCreateInput) => {
			const { reminderConfig, ...rest } = input;
			return apiRequest<{ id: string }>("POST", "/tasks", {
				body: {
					...rest,
					description: rest.description ?? "",
					dueAt: rest.dueAt ?? "",
					reminders: reminderConfig,
				},
			});
		}),
	},
	taskUpdate: {
		mutationOptions: taskMutation(async (input: TaskUpdateInput) => {
			const { id, reminderConfig, priority, ...rest } = input;
			// 后端用 `*string` + `ClearDueAt` 表达清空:null 会被当成「不改」,空串才是清空。
			const body: Record<string, unknown> = {
				...rest,
				description: rest.description === null ? "" : rest.description,
				dueAt: rest.dueAt === null ? "" : rest.dueAt,
				reminders: reminderConfig,
			};
			// priority 为 null 表示显式清空,用 clearPriority 表达;不传 priority。
			if (priority === null) body.clearPriority = true;
			else if (priority !== undefined) body.priority = priority;
			const result = await apiRequest<{ success: boolean; syncedChildren?: number }>("PUT", `/tasks/${id}`, { body });
			return { success: result.success, syncedChildren: result.syncedChildren ?? 0 };
		}),
	},
	taskRemove: {
		mutationOptions: taskMutation((input: { id: string }) =>
			apiRequest<{ success: boolean; deletedCount: number }>("DELETE", `/tasks/${input.id}`),
		),
	},
	taskAttach: {
		mutationOptions: taskMutation(
			async (input: { id: string; attachments: string[]; expectedAttachments?: string[] }) => {
				const { id, ...body } = input;
				const result = await apiRequest<{ success: boolean; syncedChildren?: number }>(
					"POST",
					`/tasks/${id}/attachments`,
					{ body },
				);
				return { success: result.success, syncedChildren: result.syncedChildren ?? 0 };
			},
		),
	},
	taskTransit: {
		mutationOptions: taskMutation((input: { id: string; to: string }) =>
			apiRequest<{ success: boolean }>("POST", `/tasks/${input.id}/transitions`, {
				body: { toStatus: input.to },
			}),
		),
	},
	taskTransfer: {
		mutationOptions: taskMutation((input: { taskId: string; userId: string }) =>
			apiRequest<{ success: boolean }>("POST", `/tasks/${input.taskId}/transfer`, {
				body: { userId: input.userId },
			}),
		),
	},
	taskDispatch: {
		mutationOptions: taskMutation(
			(input: { taskId: string; targets: DispatchTargetInput[]; expectedRevision?: number }) =>
				apiRequest<{ childIds: string[] }>("POST", `/tasks/${input.taskId}/dispatch`, {
					body: {
						...(input.expectedRevision !== undefined ? { expectedRevision: input.expectedRevision } : {}),
						targets: input.targets.map((target) => {
							const mode = target.mode ?? "filter";
							return mode === "manual"
								? { userId: target.userId, mode, rowIndexes: target.rowIndexes ?? [] }
								: { userId: target.userId, mode, filter: target.filter ?? [] };
						}),
					},
				}).then((result) => ({ taskIds: result.childIds })),
		),
	},

	actionCreate: {
		mutationOptions: taskMutation(
			(input: {
				taskId: string;
				toStatus: string | null;
				assigneeId: string;
				nextAssigneeIds?: string[];
				flowMode?: string;
			}) =>
				apiRequest<{ id: string }>("POST", `/tasks/${input.taskId}/actions`, {
					body: {
						toStatus: input.toStatus ?? "",
						assigneeId: input.assigneeId,
						nextAssigneeIds: input.nextAssigneeIds ?? [],
						flowMode: input.flowMode ?? "",
					},
				}),
		),
	},
	actionRespond: {
		mutationOptions: taskMutation((input: { taskId: string; id: string; approved: boolean; reason: string | null }) =>
			apiRequest<{ success: boolean; commentId?: string }>(
				"POST",
				`/tasks/${input.taskId}/actions/${input.id}/respond`,
				{ body: { approved: input.approved, reason: input.reason ?? "" } },
			),
		),
	},
	actionView: {
		mutationOptions: taskMutation((input: { taskId: string; id: string }) =>
			apiRequest<{ success: boolean }>("POST", `/tasks/${input.taskId}/actions/${input.id}/view`),
		),
	},
	actionReply: {
		mutationOptions: taskMutation(
			(input: { taskId: string; id: string; content: string; attachments?: string[]; mentionIds?: string[] }) =>
				apiRequest<{ success: boolean; commentId?: string }>(
					"POST",
					`/tasks/${input.taskId}/actions/${input.id}/reply`,
					{ body: { content: input.content, attachments: input.attachments, mentionIds: input.mentionIds } },
				),
		),
	},
	actionWithdraw: {
		mutationOptions: taskMutation((input: { taskId: string; id: string }) =>
			apiRequest<{ success: boolean }>("POST", `/tasks/${input.taskId}/actions/${input.id}/withdraw`),
		),
	},

	commentList: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "commentList"] }),
		queryOptions: (input: { taskId: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "commentList", input], async () => {
				const result = await apiRequest<{
					items: Array<{
						id: string;
						taskId: string;
						authorId: string;
						authorName: string | null;
						content: string;
						attachments: TaskAttachmentRow[];
						createdAt: string | null;
					}>;
				}>("GET", `/tasks/${input.taskId}/comments`);
				return result.items;
			}),
			...options,
		}),
	},
	commentCreate: {
		mutationOptions: taskMutation(
			(input: { taskId: string; content: string; attachments?: string[]; mentionIds?: string[] }) =>
				apiRequest<{ id: string; mentionIds: string[] }>("POST", `/tasks/${input.taskId}/comments`, {
					body: {
						content: input.content,
						attachments: input.attachments,
						mentionIds: input.mentionIds,
					},
				}),
		),
	},
	commentRemove: {
		mutationOptions: taskMutation((input: { taskId: string; id: string }) =>
			apiRequest<{ success: boolean }>("DELETE", `/tasks/${input.taskId}/comments/${input.id}`),
		),
	},
	logList: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "logList"] }),
		queryOptions: (input: { taskId: string; page?: number; pageSize?: number }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "logList", input], () =>
				apiRequest<{
					items: Array<{
						id: string;
						event: string;
						fromStatus: string | null;
						toStatus: string | null;
						targetId: string | null;
						targetName: string | null;
						actorId: string;
						actorName: string | null;
						detail: unknown;
						excerpt: string | null;
						createdAt: string | null;
					}>;
					total: number;
				}>("GET", `/tasks/${input.taskId}/logs`, {
					query: { page: input.page, pageSize: input.pageSize },
				}),
			),
			...options,
		}),
	},

	memberAdd: {
		mutationOptions: taskMutation((input: { taskId: string; userIds: string[] }) =>
			apiRequest<{ success: boolean }>("POST", `/tasks/${input.taskId}/members`, {
				body: { userIds: input.userIds },
			}),
		),
	},
	memberRemove: {
		mutationOptions: taskMutation((input: { taskId: string; userId: string }) =>
			apiRequest<{ success: boolean }>("DELETE", `/tasks/${input.taskId}/members/${input.userId}`),
		),
	},

	reminderRulePreview: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "reminderRulePreview"] }),
		queryOptions: (input: ReminderPreviewInput, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "reminderRulePreview", input], () =>
				apiRequest<{ times: string[]; total: number; last: string | null; known: boolean }>(
					"GET",
					"/tasks/reminder-rule/preview",
					{
						query: {
							cadence: input.executor.cadence,
							time: input.executor.time,
							daysBefore: input.executor.daysBefore,
							channels: input.executor.channels.join(","),
							dueAt: input.dueAt,
						},
					},
				),
			),
			...options,
		}),
	},
	taskReminderSchedulePreview: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "taskReminderSchedulePreview"] }),
		queryOptions: (input: { taskId: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "taskReminderSchedulePreview", input], () =>
				apiRequest<{
					total: number;
					items: Array<{
						id: string;
						reminder: string;
						scheduledAt: string | null;
						recipientName: string;
						channels: string[];
					}>;
					last: string | null;
				}>("GET", `/tasks/${input.taskId}/reminders/preview`),
			),
			...options,
		}),
	},
	reminderHistory: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "reminderHistory"] }),
		queryOptions: (input: { taskId: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "reminderHistory", input], () =>
				apiRequest<{
					planned: Array<{
						kind: string;
						id: string;
						reminder: string;
						scheduledAt: string | null;
						recipientId: string;
						recipientName: string;
						channels: string[];
					}>;
					records: Array<{
						kind: string;
						id: string;
						senderId: string;
						senderName: string;
						recipientId: string;
						recipientName: string;
						channel: string;
						status: string;
						error: string | null;
						createdAt: string | null;
					}>;
					plannedTotal: number;
				}>("GET", `/tasks/${input.taskId}/reminders/history`),
			),
			...options,
		}),
	},
	reminderSend: {
		mutationOptions: taskMutation(
			(input: { taskId: string; recipientIds: string[]; channels: string[]; requestId: string }) =>
				apiRequest<{
					results: Array<{ recipientId: string; status: "sent" | "cooldown" | "reused"; notificationId?: string }>;
				}>("POST", `/tasks/${input.taskId}/reminders`, {
					body: {
						recipientIds: input.recipientIds,
						channels: input.channels,
						requestId: input.requestId,
					},
				}),
		),
	},

	reportGet: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "reportGet"] }),
		queryOptions: (input: { taskId: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "reportGet", input], () =>
				apiRequest<TaskReportData | null>("GET", `/tasks/${input.taskId}/report`),
			),
			...options,
		}),
	},
	reportSaveDraft: {
		mutationOptions: taskMutation((input: { taskId: string; revision: number; draft: unknown }) =>
			apiRequest<{ revision: number }>("PUT", `/tasks/${input.taskId}/report/draft`, {
				body: { revision: input.revision, draft: input.draft },
			}),
		),
	},
	reportSubmitToParent: {
		mutationOptions: taskMutation((input: { taskId: string }) =>
			apiRequest<{ pushed: number; syncedAt: string | null }>("POST", `/tasks/${input.taskId}/report/submit`),
		),
	},
	reportSetParentParticipation: {
		mutationOptions: taskMutation((input: { taskId: string; enabled: boolean }) =>
			apiRequest<{ parentParticipates: boolean }>("POST", `/tasks/${input.taskId}/report/parent-participation`, {
				body: { enabled: input.enabled },
			}),
		),
	},
	reportClearParentDraft: {
		mutationOptions: taskMutation((input: { taskId: string; revision: number }) =>
			apiRequest<{ revision: number; parentParticipates: boolean }>(
				"POST",
				`/tasks/${input.taskId}/report/clear-parent-draft`,
				{ body: { revision: input.revision } },
			),
		),
	},
	reportExcelDownload: {
		mutationOptions: taskMutation((input: ReportExcelSource) =>
			"taskId" in input
				? apiRequest<{ fileBase64: string; fileName?: string }>("POST", `/tasks/${input.taskId}/report/export`, {
						body: reportExcelBody(input),
					})
				: apiRequest<{ fileBase64: string; fileName?: string }>(
						"POST",
						`/task-report-templates/${input.reportId}/export`,
					),
		),
	},
	reportExcelPreview: {
		mutationOptions: taskMutation((input: ReportPreviewSource) =>
			"taskId" in input
				? apiRequest<ReportExcelResult>("POST", `/tasks/${input.taskId}/report/excel/preview`, {
						body: { fileBase64: input.fileBase64 },
					})
				: apiRequest<ReportExcelResult>("POST", `/task-report-templates/${input.reportId}/excel/preview`, {
						body: { fileBase64: input.fileBase64 },
					}),
		),
	},

	reportTemplateList: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "reportTemplateList"] }),
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(["taskClose", "reportTemplateList"], async () => {
				const rows = (await apiRequest<{ rows: ReportTemplateRaw[] }>("GET", "/task-report-templates")).rows;
				return rows.map(
					(row): TaskReportTemplateRow => ({
						id: row.id,
						name: row.name,
						creator_id: row.creatorId,
						payload: row.payload,
						shared: row.shared ? 1 : 0,
						canManage: row.canManage,
						createdAt: row.createdAt,
						updatedAt: row.updatedAt,
					}),
				);
			}),
			...options,
		}),
	},
	reportTemplateCreate: {
		mutationOptions: taskMutation((input: { name: string; payload: unknown; shared?: boolean }) =>
			apiRequest<{ id: string }>("POST", "/task-report-templates", { body: input }),
		),
	},
	reportTemplateUpdate: {
		mutationOptions: taskMutation((input: { id: string; name?: string; payload?: unknown; shared?: boolean }) => {
			const { id, ...body } = input;
			return apiRequest<{ success: boolean }>("PUT", `/task-report-templates/${id}`, { body });
		}),
	},
	reportTemplateRemove: {
		mutationOptions: taskMutation((input: { id: string }) =>
			apiRequest<{ success: boolean }>("DELETE", `/task-report-templates/${input.id}`),
		),
	},

	workflowList: {
		queryFilter: (_input?: unknown) => ({ queryKey: ["taskClose", "workflowList"] }),
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(["taskClose", "workflowList"], async () => {
				const rows = (await apiRequest<{ rows: TaskWorkflowRow[] }>("GET", "/task-workflows")).rows;
				return rows.map((row) => ({ ...row, payload: row.payload }));
			}),
			...options,
		}),
	},
	workflowCreate: {
		mutationOptions: taskMutation((input: TaskWorkflowInput) =>
			apiRequest<{ id: string }>("POST", "/task-workflows", { body: input }),
		),
	},
	workflowUpdate: {
		mutationOptions: taskMutation((input: { id: string } & TaskWorkflowInput) => {
			const { id, ...body } = input;
			return apiRequest<{ success: boolean }>("PUT", `/task-workflows/${id}`, { body });
		}),
	},
	workflowRemove: {
		mutationOptions: taskMutation((input: { id: string }) =>
			apiRequest<{ success: boolean }>("DELETE", `/task-workflows/${input.id}`),
		),
	},
};
