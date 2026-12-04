/**
 * 任务闭环 REST 数据访问层。
 *
 * 后端 `data` 直接是对象 / 数组(列表是 `{items,total,...}`、模板是 `{rows}`),
 * 形状不一致的地方在这里收口,调用点不各自转换。
 */
import { mutationOptions, queryOptions, type UseMutationOptions } from "@tanstack/react-query";
import type { TaskLogItem } from "#/lib/task/close-log";
import type { WorkflowPayload } from "#/lib/task/close-spec";
import type { TaskActionItem } from "#/lib/task/close-view";
import type { TaskAttachment } from "#/lib/task/payload";
import type { TaskReminderConfig } from "#/lib/task/reminder-spec";
import type { ReportValue, TaskReportSchema } from "#/lib/task/report-spec";
import { apiRequest } from "./client";

type QueryExtra = Record<string, unknown>;
type ReportFilterInput = { field: string; value: unknown };

/** 文件下载地址接口的统一返回形状（填报文件与任务附件共用）。 */
type FileURLResult = {
	url: string;
	originName: string;
	contentType: string | null;
	size: number;
	ext: string | null;
};

/** 任务卡片 / 详情子任务共用的字段。 */
export type TaskCardItem = {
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

type TaskBriefItem = TaskCardItem & {
	hasMyAction: boolean;
	canRemove: boolean;
};

type TaskListResult = {
	items: TaskBriefItem[];
	total: number;
	stats: {
		dueSoon: number;
		overdue: number;
		pendingMine: number;
	};
};

type TaskListInput = {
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

type TaskDetailChild = TaskCardItem;

type TaskPermissions = {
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

type TaskDetailData = {
	task: Omit<TaskCardItem, "childCount"> & {
		executorId: string | null;
		parentId: string | null;
		updatedAt: string | null;
		workflow: WorkflowPayload;
		reminderConfig: TaskReminderConfig;
	};
	links: Array<{ kind: "link"; url: string }>;
	attachments: TaskAttachment[];
	own: {
		links: Array<{ kind: "link"; url: string }>;
		attachments: TaskAttachment[];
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
	template: {
		id: string;
		/**
		 * 已解析的结构快照:优先任务绑定时保存的 `payload.report.schema`;
		 * 老任务没有快照时,服务端回落到模板当前 payload 再下发。
		 * 前端拿到的永远是可直接渲染的 schema,不用自己再查模板。
		 */
		schema: TaskReportSchema;
	};
	files: TaskAttachment[];
	canEdit: boolean;
	canSubmitToParent: boolean;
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

export type TaskWorkflowRow = {
	id: string;
	name: string;
	payload: WorkflowPayload;
	builtin: boolean;
	createdAt: string | null;
	updatedAt: string | null;
};

type TaskWorkflowInput = WorkflowPayload & { name: string };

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
	/**
	 * 内容区乐观锁:打开编辑弹窗时的 links / attachments 基线。
	 * 服务端按「规范化后的内容区」比较,变了就返回冲突,避免覆盖别人的修改。
	 */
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

export type ReportTemplateRaw = {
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

/** 填报 Excel 的下载/预览地址：任务走 `/tasks/{id}/report…`，模板走 `/task-report-templates/{id}…`。 */
function reportSourcePath(input: { taskId: string } | { reportId: string }, suffix: string): string {
	return "taskId" in input
		? `/tasks/${input.taskId}/report${suffix}`
		: `/task-report-templates/${input.reportId}${suffix}`;
}

/** 裸 `queryOptions` 简写:查询键 + 请求函数。 */
const taskQuery = <T>(key: unknown[], queryFn: () => Promise<T>) => queryOptions({ queryKey: key, queryFn });

/** `mutationOptions` 简写:错误 / 成功回调由调用方传入。 */
const taskMutation =
	<TInput, TResult>(mutationFn: (input: TInput) => Promise<TResult>) =>
	(options?: Omit<UseMutationOptions<TResult, Error, TInput>, "mutationFn">) =>
		mutationOptions<TResult, Error, TInput>({ mutationFn, ...options });

export const taskClose = {
	/** 查询键前缀:invalidate 时匹配所有 `taskClose.*` 的查询变体。 */
	pathFilter: () => ({ queryKey: ["taskClose"] }),

	taskList: {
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
		queryOptions: (input: { id: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "taskGet", input], () => apiRequest<TaskDetailData>("GET", `/tasks/${input.id}`)),
			...options,
		}),
	},
	taskChildrenList: {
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
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(["taskClose", "taskDefaults"], () =>
				apiRequest<{ dueAt: string | null; priority: number }>("GET", "/tasks/defaults"),
			),
			...options,
		}),
	},
	reportFileUrl: {
		queryOptions: (input: { fileId: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "reportFileUrl", input], () =>
				apiRequest<FileURLResult>("GET", `/task-report-files/${input.fileId}/url`),
			),
			...options,
		}),
	},
	menuBadge: {
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(["taskClose", "menuBadge"], () => apiRequest<{ count: number }>("GET", "/task-actions/badge")),
			...options,
		}),
	},
	attachmentUrl: {
		queryOptions: (input: { taskId: string; fileId: string; download?: boolean }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "attachmentUrl", input], () =>
				apiRequest<FileURLResult>("GET", `/tasks/${input.taskId}/attachments/${input.fileId}/url`, {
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
			/**
			 * 下发子任务。
			 * `expectedRevision` 是母版填报的乐观锁:弹窗打开后填报若被别人改过,
			 * 服务端返回冲突,避免按过期数据行下发。
			 */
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
		queryOptions: (input: { taskId: string; page?: number; pageSize?: number }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "commentList", input], () =>
				apiRequest<{
					items: Array<{
						id: string;
						taskId: string;
						authorId: string;
						authorName: string | null;
						content: string;
						attachments: TaskAttachment[];
						createdAt: string | null;
					}>;
					total: number;
					page: number;
					pageSize: number;
				}>("GET", `/tasks/${input.taskId}/comments`, {
					query: { page: input.page, pageSize: input.pageSize },
				}),
			),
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
		queryOptions: (input: { taskId: string; page?: number; pageSize?: number }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "logList", input], () =>
				apiRequest<{ items: TaskLogItem[]; total: number }>("GET", `/tasks/${input.taskId}/logs`, {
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
			/**
			 * 手动发送提醒。`requestId` 由弹窗创建时生成一次,重试沿用同一个值 ——
			 * 服务端据此幂等,重复点击返回 `reused` 而不是重复发送。
			 */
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
		/** 填报详情;`null` = 这条任务没绑填报。schema 回落规则见 `TaskReportData.template`。 */
		queryOptions: (input: { taskId: string }, options?: QueryExtra) => ({
			...taskQuery(["taskClose", "reportGet", input], () =>
				apiRequest<TaskReportData | null>("GET", `/tasks/${input.taskId}/report`),
			),
			...options,
		}),
	},
	reportSaveDraft: {
		/**
		 * 保存填报草稿。`revision` 是乐观锁:期间被别人改过则返回 CONFLICT,
		 * 由界面提示「重新载入」,不静默覆盖。
		 */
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
			apiRequest<{ fileBase64: string; fileName?: string }>("POST", reportSourcePath(input, "/export"), {
				body: input.templateOnly === undefined ? {} : { templateOnly: input.templateOnly },
			}),
		),
	},
	reportExcelPreview: {
		/**
		 * 解析整份 xlsx,返回解析值与**全部校验问题**。
		 *
		 * 服务端读取单元格时会先做公式反转义(去掉导出时给 `=`/`+`/`-`/`@` 开头文本
		 * 前置的单引号),所以这里拿到的就是用户看到的原文;前端按「有任一 issue
		 * 就整批不落值」处理,不做部分导入。
		 */
		mutationOptions: taskMutation((input: ReportPreviewSource) =>
			apiRequest<ReportExcelResult>("POST", reportSourcePath(input, "/excel/preview"), {
				body: { fileBase64: input.fileBase64 },
			}),
		),
	},

	reportTemplateList: {
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(
				["taskClose", "reportTemplateList"],
				async () => (await apiRequest<{ rows: ReportTemplateRaw[] }>("GET", "/task-report-templates")).rows,
			),
			...options,
		}),
	},
	reportTemplateCreate: {
		mutationOptions: taskMutation((input: { name: string; payload: unknown; shared?: boolean }) =>
			apiRequest<{ id: string }>("POST", "/task-report-templates", { body: input }),
		),
	},
	reportTemplateUpdate: {
		mutationOptions: taskMutation((input: { id: string; name?: string; payload: unknown; shared?: boolean }) => {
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
		queryOptions: (options?: QueryExtra) => ({
			...taskQuery(["taskClose", "workflowList"], async () => {
				const rows = (await apiRequest<{ rows: TaskWorkflowRow[] }>("GET", "/task-workflows")).rows;
				return rows;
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
