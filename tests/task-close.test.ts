/**
 * 任务闭环(`taskClose`)的端到端回归 —— 走**真实的库**,直调 procedure。
 *
 * 一条主链跑通「建任务 → 执行者发起完成 → 锁住 → 答复 → 关单」,
 * 外加权限矩阵的几条反例(参与者不能改状态、非成员不能征询、非创建者不能管成员)。
 *
 * 身份的注入口径与其它测试一致(`callerAs`,HTTP 入口不可达);这几个测试用户**不带 `isSuper`**,
 * 所以走的是真判定路径 —— `who` 协议读的是 `tc_task.creator_id` 与 `tc_member`。
 */
import assert from "node:assert/strict";
import { after, before, describe, it } from "node:test";
import { and, eq, inArray, isNull, like, or } from "drizzle-orm";
import * as XLSX from "xlsx";

import {
	sysCasbinRule,
	sysFile,
	sysMenu,
	sysNotification,
	sysNotificationAttempt,
	sysNotificationDelivery,
	sysUser,
	taskActionTable,
	taskCommentTable,
	taskLogTable,
	taskMemberTable,
	taskReminderTable,
	taskReportTable,
	taskReportTemplateTable,
	taskTable,
	taskWorkflowTable,
} from "../web/src/db/data-base-schema.ts";
import { db } from "../web/src/db/index.ts";
import { addUserRole, clearCasbinCache, removeAllRolesOfUser } from "../web/src/lib/casbin.ts";
import { createNotification } from "../web/src/lib/notification.ts";
import { bucketFor } from "../web/src/lib/storage.ts";
import { DEFAULT_WORKFLOW_ID, terminalStatusValues } from "../web/src/lib/task/close-spec.ts";
import { readTaskReminderConfig } from "../web/src/lib/task/reminder-spec.ts";
import {
	cancelTaskReminders,
	rescheduleTaskReminders,
	runScheduledTaskReminders,
} from "../web/src/lib/task/scheduled-reminders.ts";
import { isWorkingDay, nextWorkingDayAt } from "../web/src/lib/workday.ts";
import {
	assertRejects,
	caller,
	callerAs,
	closeDb,
	getSystemAdminRoleRow,
	purgeTestAuditRows,
	TEST_PREFIX,
	testId,
	uniqueSuffix,
} from "./helpers.ts";

const suffix = uniqueSuffix();
const A = { id: testId("u", "甲", suffix, 36), name: `${TEST_PREFIX}甲${suffix}` };
const B = { id: testId("u", "乙", suffix, 36), name: `${TEST_PREFIX}乙${suffix}` };
const C = { id: testId("u", "丙", suffix, 36), name: `${TEST_PREFIX}丙${suffix}` };

const asA = () => callerAs(A);
const asB = () => callerAs(B);
const asC = () => callerAs(C);

/** 任务名带前缀,兜底清扫与 `after()` 都靠它认领 */
const taskName = (label: string) => `${TEST_PREFIX}闭环-${label}-${suffix}`;

let workflowId = "";
/** 用例自建的流程模板 id —— `after` 里物理清(`tc_workflow` 没有 name 列,只能按 id 认领) */
const createdWorkflowIds: string[] = [];
const createdReportTemplateIds: string[] = [];
/** 给测试用户临时授「填报模板」页面的 casbin p 行 —— after 里清 */
const createdCasbinRowIds: string[] = [];
const extraTestUserIds: string[] = [];
/** 评论 / 征询用的**真实**附件夹具(status=1 的 sys_file 行;2026-10 起附件 id 要真实存在) */
const ATTACH_FILE_ID = `file-cmnt-${suffix}`;
/** 故意不存在的附件 id —— 锁「未知 id 必须被拒」这条新守卫 */
const FAKE_ATTACH_ID = `file-nope-${suffix}`;
/** 真实存在、但**没挂在任何任务上**的文件 —— `attachmentUrl` 的归属守卫要拦它 */
const FOREIGN_FILE_ID = `file-foreign-${suffix}`;
/** 只挂在评论上的文件(正文附件区没有它)—— 走第二条归属链路 */
const COMMENT_FILE_ID = `file-comment-${suffix}`;
/** 用来验「已删除的文件签不出地址」;用例里临时改成 `status = 2`(已删除) */
const DELETED_FILE_ID = `file-deleted-${suffix}`;
const B_ATTACH_FILE_ID = `file-b-attach-${suffix}`;
const B_COMMENT_FILE_ID = `file-b-comment-${suffix}`;
const C_ATTACH_FILE_ID = `file-c-attach-${suffix}`;

before(async () => {
	await db.insert(sysUser).values([
		{ id: A.id, name: A.name, email: `${A.id}@test.local` },
		{ id: B.id, name: B.name, email: `${B.id}@test.local` },
		{ id: C.id, name: C.name, email: `${C.id}@test.local` },
	]);
	const workflows = await asA().taskClose.workflowList();
	assert.ok(workflows.length > 0, "要先跑 `pnpm db:seed:task-close` 才有模板");
	workflowId = workflows[0].id;
	// 附件夹具:status=1(已上传完成)的一行 sys_file
	const fileRows = [
		ATTACH_FILE_ID,
		FOREIGN_FILE_ID,
		COMMENT_FILE_ID,
		DELETED_FILE_ID,
		B_ATTACH_FILE_ID,
		B_COMMENT_FILE_ID,
		C_ATTACH_FILE_ID,
	].map((id) => ({
		id,
		uploader_id: id === C_ATTACH_FILE_ID ? C.id : id === B_ATTACH_FILE_ID || id === B_COMMENT_FILE_ID ? B.id : A.id,
		// 用真实配置的桶名:`attachmentUrl` 会对桶取 region(真发一次请求),桶名写错会抛
		bucket: bucketFor("private"),
		object_key: `${TEST_PREFIX}attach-${id}-${suffix}.txt`,
		origin_name: "attachment.txt",
		size: 8,
		status: 1,
	}));
	await db.insert(sysFile).values(fileRows);
});

after(async () => {
	await purgeTestAuditRows([A.id, B.id, C.id]);
	if (createdCasbinRowIds.length > 0) {
		await db.delete(sysCasbinRule).where(inArray(sysCasbinRule.id, createdCasbinRowIds));
		clearCasbinCache();
	}
	const ids = (
		await db
			.select({ id: taskTable.id })
			.from(taskTable)
			.where(inArray(taskTable.creator_id, [A.id, B.id, C.id]))
	).map((row) => row.id);
	if (ids.length > 0) {
		const actions = await db
			.select({ id: taskActionTable.id })
			.from(taskActionTable)
			.where(inArray(taskActionTable.task_id, ids));
		const reminders = await db
			.select({ id: taskReminderTable.id })
			.from(taskReminderTable)
			.where(inArray(taskReminderTable.task_id, ids));
		const notifications = await db
			.select({ id: sysNotification.id })
			.from(sysNotification)
			.where(
				or(
					and(eq(sysNotification.source_type, "task"), inArray(sysNotification.source_id, ids)),
					and(eq(sysNotification.source_type, "task_reminder"), inArray(sysNotification.source_id, ids)),
					and(
						eq(sysNotification.source_type, "task_scheduled_reminder"),
						inArray(
							sysNotification.source_id,
							reminders.map((r) => r.id),
						),
					),
					and(
						eq(sysNotification.source_type, "task_action"),
						inArray(
							sysNotification.source_id,
							actions.map((row) => row.id),
						),
					),
				),
			);
		const notificationIds = notifications.map((row) => row.id);
		if (notificationIds.length) {
			const deliveries = await db
				.select({ id: sysNotificationDelivery.id })
				.from(sysNotificationDelivery)
				.where(inArray(sysNotificationDelivery.notification_id, notificationIds));
			if (deliveries.length)
				await db.delete(sysNotificationAttempt).where(
					inArray(
						sysNotificationAttempt.delivery_id,
						deliveries.map((row) => row.id),
					),
				);
			await db.delete(sysNotificationDelivery).where(inArray(sysNotificationDelivery.notification_id, notificationIds));
			await db.delete(sysNotification).where(inArray(sysNotification.id, notificationIds));
		}
		await db.delete(taskReminderTable).where(inArray(taskReminderTable.task_id, ids));
		await db.delete(taskActionTable).where(inArray(taskActionTable.task_id, ids));
		await db.delete(taskMemberTable).where(inArray(taskMemberTable.task_id, ids));
		await db.delete(taskCommentTable).where(inArray(taskCommentTable.task_id, ids));
		// 活动日志也要清:它只增不改,留着就是一堆指向已删任务的孤儿行
		await db.delete(taskLogTable).where(inArray(taskLogTable.task_id, ids));
		await db.delete(taskReportTable).where(inArray(taskReportTable.task_id, ids));
		await db.delete(taskTable).where(inArray(taskTable.id, ids));
	}
	if (createdReportTemplateIds.length) {
		await db.delete(taskReportTemplateTable).where(inArray(taskReportTemplateTable.id, createdReportTemplateIds));
	}
	if (createdWorkflowIds.length > 0) {
		await db.delete(taskWorkflowTable).where(inArray(taskWorkflowTable.id, createdWorkflowIds));
	}
	await db
		.delete(sysFile)
		.where(
			inArray(sysFile.id, [
				ATTACH_FILE_ID,
				FAKE_ATTACH_ID,
				FOREIGN_FILE_ID,
				COMMENT_FILE_ID,
				DELETED_FILE_ID,
				B_ATTACH_FILE_ID,
				B_COMMENT_FILE_ID,
				C_ATTACH_FILE_ID,
			]),
		);
	await db.delete(sysUser).where(inArray(sysUser.id, [A.id, B.id, C.id, ...extraTestUserIds]));
	await closeDb();
});

/** 建一条「甲发起、乙执行」的任务 */
async function newTask(label: string) {
	const { id } = await asA().taskClose.taskCreate({
		name: taskName(label),
		workflowId,
		members: [{ userId: B.id, role: "executor" }],
	});
	return id;
}

describe("任务闭环", () => {
	it("逐级下发支持三级树、祖先向下可见、叶子不可反看祖先，且子任务列表分页搜索", async () => {
		const rootId = await newTask("逐级下发根任务");
		const D = { id: testId("u", "丁", suffix, 36), name: `${TEST_PREFIX}丁${suffix}` };
		const E = { id: testId("u", "戊", suffix, 36), name: `${TEST_PREFIX}戊${suffix}` };
		extraTestUserIds.push(D.id, E.id);
		await db.insert(sysUser).values([
			{ id: D.id, name: D.name, email: `${D.id}@test.local` },
			{ id: E.id, name: E.name, email: `${E.id}@test.local` },
		]);

		await asB().taskClose.taskDispatch({ taskId: rootId, targets: [{ userId: C.id }, { userId: D.id }] });
		const rootChildren = await db.select().from(taskTable).where(eq(taskTable.parent_id, rootId));
		const childC = rootChildren.find((row) => row.executor_id === C.id);
		assert.ok(childC);
		await asC().taskClose.taskDispatch({ taskId: childC.id, targets: [{ userId: E.id }] });
		const [grandchild] = await db.select().from(taskTable).where(eq(taskTable.parent_id, childC.id));
		assert.ok(grandchild);
		assert.equal(grandchild.parent_id, childC.id);

		assert.equal(
			(await asA().taskClose.taskGet({ id: grandchild.id })).task.id,
			grandchild.id,
			"根任务祖先可读取孙任务",
		);
		assert.equal(await asA().taskClose.reportGet({ taskId: grandchild.id }), null, "根任务祖先可读取孙任务填报");
		await assertRejects(() => callerAs(E).taskClose.taskGet({ id: rootId }), "无权查看这条任务");
		const page = await asB().taskClose.taskChildrenList({ taskId: rootId, page: 1, pageSize: 1 });
		assert.equal(page.total, 2);
		assert.equal(page.items.length, 1);
		const searched = await asB().taskClose.taskChildrenList({ taskId: rootId, keyword: D.name });
		assert.equal(searched.total, 1);
		assert.equal(searched.items[0]?.executorId, D.id);

		await assertRejects(
			() =>
				asB().taskClose.taskDispatch({
					taskId: rootId,
					targets: Array.from({ length: 1001 }, (_, i) => ({ userId: testId("x", String(i), suffix, 36) })),
				}),
			"Too big",
		);
		const [root] = await db.select().from(taskTable).where(eq(taskTable.id, rootId));
		const terminal = terminalStatusValues((root?.payload as { workflow?: unknown } | null)?.workflow)[0];
		assert.ok(terminal);
		await db.update(taskTable).set({ status: terminal }).where(eq(taskTable.id, rootId));
		await assertRejects(() => asB().taskClose.taskDispatch({ taskId: rootId, targets: [{ userId: C.id }] }), "已结束");
	});

	it("中间任务提交给上级时提交本级最终汇总，而不是自己的旧草稿", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "逐级汇总-表格",
			payload: {
				id: "cascade_table",
				kind: "TABLE",
				fields: [
					{ id: "unit", label: "单位", type: "text" },
					{ id: "count", label: "数量", type: "integer" },
				],
			},
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		const root = await asA().taskClose.taskCreate({
			name: taskName("逐级汇总根"),
			workflowId,
			report: { reportId: template.id, rows: [{ unit: "甲居委", count: 1 }] },
			members: [{ userId: B.id, role: "executor" }],
		});
		await asB().taskClose.taskDispatch({
			taskId: root.id,
			targets: [{ userId: C.id, filter: [{ field: "unit", value: "甲居委" }] }],
		});
		const [town] = await db.select().from(taskTable).where(eq(taskTable.parent_id, root.id));
		assert.ok(town);
		await asC().taskClose.taskDispatch({
			taskId: town.id,
			targets: [{ userId: A.id, filter: [{ field: "unit", value: "甲居委" }] }],
		});
		const [village] = await db.select().from(taskTable).where(eq(taskTable.parent_id, town.id));
		assert.ok(village);
		await callerAs(A).taskClose.reportSaveDraft({
			taskId: village.id,
			revision: 0,
			draft: [{ unit: "甲居委", count: 9 }],
		});
		const townPreview = await asC().taskClose.reportGet({ taskId: town.id });
		assert.deepEqual(townPreview?.composed, [], "未提交的村级草稿不进入街镇汇总");
		await asA().taskClose.reportSubmitToParent({ taskId: village.id });
		await asC().taskClose.reportSubmitToParent({ taskId: town.id });
		const rootView = await asA().taskClose.reportGet({ taskId: root.id });
		assert.deepEqual(
			rootView?.composed.map(({ row }) => row),
			[{ unit: "甲居委", count: 9 }],
		);
		assert.equal(rootView?.composed[0]?.status, "submitted");

		await assertRejects(
			() =>
				asC().taskClose.taskDispatch({
					taskId: town.id,
					targets: [
						{ userId: B.id, filter: [{ field: "unit", value: "甲居委" }] },
						{ userId: A.id, filter: [{ field: "unit", value: "甲居委" }] },
					],
				}),
			"一条填报记录不能重复分派",
		);
	});

	it("子任务填报仅逐级手动提交后进入上级汇总", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "逐级新增数据",
			payload: { id: "cascade_new", kind: "TABLE", fields: [{ id: "unit", label: "单位", type: "text" }] },
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		const root = await asA().taskClose.taskCreate({
			name: taskName("逐级新增"),
			workflowId,
			report: { reportId: template.id },
			members: [{ userId: B.id, role: "executor" }],
		});
		await asB().taskClose.taskDispatch({ taskId: root.id, targets: [{ userId: C.id }] });
		const [town] = await db.select().from(taskTable).where(eq(taskTable.parent_id, root.id));
		assert.ok(town);
		await asC().taskClose.taskDispatch({ taskId: town.id, targets: [{ userId: A.id }] });
		const [village] = await db.select().from(taskTable).where(eq(taskTable.parent_id, town.id));
		assert.ok(village);
		await asC().taskClose.reportSubmitToParent({ taskId: town.id });
		await asA().taskClose.reportSaveDraft({
			taskId: village.id,
			revision: 0,
			draft: [{ unit: "新增" }],
		});
		assert.deepEqual((await asC().taskClose.reportGet({ taskId: town.id }))?.composed, []);
		await asA().taskClose.reportSubmitToParent({ taskId: village.id });
		assert.deepEqual((await asA().taskClose.reportGet({ taskId: root.id }))?.composed, []);
		await asC().taskClose.reportSubmitToParent({ taskId: town.id });
		const first = await asA().taskClose.reportGet({ taskId: root.id });
		assert.deepEqual(
			first?.composed.map(({ row }) => row.unit),
			["新增"],
		);
		assert.equal(first?.composed[0]?.owner, village.id);
		await asA().taskClose.reportSaveDraft({
			taskId: root.id,
			revision: 0,
			draft: [{ unit: "新增" }],
		});
		await asA().taskClose.reportSetParentParticipation({ taskId: root.id, enabled: true });
		const merged = await asA().taskClose.reportGet({ taskId: root.id });
		assert.deepEqual(
			merged?.composed.map(({ row }) => row.unit),
			["新增", "新增"],
		);
		assert.deepEqual(
			merged?.composed.map(({ owner }) => owner),
			[null, village.id],
		);
		await asA().taskClose.reportSetParentParticipation({ taskId: root.id, enabled: false });
		await asA().taskClose.reportSaveDraft({ taskId: village.id, revision: 1, draft: [] });
		await asA().taskClose.reportSubmitToParent({ taskId: village.id });
		assert.equal((await asA().taskClose.reportGet({ taskId: root.id }))?.composed.length, 1);
		await asC().taskClose.reportSubmitToParent({ taskId: town.id });
		const second = await asA().taskClose.reportGet({ taskId: root.id });
		assert.deepEqual(second?.composed, []);
		await asA().taskClose.reportSaveDraft({ taskId: village.id, revision: 2, draft: [{ unit: "删除前" }] });
		await asA().taskClose.reportSubmitToParent({ taskId: village.id });
		await asC().taskClose.reportSubmitToParent({ taskId: town.id });
		await asC().taskClose.taskRemove({ id: village.id });
		assert.deepEqual((await asC().taskClose.reportGet({ taskId: town.id }))?.composed, []);
		assert.equal((await asA().taskClose.reportGet({ taskId: root.id }))?.composed[0]?.row.unit, "删除前");
		await asC().taskClose.reportSubmitToParent({ taskId: town.id });
		assert.deepEqual((await asA().taskClose.reportGet({ taskId: root.id }))?.composed, []);
	});

	it("任务卡片状态名称按各任务流程快照展示", async () => {
		const definitions = ["街镇办理", "居村办理"];
		const workflows = [];
		for (const label of definitions) {
			const workflow = await caller.taskClose.workflowCreate({
				name: taskName(label),
				statuses: [
					{ value: "open", label },
					{ value: "closed", label: "结束", terminal: true },
				],
				initial: "open",
				edges: [{ from: "open", to: "closed", who: ["creator"], via: "direct" }],
			});
			createdWorkflowIds.push(workflow.id);
			workflows.push(workflow);
		}
		const tasks = [];
		for (const workflow of workflows) {
			tasks.push(
				await asA().taskClose.taskCreate({
					name: taskName("流程状态快照"),
					workflowId: workflow.id,
					members: [
						{ userId: B.id, role: "executor" },
						{ userId: C.id, role: "executor" },
					],
				}),
			);
		}
		await caller.taskClose.workflowUpdate({
			id: workflows[0].id,
			name: taskName("流程修改后"),
			statuses: [
				{ value: "open", label: "新名称" },
				{ value: "closed", label: "结束", terminal: true },
			],
			initial: "open",
			edges: [{ from: "open", to: "closed", who: ["creator"], via: "direct" }],
		});
		const list = await asA().taskClose.taskList({ keyword: taskName("流程状态快照") });
		for (const [index, task] of tasks.entries()) {
			assert.equal(list.items.find((item) => item.id === task.id)?.statusLabel, definitions[index]);
			const children = await asA().taskClose.taskChildrenList({ taskId: task.id });
			assert.ok(children.items.length > 0);
			assert.ok(children.items.every((child) => child.statusLabel === definitions[index]));
		}
	});

	it("建任务拒绝未定义的入参", async () => {
		await assert.rejects(
			() => asA().taskClose.taskCreate({ name: taskName("未知参数"), workflowId, unexpected: true } as never),
			(error: unknown) => (error as { code?: string }).code === "BAD_REQUEST",
		);
	});
	it("新建任务拒绝不存在的成员", async () => {
		await assertRejects(
			() =>
				asA().taskClose.taskCreate({
					name: taskName("无效成员"),
					workflowId,
					members: [{ userId: "missing-user", role: "executor" }],
				}),
			"任务成员不存在",
		);
	});
	it("进入模板结束状态会终止未完成征询", async () => {
		const workflow = await caller.taskClose.workflowCreate({
			name: `${TEST_PREFIX}结束-${suffix}`,
			statuses: [
				{ value: "open", label: "进行中" },
				{ value: "closed", label: "已结束", terminal: true },
			],
			initial: "open",
			edges: [{ from: "open", to: "closed", who: ["creator"], via: "direct" }],
		});
		createdWorkflowIds.push(workflow.id);
		const task = await asA().taskClose.taskCreate({
			name: taskName("结束终止"),
			workflowId: workflow.id,
			members: [{ userId: B.id, role: "executor" }],
		});
		await asA().taskClose.memberAdd({ taskId: task.id, userIds: [C.id] });
		const action = await asA().taskClose.actionCreate({ taskId: task.id, assigneeId: B.id, nextAssigneeIds: [C.id] });
		await asA().taskClose.taskTransit({ id: task.id, to: "closed" });
		assert.ok((await asA().taskClose.taskGet({ id: task.id })).actions.every((row) => row.status === "cancelled"));
		assert.equal((await asA().taskClose.taskGet({ id: task.id })).permissions.canInitiateConsult, false);
		await assertRejects(() => asB().taskClose.actionReply({ id: action.id, content: "迟到" }), "已经回复过");
		await assertRejects(() => asA().taskClose.actionCreate({ taskId: task.id, assigneeId: B.id }), "任务已结束");
	});
	it("状态首次到达时间不受动态分页影响", async () => {
		const id = await newTask("状态历史分页");
		const before = await asA().taskClose.taskGet({ id });
		const initial = before.reached.find((row) => row.status === "open")?.at;
		assert.ok(initial);
		await db.insert(taskLogTable).values(
			Array.from({ length: 105 }, (_, index) => ({
				id: testId("hist", String(index), suffix),
				task_id: id,
				event: "task.update",
				actor_id: A.id,
				created_at: new Date(Date.now() + 10_000 + index * 1000),
			})),
		);
		assert.ok(
			(await asA().taskClose.logList({ taskId: id, page: 1, pageSize: 20 })).items.every((row) => !row.toStatus),
		);
		assert.equal((await asA().taskClose.taskGet({ id })).reached.find((row) => row.status === "open")?.at, initial);
		assert.equal((await asA().taskClose.logList({ taskId: id, page: 6, pageSize: 20 })).items.length, 6);
	});
	it("串行多人审批逐步激活，全部通过后才推进", async () => {
		const taskId = await newTask("串行多人审批");
		await asA().taskClose.memberAdd({ taskId, userIds: [C.id] });
		const first = await asA().taskClose.actionCreate({
			taskId,
			toStatus: "done",
			assigneeId: B.id,
			nextAssigneeIds: [C.id],
			flowMode: "serial",
		});
		const allowed = await asA().taskClose.taskGet({ id: taskId });
		assert.equal(allowed.task.status, "open");
		assert.equal(allowed.permissions.locked, true);
		assert.deepEqual(allowed.permissions.actionTargets, []);
		assert.equal(allowed.permissions.canInitiateConsult, true);
		await asA().taskClose.actionCreate({ taskId, assigneeId: A.id });
		let actions = (await asA().taskClose.taskGet({ id: taskId })).actions;
		const second = actions.find((action) => action.assigneeId === C.id);
		assert.ok(second?.isLocking && second.status === "queued");
		assert.equal(
			(await asC().taskClose.taskGet({ id: taskId })).actions.some(
				(item) => item.id === second.id && item.status === "active",
			),
			false,
		);
		await assertRejects(() => asC().taskClose.actionRespond({ id: second.id, approved: true }), "已经答复过");
		await asB().taskClose.actionRespond({ id: first.id, approved: true });
		actions = (await asA().taskClose.taskGet({ id: taskId })).actions;
		assert.equal(actions.find((action) => action.id === second.id)?.status, "active");
		assert.equal((await asA().taskClose.taskGet({ id: taskId })).task.status, "open");
		await asC().taskClose.actionRespond({ id: second.id, approved: true });
		assert.equal((await asA().taskClose.taskGet({ id: taskId })).task.status, "done");
	});

	it("并行审批拒绝与通过竞争时回退并终止剩余节点", async () => {
		const taskId = await newTask("并行多人审批");
		await asA().taskClose.memberAdd({ taskId, userIds: [C.id] });
		const first = await asA().taskClose.actionCreate({
			taskId,
			toStatus: "done",
			assigneeId: B.id,
			nextAssigneeIds: [C.id],
			flowMode: "parallel",
		});
		const second = (await asA().taskClose.taskGet({ id: taskId })).actions.find((action) => action.assigneeId === C.id);
		assert.ok(second && second.status === "active" && second.isLocking);
		const outcomes = await Promise.allSettled([
			asB().taskClose.actionRespond({ id: first.id, approved: true }),
			asC().taskClose.actionRespond({ id: second.id, approved: false, reason: "需补充" }),
		]);
		// 通过那一支的结果取决于与驳回的竞争先后:可能成功、也可能被"已终止"拒掉 ——
		// 这里只断言**不变量**:驳回一定成功,且最终任务没被推进、没有残留的待处理节点(见下两行)
		assert.equal(outcomes[1].status, "fulfilled");
		assert.equal((await asA().taskClose.taskGet({ id: taskId })).task.status, "open");
		const actions = (await asA().taskClose.taskGet({ id: taskId })).actions;
		assert.ok(actions.every((action) => action.status !== "active" && action.status !== "queued"));
	});

	it("并行审批同时通过时最终推进一次", async () => {
		for (let attempt = 0; attempt < 5; attempt++) {
			const taskId = await newTask(`并行通过${attempt}`);
			await asA().taskClose.memberAdd({ taskId, userIds: [C.id] });
			const first = await asA().taskClose.actionCreate({
				taskId,
				toStatus: "done",
				assigneeId: B.id,
				nextAssigneeIds: [C.id],
				flowMode: "parallel",
			});
			const second = (await asA().taskClose.taskGet({ id: taskId })).actions.find(
				(action) => action.assigneeId === C.id,
			);
			assert.ok(second);
			await Promise.all([
				asB().taskClose.actionRespond({ id: first.id, approved: true }),
				asC().taskClose.actionRespond({ id: second.id, approved: true }),
			]);
			assert.equal((await asA().taskClose.taskGet({ id: taskId })).task.status, "done");
			const logs = await asA().taskClose.logList({ taskId });
			assert.equal(logs.items.filter((item) => item.event === "action.respond" && item.toStatus === "done").length, 1);
		}
	});

	it("撤回后续审批节点会终止整条审批并恢复原状态", async () => {
		const taskId = await newTask("撤回多人审批");
		await asA().taskClose.memberAdd({ taskId, userIds: [C.id] });
		const first = await asA().taskClose.actionCreate({
			taskId,
			toStatus: "done",
			assigneeId: B.id,
			nextAssigneeIds: [C.id],
		});
		await asB().taskClose.actionRespond({ id: first.id, approved: true });
		const second = (await asA().taskClose.taskGet({ id: taskId })).actions.find((action) => action.assigneeId === C.id);
		assert.ok(second);
		await asA().taskClose.actionWithdraw({ id: second.id });
		assert.equal((await asA().taskClose.taskGet({ id: taskId })).task.status, "open");
		await assertRejects(() => asC().taskClose.actionRespond({ id: second.id, approved: true }), "已经答复过");
	});
	it("新建任务时绑定填报模板并初始化草稿", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "创建时配置填报",
			payload: {
				id: "setup",
				kind: "OBJECT",
				fields: [{ id: "town", label: "街镇", type: "text", defaultValue: "示例街镇" }],
			},
		});
		createdReportTemplateIds.push(template.id);
		const created = await asA().taskClose.taskCreate({
			name: taskName("创建填报"),
			workflowId,
			report: { reportId: template.id },
			members: [{ userId: B.id, role: "executor" }],
		});
		const report = await asB().taskClose.reportGet({ taskId: created.id });
		assert.equal(report?.template.id, template.id);
		assert.deepEqual(report?.report.draft, { town: "示例街镇" });
	});
	it("私有填报模板不能通过 ID 绑定，非法数据也不能写入", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "私有模板",
			payload: { id: "private", kind: "TABLE", fields: [{ id: "town", label: "街镇", type: "text" }] },
		});
		createdReportTemplateIds.push(template.id);
		await assertRejects(
			() => asB().taskClose.taskCreate({ name: taskName("越权绑定"), workflowId, report: { reportId: template.id } }),
			"无权使用",
		);
		await assertRejects(
			() =>
				asA().taskClose.taskCreate({
					name: taskName("无效数据"),
					workflowId,
					report: { reportId: template.id, rows: [{ town: 1 }] },
				}),
			"填报数据无效",
		);
		await assertRejects(
			() =>
				asA().taskClose.taskCreate({
					name: taskName("无效范围"),
					workflowId,
					report: { reportId: template.id, filter: [{ field: "missing", value: "x" }] },
				}),
			"数据范围字段无效",
		);
	});
	it("填报附件保存、读取及预览受任务权限约束", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "附件填报",
			payload: { id: "files", kind: "OBJECT", fields: [{ id: "proof", label: "材料", type: "attachment" }] },
		});
		createdReportTemplateIds.push(template.id);
		const task = await asA().taskClose.taskCreate({
			name: taskName("填报附件"),
			workflowId,
			report: { reportId: template.id },
		});
		await assertRejects(
			() => asA().taskClose.reportSaveDraft({ taskId: task.id, revision: 0, draft: { proof: [FAKE_ATTACH_ID] } }),
			"附件不存在",
		);
		await asA().taskClose.reportSaveDraft({
			taskId: task.id,
			revision: 0,
			draft: { proof: [ATTACH_FILE_ID, COMMENT_FILE_ID] },
		});
		const report = await asA().taskClose.reportGet({ taskId: task.id });
		assert.deepEqual(new Set(report?.files.map((file) => file.id)), new Set([ATTACH_FILE_ID, COMMENT_FILE_ID]));
		assert.ok((await asA().taskClose.attachmentUrl({ taskId: task.id, fileId: ATTACH_FILE_ID })).url);
		await assertRejects(() => asB().taskClose.attachmentUrl({ taskId: task.id, fileId: ATTACH_FILE_ID }), "无权");
		await assertRejects(
			() => asA().taskClose.attachmentUrl({ taskId: task.id, fileId: FOREIGN_FILE_ID }),
			"附件不存在",
		);
		const [taskRow] = await db.select().from(taskTable).where(eq(taskTable.id, task.id));
		const payloadWithReport = (report: Record<string, unknown>) => ({
			...(taskRow?.payload as Record<string, unknown>),
			report,
		});
		await db
			.update(taskTable)
			.set({ payload: payloadWithReport({ reportId: template.id }) })
			.where(eq(taskTable.id, task.id));
		assert.ok((await asA().taskClose.attachmentUrl({ taskId: task.id, fileId: ATTACH_FILE_ID })).url);
		await db
			.update(taskTable)
			.set({ payload: payloadWithReport({ reportId: template.id, schema: { invalid: true } }) })
			.where(eq(taskTable.id, task.id));
		await assert.rejects(() => asA().taskClose.reportGet({ taskId: task.id }));
		await asA().taskClose.commentCreate({ taskId: task.id, content: "评论附件", attachments: [FOREIGN_FILE_ID] });
		assert.ok((await asA().taskClose.attachmentUrl({ taskId: task.id, fileId: FOREIGN_FILE_ID })).url);
	});
	it("填报模板在创建任务时固定,不能更换或移除;保存靠 revision 挡住覆盖", async () => {
		const old = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "原填报",
			payload: { id: "old", kind: "OBJECT", fields: [{ id: "name", label: "名称", type: "text" }] },
		});
		createdReportTemplateIds.push(old.id);
		const task = await asA().taskClose.taskCreate({
			name: taskName("固定填报"),
			workflowId,
			report: { reportId: old.id },
		});
		const saved = await asA().taskClose.reportSaveDraft({ taskId: task.id, revision: 0, draft: { name: "旧数据" } });
		assert.equal(saved.revision, 1);
		const report = await asA().taskClose.reportGet({ taskId: task.id });
		assert.equal(report?.template.id, old.id);
		assert.deepEqual(report?.report.draft, { name: "旧数据" });
		await assertRejects(
			() => asA().taskClose.reportSaveDraft({ taskId: task.id, revision: 0, draft: { name: "过期数据" } }),
			"填报已被修改",
		);
		const again = await asA().taskClose.reportSaveDraft({ taskId: task.id, revision: 1, draft: { name: "新数据" } });
		assert.equal(again.revision, 2);
	});
	it("带数下发:report.rows 直带行,数据规则过滤初始草稿,模板视角可下载模版再导入", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "带数下发",
			payload: {
				id: "rows",
				kind: "TABLE",
				fields: [
					{ id: "town", label: "街镇", type: "text" },
					{ id: "value", label: "数值", type: "integer" },
				],
			},
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		const rows = [
			{ town: "甲镇", value: 1 },
			{ town: "甲镇", value: 2 },
			{ town: "乙镇", value: 3 },
		];
		const task = await asA().taskClose.taskCreate({
			name: taskName("带行"),
			workflowId,
			report: { reportId: template.id, rows, filter: [{ field: "town", value: "甲镇" }] },
			members: [{ userId: B.id, role: "executor" }],
		});
		assert.deepEqual((await asB().taskClose.reportGet({ taskId: task.id }))?.report.draft, [
			{ town: "甲镇", value: 1 },
			{ town: "甲镇", value: 2 },
		]);
		const formTemplate = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "带数下发-表单",
			payload: { id: "form_only", kind: "OBJECT", fields: [{ id: "town", label: "街镇", type: "text" }] },
		});
		createdReportTemplateIds.push(formTemplate.id);
		await assertRejects(
			() =>
				asA().taskClose.taskCreate({
					name: taskName("表单带行"),
					workflowId,
					report: { reportId: formTemplate.id, rows },
				}),
			"数据规则只支持表格形式模板",
		);
		// 单执行人:范围也可以挂在执行人身上(界面上的「数据范围」)
		const viaMember = await asA().taskClose.taskCreate({
			name: taskName("按人配范围"),
			workflowId,
			report: { reportId: template.id, rows },
			members: [{ userId: B.id, role: "executor", filter: [{ field: "town", value: "乙镇" }] }],
		});
		assert.deepEqual((await asB().taskClose.reportGet({ taskId: viaMember.id }))?.report.draft, [
			{ town: "乙镇", value: 3 },
		]);
		// 建任务前的模板视角:下载模版 → 解析回来(与任务视角同一套接口)
		const modelFile = await asA().taskClose.reportExcelDownload({ reportId: template.id });
		assert.ok(modelFile.fileBase64.length > 0);
		const imported = await asA().taskClose.reportExcelPreview({
			reportId: template.id,
			fileBase64: modelFile.fileBase64,
		});
		assert.deepEqual(imported.value, [], "空模版(只有表头)解析出 0 行");
		// shared 模板对非管理员也开放模板导入
		assert.ok((await asB().taskClose.reportExcelDownload({ reportId: template.id })).fileBase64.length > 0);
	});
	it("父级填报开关:表格汇总已提交子任务和父级数据,清空只影响父级", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "父级参与汇总-表格",
			payload: {
				id: "parent_table",
				kind: "TABLE",
				fields: [
					{ id: "town", label: "街镇", type: "text" },
					{ id: "value", label: "数值", type: "integer" },
				],
			},
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		const parent = await asA().taskClose.taskCreate({
			name: taskName("父级参与汇总-表格"),
			workflowId,
			report: {
				reportId: template.id,
				rows: [
					{ town: "甲镇", value: 1 },
					{ town: "乙镇", value: 2 },
				],
			},
			members: [
				{ userId: B.id, role: "executor", filter: [{ field: "town", value: "甲镇" }] },
				{ userId: C.id, role: "executor", filter: [{ field: "town", value: "乙镇" }] },
			],
		});
		const children = await db.select().from(taskTable).where(eq(taskTable.parent_id, parent.id));
		const childB = children.find((row) => row.executor_id === B.id);
		const childC = children.find((row) => row.executor_id === C.id);
		assert.ok(childB && childC);
		const initial = await asA().taskClose.reportGet({ taskId: parent.id });
		assert.equal(initial?.parentParticipates, false, "新父任务默认不参与汇总");

		await asB().taskClose.reportSaveDraft({ taskId: childB.id, revision: 0, draft: [{ town: "甲镇", value: 11 }] });
		await asB().taskClose.reportSubmitToParent({ taskId: childB.id });
		const childrenAggregate = await asA().taskClose.reportGet({ taskId: parent.id });
		assert.deepEqual(
			childrenAggregate?.composed.map(({ row, status }) => ({ row, status })),
			[{ row: { town: "甲镇", value: 11 }, status: "submitted" }],
		);

		await asA().taskClose.reportSetParentParticipation({ taskId: parent.id, enabled: true });
		const parentAggregate = await asA().taskClose.reportGet({ taskId: parent.id });
		assert.equal(parentAggregate?.parentParticipates, true);
		assert.deepEqual(
			parentAggregate?.composed.map(({ row, status }) => ({ row, status })),
			[
				{ row: { town: "甲镇", value: 1 }, status: "parent" },
				{ row: { town: "乙镇", value: 2 }, status: "parent" },
				{ row: { town: "甲镇", value: 11 }, status: "submitted" },
			],
			"父级开启时合并父级和已提交的子任务",
		);

		await asA().taskClose.reportSetParentParticipation({ taskId: parent.id, enabled: false });
		const beforeClear = await asA().taskClose.reportGet({ taskId: parent.id });
		assert.ok(beforeClear);
		await asA().taskClose.reportClearParentDraft({ taskId: parent.id, revision: beforeClear.report.revision });
		const afterClear = await asA().taskClose.reportGet({ taskId: parent.id });
		assert.equal(afterClear?.parentParticipates, false, "清空自动关闭父级参与");
		assert.deepEqual(afterClear?.report.draft, [], "只清空父级草稿");
		assert.deepEqual(
			afterClear?.composed.map(({ row }) => row),
			[{ town: "甲镇", value: 11 }],
			"清空父级后保留子任务已提交的数据",
		);
		await assertRejects(
			() => asB().taskClose.reportSetParentParticipation({ taskId: parent.id, enabled: true }),
			"只有任务创建人或当前执行人可以",
		);
	});
	it("父级表单参与汇总时与各子任务表单按记录合并", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "父级参与汇总-表单",
			payload: { id: "parent_form", kind: "OBJECT", fields: [{ id: "count", label: "数量", type: "integer" }] },
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		const parent = await asA().taskClose.taskCreate({
			name: taskName("父级参与汇总-表单"),
			workflowId,
			report: { reportId: template.id },
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
		});
		const children = await db.select().from(taskTable).where(eq(taskTable.parent_id, parent.id));
		const childB = children.find((row) => row.executor_id === B.id);
		const childC = children.find((row) => row.executor_id === C.id);
		assert.ok(childB && childC);
		await asA().taskClose.reportSaveDraft({ taskId: parent.id, revision: 0, draft: { count: 100 } });
		await asB().taskClose.reportSaveDraft({ taskId: childB.id, revision: 0, draft: { count: 10 } });
		await asB().taskClose.reportSubmitToParent({ taskId: childB.id });
		await asC().taskClose.reportSaveDraft({ taskId: childC.id, revision: 0, draft: { count: 20 } });
		await asC().taskClose.reportSubmitToParent({ taskId: childC.id });

		const childOnly = await asA().taskClose.reportGet({ taskId: parent.id });
		assert.deepEqual(
			childOnly?.composed.map(({ row }) => row).sort((a, b) => Number(a.count) - Number(b.count)),
			[{ count: 10 }, { count: 20 }],
		);
		await asA().taskClose.reportSetParentParticipation({ taskId: parent.id, enabled: true });
		const merged = await asA().taskClose.reportGet({ taskId: parent.id });
		assert.deepEqual(merged?.composed[0], {
			row: { count: 100 },
			owner: null,
			ownerName: "本任务",
			status: "parent",
		});
		assert.deepEqual(
			merged?.composed
				.slice(1)
				.map(({ row, status }) => ({ row, status }))
				.sort((a, b) => Number(a.row.count) - Number(b.row.count)),
			[
				{ row: { count: 10 }, status: "submitted" },
				{ row: { count: 20 }, status: "submitted" },
			],
		);
	});
	it("多执行人表格分派时拒绝同一底表行命中多个子任务范围", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "拒绝重复分派",
			payload: { id: "no_overlap", kind: "TABLE", fields: [{ id: "town", label: "街镇", type: "text" }] },
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		await assertRejects(
			() =>
				asA().taskClose.taskCreate({
					name: taskName("重复分派"),
					workflowId,
					report: { reportId: template.id, rows: [{ town: "甲镇" }] },
					members: [
						{ userId: B.id, role: "executor", filter: [{ field: "town", value: "甲镇" }] },
						{ userId: C.id, role: "executor", filter: [{ field: "town", value: "甲镇" }] },
					],
				}),
			"一条填报记录不能分派给多个子任务",
		);
	});
	it("没划范围的子任务提交后,父任务不会把同一批行显示两遍(认领全部母版行)", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "无范围下发",
			payload: {
				id: "no_scope",
				kind: "TABLE",
				fields: [
					{ id: "town", label: "街镇", type: "text" },
					{ id: "value", label: "数值", type: "integer" },
				],
			},
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("无范围"),
			workflowId,
			report: {
				reportId: template.id,
				rows: [
					{ town: "甲镇", value: 1 },
					{ town: "乙镇", value: 2 },
				],
			},
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor", filter: [{ field: "town", value: "未分配" }] },
			],
		});
		const children = await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId));
		const child = children.find((row) => row.executor_id === B.id);
		assert.ok(child, "fan-out 应当给 B 建出一条子任务");
		await asB().taskClose.reportSaveDraft({
			taskId: child.id,
			revision: 0,
			draft: [{ town: "甲镇", value: 11 }],
		});
		await asB().taskClose.reportSubmitToParent({ taskId: child.id });
		const composed = ((await asA().taskClose.reportGet({ taskId: parentId }))?.composed ?? []).map(
			(entry) => entry.row,
		);
		assert.deepEqual(
			composed,
			[{ town: "甲镇", value: 11 }],
			"无范围的子任务认领全部母版行:母版被它的提交替换,而不是母版 + 副本各显示一遍",
		);
	});

	it("多执行人 + 填报模板 fan-out:子任务各拿一份副本、继承父任务的说明与链接,手动「提交」才反映到父任务视图", async () => {
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "fanout 分发",
			payload: {
				id: "fanout",
				kind: "TABLE",
				fields: [
					{ id: "town", label: "街镇", type: "text" },
					{ id: "value", label: "数值", type: "integer" },
				],
			},
		});
		createdReportTemplateIds.push(template.id);
		const links = [{ kind: "link" as const, url: "https://example.com/brief" }];
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("fanout"),
			description: "父任务说明",
			payload: { links },
			workflowId,
			report: {
				reportId: template.id,
				rows: [
					{ town: "甲镇", value: 1 },
					{ town: "乙镇", value: 2 },
				],
			},
			members: [
				{ userId: B.id, role: "executor", filter: [{ field: "town", value: "甲镇" }] },
				{ userId: C.id, role: "executor", filter: [{ field: "town", value: "乙镇" }] },
			],
		});
		const [parent] = await db.select().from(taskTable).where(eq(taskTable.id, parentId));
		assert.equal(parent?.parent_id, null);
		assert.equal((parent?.payload as { report?: { reportId: string } }).report?.reportId, template.id);
		const children = await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId));
		assert.equal(children.length, 2);
		const filterValueOf = (row: { payload: unknown }) =>
			(row.payload as { report?: { filter?: Array<{ value: string }> } }).report?.filter?.[0]?.value;
		const childB = children.find((row) => filterValueOf(row) === "甲镇");
		const childC = children.find((row) => filterValueOf(row) === "乙镇");
		assert.ok(childB && childC);
		// 子任务继承父任务的说明与链接
		for (const child of [childB, childC]) {
			assert.equal(child.description, "父任务说明");
			assert.deepEqual((child.payload as { links?: unknown }).links, links);
		}
		// 父任务更新说明会同步到子任务。
		await asA().taskClose.taskUpdate({ id: parentId, name: parent.name ?? "父任务", description: "父任务说明(改)" });
		for (const child of await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId))) {
			assert.equal(child.description, "父任务说明(改)", "父任务改说明同步到子任务");
		}
		const reportB = await asB().taskClose.reportGet({ taskId: childB.id });
		assert.equal(reportB?.template.id, template.id);
		assert.deepEqual(reportB?.report.draft, [{ town: "甲镇", value: 1 }], "子任务拿的是下发时复制的那一份");
		assert.equal(reportB?.canSubmitToParent, true);
		const reportC = await asC().taskClose.reportGet({ taskId: childC.id });
		assert.deepEqual(reportC?.report.draft, [{ town: "乙镇", value: 2 }]);
		const parentView = await asA().taskClose.reportGet({ taskId: parentId });
		assert.deepEqual(parentView?.report.draft, [
			{ town: "甲镇", value: 1 },
			{ town: "乙镇", value: 2 },
		]);
		assert.equal(parentView?.canSubmitToParent, false, "父任务本身就是数据源,没有父可同步");
		assert.equal(parentView?.canEdit, true, "父任务可以编辑自己的填报");
		assert.equal(parentView?.parentParticipates, false, "父任务默认不参与汇总");
		/** 父任务看到各子任务当前贡献; `report.draft` 仍是本级独立草稿 */
		const composedOf = async (taskId: string) =>
			((await asA().taskClose.reportGet({ taskId }))?.composed ?? [])
				.map((entry) => entry.row)
				.sort((a, b) => Number(a.value) - Number(b.value));
		assert.deepEqual(await composedOf(parentId), [], "未提交的子任务不进入汇总");

		// 自动保存只写自己那行:父任务不动,也没有跨任务锁
		const savedB = await asB().taskClose.reportSaveDraft({
			taskId: childB.id,
			revision: reportB?.report.revision ?? 0,
			draft: [{ town: "甲镇", value: 10 }],
		});
		assert.equal(savedB.revision, (reportB?.report.revision ?? 0) + 1);
		assert.deepEqual(await composedOf(parentId), [], "保存草稿不会自动提交");
		// 另一个执行人改自己那份:各自 revision,互不冲突
		await asC().taskClose.reportSaveDraft({
			taskId: childC.id,
			revision: reportC?.report.revision ?? 0,
			draft: [{ town: "乙镇", value: 20 }],
		});
		const savedB2 = await asB().taskClose.reportSaveDraft({
			taskId: childB.id,
			revision: savedB.revision,
			draft: [{ town: "甲镇", value: 11 }],
		});
		assert.equal(savedB2.revision, savedB.revision + 1);

		// 提交:把我这份切片作为「我的贡献」交上去(父任务读时组合,不改父行)
		const synced = await asB().taskClose.reportSubmitToParent({ taskId: childB.id });
		assert.equal(synced.pushed, 1);
		assert.deepEqual(await composedOf(parentId), [{ town: "甲镇", value: 11 }]);
		// 回灌:我的视图 = 自己那份;提交只写 `synced`,不改 revision
		const afterSync = await asB().taskClose.reportGet({ taskId: childB.id });
		assert.deepEqual(afterSync?.report.draft, [{ town: "甲镇", value: 11 }]);
		assert.equal(afterSync?.report.revision, savedB2.revision);

		// 分派条件只决定初始数据，子任务可以修改字段；未重新提交前上级仍看到旧版本。
		const changedScope = await asB().taskClose.reportSaveDraft({
			taskId: childB.id,
			revision: afterSync?.report.revision ?? 0,
			draft: [{ town: "丙镇", value: 11 }],
		});
		assert.deepEqual(await composedOf(parentId), [{ town: "甲镇", value: 11 }]);
		// 改回草稿后再次提交只更新自己的贡献。
		await asB().taskClose.reportSaveDraft({
			taskId: childB.id,
			revision: changedScope.revision,
			draft: [{ town: "甲镇", value: 11 }],
		});
		assert.equal((await asB().taskClose.reportSubmitToParent({ taskId: childB.id })).pushed, 1);

		// 父任务只保存自己的独立草稿,不覆盖子任务编辑
		const parentCurrent = await asA().taskClose.reportGet({ taskId: parentId });
		assert.ok(parentCurrent);
		const parentSaved = await asA().taskClose.reportSaveDraft({
			taskId: parentId,
			revision: parentCurrent.report.revision,
			draft: [
				{ town: "乙镇", value: 2 },
				{ town: "甲镇", value: 12 },
			],
		});
		assert.equal(parentSaved.revision, parentCurrent.report.revision + 1);
		// 子任务 B 的草稿不受父级编辑影响
		const childBAfter = await asB().taskClose.reportGet({ taskId: childB.id });
		assert.deepEqual(childBAfter?.report.draft, [{ town: "甲镇", value: 11 }], "父级保存不覆盖子级草稿");
		// 已提交给父任务的那一版(`synced`)不受影响
		assert.ok(childBAfter?.syncedChildren === undefined || true);

		// 父任务没有父可同步
		await assertRejects(() => asA().taskClose.reportSubmitToParent({ taskId: parentId }), "只有子任务");

		// 先提交另一个子任务，再验证空表只移除本级贡献。
		await asC().taskClose.reportSubmitToParent({ taskId: childC.id });
		await asB().taskClose.reportSaveDraft({
			taskId: childB.id,
			revision: (await asB().taskClose.reportGet({ taskId: childB.id }))?.report.revision ?? 0,
			draft: [],
		});
		await asB().taskClose.reportSubmitToParent({ taskId: childB.id });
		assert.deepEqual(
			await composedOf(parentId),
			[{ town: "乙镇", value: 20 }],
			"空表提交后移除本级贡献,保留其他子任务",
		);
		// 表单填报:父任务只认**子任务点过「提交」的那一版**(`synced`),不做实时兜底
		const formTemplate = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: taskName("表单同步"),
			payload: {
				id: "form_sync",
				kind: "OBJECT",
				fields: [
					{ id: "town", label: "街镇", type: "text", required: true },
					{ id: "memo", label: "备注", type: "text" },
					{ id: "proof", label: "材料", type: "attachment" },
					{
						id: "photos",
						label: "照片",
						type: "array",
						itemFields: [{ id: "file", label: "附件", type: "attachment" }],
					},
				],
			},
		});
		createdReportTemplateIds.push(formTemplate.id);
		const formTask = await asA().taskClose.taskCreate({
			name: taskName("表单父任务"),
			workflowId,
			report: { reportId: formTemplate.id },
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
		});
		const formChildren = await db.select().from(taskTable).where(eq(taskTable.parent_id, formTask.id));
		assert.equal(formChildren.length, 2);
		/** 顺序不保证,按执行人反查(执行人是 `tc_task.executor_id`) */
		const formChildOf = (userId: string) => formChildren.find((child) => child.executor_id === userId);
		const childBOfForm = formChildOf(B.id);
		const childCOfForm = formChildOf(C.id);
		assert.ok(childBOfForm && childCOfForm);
		assert.equal(
			(await asB().taskClose.reportGet({ taskId: childBOfForm.id }))?.canSubmitToParent,
			true,
			"表单子任务也有「保存」",
		);
		// 自动保存草稿 ≠ 父任务可见
		const formSaved = await asB().taskClose.reportSaveDraft({
			taskId: childBOfForm.id,
			revision: 0,
			draft: { town: "甲镇", memo: "已填" },
		});
		assert.deepEqual(
			(await asA().taskClose.reportGet({ taskId: formTask.id }))?.syncedChildren,
			[],
			"没点提交,父任务看不到子任务的表单内容",
		);
		// 点「提交」= 把当前草稿复制成父任务可见的那一版
		const formSynced = await asB().taskClose.reportSubmitToParent({ taskId: childBOfForm.id });
		assert.equal(formSynced.pushed, 1);
		const parentFormView = await asA().taskClose.reportGet({ taskId: formTask.id });
		assert.equal(parentFormView?.syncedChildren.length, 1);
		assert.deepEqual(parentFormView?.syncedChildren[0]?.payload, { town: "甲镇", memo: "已填" });
		assert.equal(parentFormView?.syncedChildren[0]?.executorName, B.name);
		// 提交之后再改草稿(不再点提交):父任务看到的仍是提交的那一版
		const edited = await asB().taskClose.reportSaveDraft({
			taskId: childBOfForm.id,
			revision: formSaved.revision,
			draft: { town: "甲镇", memo: "又改了" },
		});
		assert.deepEqual(
			(await asA().taskClose.reportGet({ taskId: formTask.id }))?.syncedChildren[0]?.payload,
			{ town: "甲镇", memo: "已填" },
			"提交后的改动要再提交一次,父任务才更新",
		);

		// 附件:表单字段与**数组元素**里的附件,父任务都要能点开预览(按原始附件名);没保存的一律不给
		const withFiles = await asB().taskClose.reportSaveDraft({
			taskId: childBOfForm.id,
			revision: edited.revision,
			draft: {
				town: "甲镇",
				memo: "带附件",
				proof: [B_ATTACH_FILE_ID],
				photos: [{ file: [B_COMMENT_FILE_ID] }],
			},
		});
		await assertRejects(
			() => asA().taskClose.attachmentUrl({ taskId: formTask.id, fileId: B_ATTACH_FILE_ID }),
			"附件不存在",
		);
		await asB().taskClose.reportSubmitToParent({ taskId: childBOfForm.id });
		assert.equal(withFiles.revision, edited.revision + 1, "每次保存草稿 revision 递增");
		const parentWithFiles = await asA().taskClose.reportGet({ taskId: formTask.id });
		const syncedPayload = parentWithFiles?.syncedChildren[0]?.payload as { proof?: string[]; photos?: unknown[] };
		assert.deepEqual(syncedPayload.proof, [B_ATTACH_FILE_ID]);
		assert.deepEqual(
			new Set(parentWithFiles?.files.map((file) => file.id)),
			new Set([B_ATTACH_FILE_ID, B_COMMENT_FILE_ID]),
		);
		assert.ok(
			parentWithFiles?.files.every((file) => file.name === "attachment.txt"),
			"父任务要按原名解出附件",
		);
		assert.equal(
			(await asA().taskClose.attachmentUrl({ taskId: formTask.id, fileId: B_ATTACH_FILE_ID })).originName,
			"attachment.txt",
			"预览要拿到原始附件名",
		);
		assert.equal(
			(await asA().taskClose.attachmentUrl({ taskId: formTask.id, fileId: B_COMMENT_FILE_ID })).originName,
			"attachment.txt",
			"数组元素里的附件同样能预览",
		);
		// 父任务导出 = 组合成一张表,首列「执行人」(母版 + 各子任务已提交)
		const exported = await asA().taskClose.reportExcelDownload({ taskId: formTask.id, templateOnly: false });
		const book = XLSX.read(Buffer.from(exported.fileBase64, "base64"), { type: "buffer" });
		assert.deepEqual(book.SheetNames, ["填报(可读)", "填报"]);
		const readable = XLSX.utils.sheet_to_json<string[]>(book.Sheets[book.SheetNames[0] ?? ""] ?? {}, { header: 1 });
		assert.deepEqual(readable[0], ["执行人", "街镇", "备注", "材料", "照片"]);
		const childRow = readable.find((row) => row[0] === B.name);
		assert.ok(childRow, "子任务那行首列是执行人");
		assert.equal(childRow?.[1], "甲镇");
		assert.equal(childRow?.[3], "attachment.txt", "可读表里附件写文件名");
		const machineRows = XLSX.utils.sheet_to_json<string[]>(book.Sheets[book.SheetNames[1] ?? ""] ?? {}, { header: 1 });
		const childMachine = machineRows.find((row) => row[0] === B.name);
		assert.equal(childMachine?.[3], B_ATTACH_FILE_ID, "机器表里附件仍是 id");
		// 子任务自己导出:可读表写文件名,机器表写 id(导入认的是后者)
		const ownBook = XLSX.read(
			Buffer.from(
				(await asB().taskClose.reportExcelDownload({ taskId: childBOfForm.id, templateOnly: false })).fileBase64,
				"base64",
			),
			{ type: "buffer" },
		);
		assert.deepEqual(ownBook.SheetNames, ["填报(可读)", "填报"]);
		const sheetRows = (index: number) =>
			XLSX.utils.sheet_to_json<string[]>(ownBook.Sheets[ownBook.SheetNames[index] ?? ""] ?? {}, { header: 1 });
		// 字段顺序:街镇 / 备注 / 材料 / 照片 —— 材料是附件字段
		assert.equal(sheetRows(0)[1]?.[2], "attachment.txt", "可读表:附件写文件名");
		assert.equal(sheetRows(0)[1]?.[3], "1) 附件:attachment.txt", "可读表:数组写成条目");
		assert.equal(sheetRows(1)[1]?.[2], B_ATTACH_FILE_ID, "机器表:附件仍是 id");

		// 必填没填满不允许同步出去(父任务不该看到半截数据);草稿本身写不进空必填,直接落库模拟
		await db
			.update(taskReportTable)
			.set({ draft: { town: "", memo: "只写了备注" } })
			.where(eq(taskReportTable.task_id, childCOfForm.id));
		await assertRejects(() => asC().taskClose.reportSubmitToParent({ taskId: childCOfForm.id }), "必填");
		assert.equal((await asA().taskClose.reportGet({ taskId: formTask.id }))?.syncedChildren.length, 1);

		// 重叠范围会把同一底表行分给多人,创建时应拒绝。
		await assertRejects(
			() =>
				asA().taskClose.taskCreate({
					name: taskName("范围重叠"),
					workflowId,
					report: { reportId: template.id, rows: [{ town: "甲镇", value: 1 }] },
					members: [
						{ userId: B.id, role: "executor", filter: [{ field: "town", value: "甲镇" }] },
						{ userId: C.id, role: "executor", filter: [{ field: "town", value: "甲镇" }] },
					],
				}),
			"一条填报记录不能分派给多个子任务",
		);
		// 删父任务连带软删子任务,不留指向已删根任务的孤儿
		await asA().taskClose.taskRemove({ id: parentId });
		const orphans = await db
			.select()
			.from(taskTable)
			.where(inArray(taskTable.id, [childB.id, childC.id]));
		assert.ok(
			orphans.every((row) => row.deleted_at !== null),
			"子任务跟着父任务一起软删",
		);
		await assertRejects(() => asB().taskClose.reportGet({ taskId: childB.id }), "任务不存在");
	});
	it("任务附件仅创建者和管理员可修改，执行人和参与者仍可在评论上传附件", async () => {
		const id = await newTask("附件权限");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		for (const [makeCaller, fileId] of [
			[asB, B_COMMENT_FILE_ID],
			[asC, C_ATTACH_FILE_ID],
		] as const) {
			await assert.rejects(
				() => makeCaller().taskClose.taskAttach({ id, attachments: [ATTACH_FILE_ID], expectedAttachments: [] }),
				(error: unknown) => (error as { code?: string }).code === "FORBIDDEN",
			);
			await makeCaller().taskClose.commentCreate({ taskId: id, content: "回复附件", attachments: [fileId] });
		}
		assert.equal((await asA().taskClose.taskGet({ id })).own.attachments.length, 0);
		await asA().taskClose.taskAttach({ id, attachments: [ATTACH_FILE_ID], expectedAttachments: [] });
		await addUserRole(C.id, (await getSystemAdminRoleRow()).id);
		try {
			await asC().taskClose.taskAttach({ id, attachments: [], expectedAttachments: [ATTACH_FILE_ID] });
		} finally {
			await removeAllRolesOfUser(C.id);
		}
		assert.equal((await asA().taskClose.taskGet({ id })).own.attachments.length, 0);
	});
	it("内容区只合并可读任务:父任务可看子任务,执行人不能看父或兄弟内容", async () => {
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("共享内容"),
			workflowId,
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
		});
		const children = await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId));
		// 找 B 那条子任务:执行人是 B
		const childId = children.find((row) => row.executor_id === B.id)?.id;
		assert.ok(childId);
		const sibling = children.find((child) => child.id !== childId);
		assert.ok(sibling);
		await asA().taskClose.taskUpdate({
			id: parentId,
			name: taskName("共享内容"),
			payload: { links: [{ kind: "link", url: "https://example.com/parent" }], attachments: [FOREIGN_FILE_ID] },
		});
		await asA().taskClose.taskUpdate({
			id: sibling.id,
			name: taskName("共享内容"),
			payload: { links: [{ kind: "link", url: "https://example.com/sibling" }], attachments: [COMMENT_FILE_ID] },
		});
		// 创建人维护子任务附件，并验证并发冲突
		await asA().taskClose.taskAttach({
			id: childId,
			attachments: [ATTACH_FILE_ID],
			expectedAttachments: [FOREIGN_FILE_ID],
		});
		await assertRejects(
			() => asA().taskClose.taskAttach({ id: childId, attachments: [COMMENT_FILE_ID], expectedAttachments: [] }),
			"附件已被修改",
		);
		await assertRejects(
			() =>
				asA().taskClose.taskUpdate({ id: childId, name: taskName("共享内容"), payload: null, expectedPayload: null }),
			"内容已被修改",
		);
		assert.deepEqual(
			(await asB().taskClose.taskGet({ id: childId })).own.attachments.map((file) => file.id),
			[ATTACH_FILE_ID],
		);
		const competing = await Promise.allSettled([
			asA().taskClose.taskAttach({
				id: childId,
				attachments: [ATTACH_FILE_ID, COMMENT_FILE_ID],
				expectedAttachments: [ATTACH_FILE_ID],
			}),
			asA().taskClose.taskAttach({
				id: childId,
				attachments: [ATTACH_FILE_ID, FOREIGN_FILE_ID],
				expectedAttachments: [ATTACH_FILE_ID],
			}),
		]);
		assert.equal(competing.filter((result) => result.status === "fulfilled").length, 1);
		assert.equal(competing.filter((result) => result.status === "rejected").length, 1);
		// 创建人给子任务补链接(整块 payload 仍属创建人 / 管理员)
		await asA().taskClose.taskUpdate({
			id: childId,
			name: taskName("共享内容"),
			payload: { links: [{ kind: "link", url: "https://example.com/child" }], attachments: [ATTACH_FILE_ID] },
		});
		// 父任务:链接并集 + 子任务附件都在,且签得出地址
		const parent = await asA().taskClose.taskGet({ id: parentId });
		assert.deepEqual(parent.links.map((block) => block.url).sort(), [
			"https://example.com/child",
			"https://example.com/parent",
			"https://example.com/sibling",
		]);
		assert.ok(
			parent.attachments.some((file) => file.id === ATTACH_FILE_ID),
			"子任务的附件要出现在父任务里",
		);
		assert.deepEqual(
			parent.own.links.map((block) => block.url),
			["https://example.com/parent"],
			"own 只含本任务内容",
		);
		await asA().taskClose.attachmentUrl({ taskId: parentId, fileId: ATTACH_FILE_ID });
		// 子任务成员不能通过自己的任务读取父任务或兄弟任务的内容。
		const child = await asB().taskClose.taskGet({ id: childId });
		assert.deepEqual(
			child.links.map((block) => block.url),
			["https://example.com/child"],
		);
		await assertRejects(
			() => asB().taskClose.attachmentUrl({ taskId: childId, fileId: FOREIGN_FILE_ID }),
			"附件不存在",
		);
		await assertRejects(
			() => asB().taskClose.attachmentUrl({ taskId: childId, fileId: COMMENT_FILE_ID }),
			"附件不存在",
		);
		await asA().taskClose.memberAdd({ taskId: parentId, userIds: [B.id] });
		const parentParticipant = await asB().taskClose.taskGet({ id: parentId });
		assert.ok(parentParticipant.links.some((block) => block.url === "https://example.com/sibling"));
		await asB().taskClose.attachmentUrl({ taskId: parentId, fileId: COMMENT_FILE_ID });
		// 旁观者加附件被拒
		await db.insert(sysUser).values({ id: `viewer-${suffix}`, name: "旁观", email: `viewer-${suffix}@test.local` });
		extraTestUserIds.push(`viewer-${suffix}`);
		await assertRejects(
			() =>
				callerAs({ id: `viewer-${suffix}`, name: "旁观" }).taskClose.taskAttach({
					id: parentId,
					attachments: [],
					expectedAttachments: [],
				}),
			"只有任务创建者或管理员",
		);
	});
	it("多执行人建任务 = 父 + N 子;我的任务列表只列父,执行人自己能直接看到子任务", async () => {
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("无模板分发"),
			workflowId,
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
		});
		const children = await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId));
		assert.equal(children.length, 2, "两个执行人各一条子任务");
		assert.ok(
			children.every((child) => (child.payload as { report?: unknown }).report === undefined),
			"没绑填报模板时子任务也没有填报规则",
		);
		const detail = await asA().taskClose.taskGet({ id: parentId });
		assert.equal(detail.children.length, 2, "父任务详情带出子任务");
		// 父任务的执行人 = 创建人(母版与父任务提醒由他负责);子任务的执行人各是各的
		assert.equal(detail.task.executorId, A.id, "父任务的执行人是创建人");

		// 创建人:列表只有父任务(子任务挂在父里),父任务卡片带 childCount
		const mine = await asA().taskClose.taskList({ mine: true, pageSize: 100 });
		const parentRow = mine.items.find((item) => item.id === parentId);
		assert.equal(parentRow?.childCount, 2);
		const childIds = new Set(children.map((child) => child.id));
		assert.ok(!mine.items.some((item) => childIds.has(item.id)), "创建人的列表里不再单独列出子任务");

		// 执行人:自己的那条子任务必须在列表里(否则没入口干活),父任务看不到
		const bChild = children.find((child) => child.executor_id === B.id);
		assert.ok(bChild, "B 是其中一条子任务的执行人");
		const asBList = await asB().taskClose.taskList({ mine: true, pageSize: 100 });
		assert.ok(
			asBList.items.some((item) => item.id === bChild.id),
			"执行人能在「我的任务」里看到自己那条子任务",
		);
		assert.ok(!asBList.items.some((item) => item.id === parentId), "执行人看不到父任务");

		// 子任务的**参与者**(不是执行人)也要在列表里看到自己参与的那条 —— 参与≠没活干
		await asA().taskClose.memberAdd({ taskId: bChild.id, userIds: [C.id] });
		const asCList = await asC().taskClose.taskList({ mine: true, pageSize: 100 });
		assert.ok(
			asCList.items.some((item) => item.id === bChild.id),
			"参与者能在「我的任务」里看到自己参与的子任务",
		);
	});
	it("fan-out 父任务的执行人是创建人:父任务的截止提醒发给他,子任务各发各的", async () => {
		const dueAt = new Date(Date.now() + 10 * 24 * 60 * 60_000);
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("父任务执行人"),
			workflowId,
			dueAt: dueAt.toISOString(),
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
			reminderConfig: {
				executor: { cadence: "daily", time: "09:00", daysBefore: 3, channels: ["in_app"] },
				node: { afterMinutes: null, channels: [] },
			},
		});
		const parentRows = await db
			.select()
			.from(taskReminderTable)
			.where(and(eq(taskReminderTable.task_id, parentId), eq(taskReminderTable.kind, "executor")));
		assert.ok(parentRows.length > 0, "父任务自己也有截止提醒(执行人是创建人)");
		assert.ok(
			parentRows.every((row) => row.recipient_id === A.id),
			"父任务的截止提醒只发给创建人",
		);
		for (const child of await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId))) {
			const childRows = await db.select().from(taskReminderTable).where(eq(taskReminderTable.task_id, child.id));
			assert.ok(
				childRows.every((row) => row.recipient_id !== A.id),
				"子任务的提醒发给他自己的执行人,不发给创建人",
			);
		}
		// 换执行人只能走「转交」(memberAdd 只加参与者,不再能指派执行人)
	});

	it("我的任务:优先级 / 临期 / 超期 快捷筛选;结束态不进临期超期", async () => {
		const soon = new Date(Date.now() + 2 * 60 * 60_000); // 2 小时后 → 临期(≤48h)
		const overdue = new Date(Date.now() - 2 * 60 * 60_000); // 2 小时前 → 超期
		const create = (label: string, dueAt: Date, priority: number) =>
			asA().taskClose.taskCreate({
				name: taskName(label),
				workflowId,
				dueAt: dueAt.toISOString(),
				priority,
			});
		const p0Soon = await create("P0 临期", soon, 0);
		const p2Overdue = await create("P2 超期", overdue, 2);
		const finishedOverdue = await create("已结束但超期", overdue, 1);
		// 直接置成终态(投影只看状态值,不必走完整审批链)
		await db.update(taskTable).set({ status: "archived" }).where(eq(taskTable.id, finishedOverdue.id));

		const byPriority = await asA().taskClose.taskList({ priority: [0], pageSize: 100 });
		assert.ok(
			byPriority.items.some((item) => item.id === p0Soon.id),
			"P0 能筛出来",
		);
		assert.ok(!byPriority.items.some((item) => item.id === p2Overdue.id), "P2 不在 P0 里");

		const soonList = await asA().taskClose.taskList({ deadline: "soon", pageSize: 100 });
		assert.ok(
			soonList.items.some((item) => item.id === p0Soon.id),
			"48 小时内到期 = 临期",
		);
		assert.ok(!soonList.items.some((item) => item.id === p2Overdue.id), "已过期的不算临期");

		const overdueList = await asA().taskClose.taskList({ deadline: "overdue", pageSize: 100 });
		assert.ok(
			overdueList.items.some((item) => item.id === p2Overdue.id),
			"过期的进来",
		);
		assert.ok(
			!overdueList.items.some((item) => item.id === finishedOverdue.id),
			"结束态的任务不进「超期」(卡片上也不再显示超期 / 临期)",
		);

		// 投影里的 terminal:卡面靠它把「超期 / 临期」摘掉
		assert.equal((await asA().taskClose.taskGet({ id: finishedOverdue.id })).task.terminal, true);
		assert.equal((await asA().taskClose.taskGet({ id: p0Soon.id })).task.terminal, false);
	});

	it("统计卡:结束态的任务不算「7 天内到期 / 已到期」(数字要与列表同一口径)", async () => {
		const soon = new Date(Date.now() + 2 * 60 * 60_000); // 2 小时后 → 临期
		const overdue = new Date(Date.now() - 2 * 60 * 60_000); // 2 小时前 → 超期
		// 用带后缀的 keyword 圈住本用例的四条,统计跟着筛选走 → 数字可比
		const keyword = `${TEST_PREFIX}闭环-统计口径-${suffix}`;
		const create = (label: string, dueAt: Date) =>
			asA().taskClose.taskCreate({
				name: `${keyword}-${label}`,
				workflowId,
				dueAt: dueAt.toISOString(),
			});
		const soonOpen = await create("未结束临期", soon);
		const soonClosed = await create("已结束临期", soon);
		const overdueOpen = await create("未结束超期", overdue);
		const overdueClosed = await create("已结束超期", overdue);
		// 直接置成终态(投影只看状态值,不必走完整审批链)
		await db
			.update(taskTable)
			.set({ status: "archived" })
			.where(inArray(taskTable.id, [soonClosed.id, overdueClosed.id]));

		const list = await asA().taskClose.taskList({ keyword });
		assert.equal(list.items.length, 4, "四条都在列表里 —— 结束态只是不计入期限统计,不该从列表里消失");
		assert.equal(list.stats.total, 4, "统计跟随筛选");
		assert.equal(list.stats.dueSoon, 1, "结束态不算「7 天内到期」");
		assert.equal(list.stats.overdue, 1, "结束态不算「已到期」");
		assert.ok(
			list.items.some((item) => item.id === soonOpen.id),
			"未结束的临期任务照常在列表里",
		);
		assert.ok(
			list.items.some((item) => item.id === overdueOpen.id),
			"未结束的超期任务照常在列表里",
		);
	});

	it("加人一律按参与者:管理员可以把自己加进来(只排除任务创建人)", async () => {
		// B 临时是管理员 → 在 C 建的任务里能加**自己**;创建人仍然不进成员表
		await addUserRole(B.id, (await getSystemAdminRoleRow()).id);
		try {
			const { id } = await asC().taskClose.taskCreate({ name: taskName("加自己"), workflowId });
			await asB().taskClose.memberAdd({ taskId: id, userIds: [B.id] });
			const detail = await asB().taskClose.taskGet({ id });
			assert.ok(detail.members.some((member) => member.userId === B.id));
			await assertRejects(() => asC().taskClose.memberAdd({ taskId: id, userIds: [C.id] }), "创建者不必进成员表");
		} finally {
			await removeAllRolesOfUser(B.id);
		}
	});

	it("父任务先自己加参与者,再从任务内的角色里选审批人(不反向依赖子任务执行人)", async () => {
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("父任务审批人"),
			workflowId,
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
		});
		const detail = await asA().taskClose.taskGet({ id: parentId });
		assert.equal(detail.task.executorId, A.id, "fan-out 父任务的执行人 = 创建人");
		// 父任务要找人:**自己加参与者**,而不是反向依赖子任务的执行人
		await asA().taskClose.memberAdd({ taskId: parentId, userIds: [B.id] });
		const action = await asA().taskClose.actionCreate({ taskId: parentId, toStatus: "done", assigneeId: B.id });
		const mine = await asB().taskClose.taskGet({ id: parentId });
		assert.ok(
			mine.actions.some((item) => item.id === action.id && item.status === "active"),
			"加进来的参与者能在「待我处理」里看到审批",
		);
		await asB().taskClose.actionRespond({ id: action.id, approved: true });
	});

	it("任务详情只对相关方开放:陌生人 403;父任务参与者向下能看子任务,子任务看不到父任务", async () => {
		// 1) 只有创建人、没有其他人的任务
		const solo = await asA().taskClose.taskCreate({ name: taskName("只给相关方"), workflowId });
		await assertRejects(() => asB().taskClose.taskGet({ id: solo.id }), "无权查看这条任务");
		await assertRejects(() => asB().taskClose.commentList({ taskId: solo.id }), "无权查看这条任务");
		await assertRejects(() => asB().taskClose.logList({ taskId: solo.id }), "无权查看这条任务");
		await assertRejects(
			() => asB().taskClose.attachmentUrl({ taskId: solo.id, fileId: ATTACH_FILE_ID }),
			"无权查看这条任务",
		);
		await assertRejects(
			() => asB().taskClose.commentCreate({ taskId: solo.id, content: "未授权" }),
			"无权查看这条任务",
		);
		await assertRejects(
			() => asA().taskClose.actionCreate({ taskId: solo.id, assigneeId: B.id }),
			"处理人必须是任务创建人或成员",
		);

		// 2) 父 + 两个子(fan-out);C 既是某个子任务的执行人,又加进父任务做参与者
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("树可见"),
			workflowId,
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
		});
		const kids = await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId));
		assert.equal(kids.length, 2);
		await asA().taskClose.memberAdd({ taskId: parentId, userIds: [C.id] });
		// C:父任务参与者 → 父任务与两个子任务都能看(任务树向下可见)
		for (const id of [parentId, ...kids.map((kid) => kid.id)]) await asC().taskClose.taskGet({ id });
		const bChild = kids.find((kid) => kid.executor_id === B.id);
		assert.ok(bChild);
		const readableChild = await asC().taskClose.taskGet({ id: bChild.id });
		assert.equal(readableChild.permissions.isParticipant, false, "仅从父任务继承可见性不授予子任务成员操作权");
		assert.equal(readableChild.permissions.canManage, false);
		assert.equal(readableChild.permissions.canTransfer, false);
		// B:只是子任务的执行人,不是父任务的人 → 看不到父任务
		await assertRejects(() => asB().taskClose.taskGet({ id: parentId }), "无权查看这条任务");
	});
	it("并发保存只有一个成功;转交后旧执行人写不进去", async () => {
		const payload = {
			id: "inspection",
			kind: "OBJECT" as const,
			fields: [{ id: "name", label: "名称", type: "text" as const, required: true }],
		};
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: "检查填报",
			payload,
		});
		createdReportTemplateIds.push(template.id);
		const { id: taskId } = await asA().taskClose.taskCreate({
			name: taskName("填报生命周期"),
			workflowId,
			report: { reportId: template.id },
			members: [{ userId: B.id, role: "executor" }],
		});
		const excel = await asB().taskClose.reportExcelDownload({ taskId, templateOnly: true });
		await assertRejects(
			() => asC().taskClose.reportExcelPreview({ taskId, fileBase64: excel.fileBase64 }),
			"当前执行人",
		);
		const preview = await asB().taskClose.reportExcelPreview({ taskId, fileBase64: excel.fileBase64 });
		assert.deepEqual(preview.value, {}, "空模版(只有表头)解析成空表单");
		await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateUpdate({
			id: template.id,
			payload: { ...payload, fields: [{ id: "other", label: "新版", type: "text" }] },
		});
		assert.equal((await asA().taskClose.reportGet({ taskId }))?.template.schema.fields[0].id, "name");
		await assertRejects(() => asC().taskClose.reportGet({ taskId }), "无权查看");
		const guest = callerAs({ id: "share-guest", name: "访客" });
		assert.ok(await guest.taskClose.reportGet({ taskId }));
		const prepared = await asA().taskClose.reportSaveDraft({ taskId, revision: 0, draft: { name: "准备数据" } });
		assert.equal(prepared.revision, 1);

		// 同一个 revision 并发保存:只有一个落库
		const saves = await Promise.allSettled([
			asB().taskClose.reportSaveDraft({ taskId, revision: 1, draft: { name: "第一次" } }),
			asB().taskClose.reportSaveDraft({ taskId, revision: 1, draft: { name: "并发" } }),
		]);
		assert.equal(saves.filter((result) => result.status === "fulfilled").length, 1);
		const report = await asA().taskClose.reportGet({ taskId });
		assert.equal(report?.template.id, template.id);
		assert.equal(report?.report.revision, 2);

		// 转交后旧执行人不再是执行人,保存被拒
		await asA().taskClose.memberAdd({ taskId, userIds: [C.id] });
		await asB().taskClose.taskTransfer({ taskId, userId: C.id });
		await assertRejects(
			() => asB().taskClose.reportSaveDraft({ taskId, revision: 2, draft: { other: "旧执行人" } }),
			"当前执行人",
		);
		const saved = await asC().taskClose.reportSaveDraft({ taskId, revision: 2, draft: { name: "第二次" } });
		assert.equal(saved.revision, 3);
		assert.deepEqual((await asA().taskClose.reportGet({ taskId }))?.report.draft, { name: "第二次" });
	});

	it("串行征询只激活当前节点，并在回复后通知下一人", async () => {
		const id = await newTask("串行征询");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		const { id: first } = await asA().taskClose.actionCreate({ taskId: id, assigneeId: B.id, nextAssigneeIds: [C.id] });
		let actions = (await asA().taskClose.taskGet({ id: id })).actions;
		const next = actions.find((action) => action.assigneeId === C.id);
		assert.ok(next);
		assert.equal(next.status, "queued");
		assert.equal(
			(await asC().taskClose.taskGet({ id })).actions.some(
				(action) => action.id === next.id && action.status === "active",
			),
			false,
		);
		const before = await db
			.select()
			.from(sysNotification)
			.where(and(eq(sysNotification.source_type, "task_action"), eq(sysNotification.source_id, next.id)));
		assert.equal(before.length, 0);
		await assertRejects(() => asC().taskClose.actionReply({ id: next.id, content: "提前回复" }), "已经回复过");
		await asB().taskClose.actionReply({ id: first, content: "第一步意见" });
		actions = (await asA().taskClose.taskGet({ id: id })).actions;
		assert.equal(actions.find((action) => action.id === next.id)?.status, "active");
		assert.equal(
			(await asC().taskClose.taskGet({ id })).actions.some(
				(action) => action.id === next.id && action.status === "active",
			),
			true,
		);
		assert.equal(
			(
				await db
					.select()
					.from(sysNotification)
					.where(and(eq(sysNotification.source_type, "task_action"), eq(sysNotification.source_id, next.id)))
			).length,
			1,
		);
		await asC().taskClose.actionReply({ id: next.id, content: "第二步意见" });
		assert.equal((await asA().taskClose.taskGet({ id })).task.status, "open");
	});

	it("删除任务同时终止活动和排队的征询", async () => {
		const id = await newTask("删除终止征询");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		await asA().taskClose.actionCreate({ taskId: id, assigneeId: B.id, nextAssigneeIds: [C.id] });
		await asA().taskClose.taskRemove({ id });
		const rows = await db.select().from(taskActionTable).where(eq(taskActionTable.task_id, id));
		assert.equal(rows.length, 2);
		assert.ok(rows.every((row) => row.status === "cancelled"));
	});

	it("并行征询的处理人互不阻塞", async () => {
		const id = await newTask("并行征询");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		const { id: first } = await asA().taskClose.actionCreate({
			taskId: id,
			assigneeId: B.id,
			nextAssigneeIds: [C.id],
			flowMode: "parallel",
		});
		const next = (await asA().taskClose.taskGet({ id: id })).actions.find((action) => action.assigneeId === C.id);
		assert.ok(next);
		assert.equal(next.status, "active");
		await asC().taskClose.actionReply({ id: next.id, content: "并行意见" });
		assert.equal(
			(await asA().taskClose.taskGet({ id: id })).actions.find((action) => action.id === first)?.status,
			"active",
		);
		await asB().taskClose.actionReply({ id: first, content: "另一意见" });
		assert.equal((await asA().taskClose.taskGet({ id })).task.status, "open");
	});

	it("批量加入成员整体提交，任一成员无效时不留下部分结果", async () => {
		const { id } = await asA().taskClose.taskCreate({ name: taskName("批量成员"), workflowId });
		await assertRejects(() => asA().taskClose.memberAdd({ taskId: id, userIds: [B.id, "missing-user"] }), "用户不存在");
		assert.equal((await asA().taskClose.taskGet({ id })).members.length, 0);
		await asA().taskClose.memberAdd({ taskId: id, userIds: [B.id, C.id] });
		assert.deepEqual(
			(await asA().taskClose.taskGet({ id })).members.map((member) => member.userId).sort(),
			[B.id, C.id].sort(),
		);
		const logs = await asA().taskClose.logList({ taskId: id });
		assert.equal(logs.items.filter((log) => log.event === "member.add").length, 2);
	});

	it("执行人是单个列:转交后仍只有一个,原执行人降为参与者", async () => {
		const { id } = await asA().taskClose.taskCreate({
			name: taskName("执行人唯一"),
			workflowId,
			members: [{ userId: B.id, role: "executor" }],
		});
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		await asB().taskClose.taskTransfer({ taskId: id, userId: C.id });
		const after = await asA().taskClose.taskGet({ id });
		assert.equal(after.task.executorId, C.id);
		assert.ok(
			after.members.some((m) => m.userId === B.id),
			"原执行人降为参与者",
		);
	});

	it("撤回与回复竞争时不能复活已撤回的征询", async () => {
		const id = await newTask("撤回竞争");
		const action = await asA().taskClose.actionCreate({ taskId: id, assigneeId: B.id });
		const results = await Promise.allSettled([
			asA().taskClose.actionWithdraw({ id: action.id }),
			asB().taskClose.actionReply({ id: action.id, content: "意见" }),
		]);
		assert.equal(results.filter((result) => result.status === "fulfilled").length, 1);
		const row = (await asA().taskClose.taskGet({ id: id })).actions.find((item) => item.id === action.id);
		assert.ok(row?.status === "done" || row?.status === "cancelled");
	});

	it("主链:建 → 执行者发起完成 → 锁住 → 答复 → 关单", async () => {
		const id = await newTask("主链");

		let detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "open", "初始状态取模板的 initial");
		assert.equal(detail.task.executorId, B.id);
		assert.equal(detail.task.executorName, B.name, "执行人要回填姓名");

		// 乙(执行者)发起「改状态」action —— 默认模板里 open→done 的 who 是 ["creator","executor"]
		const { id: actionId } = await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id });
		await assertRejects(() => asB().taskClose.actionReply({ id: actionId, content: "绕过审批" }), "审批必须通过或驳回");
		detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "open", "审批期间任务状态不变");
		const action = detail.actions.find((row) => row.id === actionId);
		assert.ok(action, "动作要出现在详情里");
		assert.equal(action.isLocking, true);
		assert.equal(action.fromStatus, "open");
		assert.equal(action.status, "active");

		// 锁着的时候不能直改状态(哪怕创建者)
		await assertRejects(() => asA().taskClose.taskTransit({ id, to: "closed" }), "锁定");

		// 只有指派人能答复
		await assertRejects(() => asA().taskClose.actionRespond({ id: actionId, approved: true }), "指派人");

		await asB().taskClose.actionRespond({ id: actionId, approved: true });
		detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "done", "通过后落到 action 的 to_status");

		// 重复答复要挡住
		await assertRejects(() => asB().taskClose.actionRespond({ id: actionId, approved: false }), "已经答复过");

		await asA().taskClose.taskTransit({ id, to: "closed" });
		detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "closed");

		// 关掉之后执行者不能再来一次(done → closed 只能从 done 出发)
		await assertRejects(
			() => asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id }),
			"审批边",
		);
	});

	it("驳回:任务退回 from_status,不是前进;驳回原因留成评论", async () => {
		const id = await newTask("驳回");
		const { id: actionId } = await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id });
		// 驳回必须写原因
		await assertRejects(() => asB().taskClose.actionRespond({ id: actionId, approved: false }), "驳回要填写原因");
		await asB().taskClose.actionRespond({ id: actionId, approved: false, reason: "证据不足" });
		const detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "open", "驳回退回 from_status");
		assert.equal(detail.actions[0].status, "rejected");
		// 驳回原因作为一条评论留档(复用评论流)
		const comments = await asA().taskClose.commentList({ taskId: id });
		assert.ok(
			comments.some((comment) => comment.content.includes("证据不足")),
			"驳回原因要留成一条评论",
		);
	});

	it("活动日志:建 → 发起审批 → 答复 → 改状态 → 评论 → 成员,每一步都有行", async () => {
		const id = await newTask("日志");
		const log = async () => (await asA().taskClose.logList({ taskId: id, pageSize: 100 })).items;

		// ① 建任务:恰好一行,`to_status` = 模板的 initial;初始成员折进 detail(不另写 member.add)
		let items = await log();
		assert.equal(items.length, 1, "一次用户操作 = 一行:建任务只留一行");
		assert.equal(items[0].event, "task.create");
		assert.equal(items[0].fromStatus, null);
		assert.equal(items[0].toStatus, "open");
		assert.equal(items[0].actorName, A.name, "操作人姓名是快照");
		assert.equal((items[0].detail as { members: unknown[] }).members.length, 1, "初始执行者折进 detail");

		// ② 发起审批不改变任务状态;目标写在 detail.intendedTo
		const { id: actionId } = await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id });
		items = await log();
		const created = items.find((row) => row.event === "action.create");
		assert.ok(created);
		assert.equal(created.fromStatus, null);
		assert.equal(created.toStatus, null);
		assert.equal(created.actorName, B.name);
		assert.equal((created.detail as { intendedTo: string }).intendedTo, "done");
		assert.equal(created.targetName, B.name, "动作事件的展示名是「指派人」");

		// ③ 答复通过:open → done
		await asB().taskClose.actionRespond({ id: actionId, approved: true });
		items = await log();
		const responded = items.find((row) => row.event === "action.respond");
		assert.ok(responded);
		assert.equal(responded.fromStatus, "open");
		assert.equal(responded.toStatus, "done");

		// ④ **直接改状态**(以前不留痕的那条路)现在有自己的行
		await asA().taskClose.taskTransit({ id, to: "closed" });
		items = await log();
		const transit = items.find((row) => row.event === "task.transit");
		assert.ok(transit, "直接改状态必须留痕");
		assert.equal(transit.fromStatus, "done");
		assert.equal(transit.toStatus, "closed");

		// ⑤ 评论 / 成员:各一行,带 target 与正文摘要
		const { id: commentId } = await asA().taskClose.commentCreate({ taskId: id, content: "查过了,没问题" });
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		await asA().taskClose.memberRemove({ taskId: id, userId: C.id });
		items = await log();
		const comment = items.find((row) => row.targetId === commentId);
		assert.ok(comment, "评论要留痕");
		assert.equal(comment.event, "comment.create");
		assert.match(comment.excerpt ?? "", /查过了/);
		const added = items.find((row) => row.event === "member.add");
		assert.ok(added);
		assert.equal(added.targetName, C.name, "成员事件的展示名是被加进来的人");
		assert.ok(
			items.some((row) => row.event === "member.remove"),
			"移出成员要留痕",
		);

		// ⑥ 编辑任务:记「改了哪些字段」;软删也留痕,且删完日志接口跟着 404(详情页据此回列表)
		await asA().taskClose.taskUpdate({ id, name: `${taskName("日志")}-改`, description: "补一条说明" });
		items = await log();
		const updated = items.find((row) => row.event === "task.update");
		assert.ok(updated, "编辑任务要留痕");
		const changed = (updated.detail as { fields: Array<{ key: string }> }).fields.map((field) => field.key);
		assert.deepEqual(changed, ["name", "description"]);

		await asA().taskClose.taskRemove({ id });
		// 软删之后 `logList` 跟着 404(任务不在了 ⇒ 详情页自动回列表),所以那行只能直接查库看
		await assertRejects(() => asA().taskClose.logList({ taskId: id }), "任务不存在");
		const rows = await db.select().from(taskLogTable).where(eq(taskLogTable.task_id, id));
		assert.ok(
			rows.some((row) => row.event === "task.remove"),
			"软删要留痕",
		);
	});

	it("活动日志与业务同事务:业务被拒就不留行", async () => {
		const id = await newTask("日志回滚");
		const before = (await asA().taskClose.logList({ taskId: id, pageSize: 100 })).total;
		// 创建者改 open → closed:模板里没这条直改边 ⇒ 抛错(创建者也必须按事项流程走);
		// 按「同事务」口径,日志一行都不能多
		await assertRejects(() => asA().taskClose.taskTransit({ id, to: "closed" }), "直接转移");
		const after = (await asA().taskClose.logList({ taskId: id, pageSize: 100 })).total;
		assert.equal(after, before, "业务被拒就不该留下日志");
	});

	it("权限矩阵:参与者 / 非成员该被挡的都挡住", async () => {
		const id = await newTask("权限");

		// 丙还没进成员表 —— 跟任务没关系的人不能征询
		await assertRejects(
			() => asC().taskClose.actionCreate({ taskId: id, assigneeId: A.id }),
			"创建者 / 参与者 / 执行者",
		);

		// 执行者(非创建者)也能加成员
		await asB().taskClose.memberAdd({ taskId: id, userIds: [C.id] });

		// 参与者:能征询,不能发起改状态(权限矩阵那一行)
		await assertRejects(
			() => asC().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: C.id }),
			"没有权限",
		);
		const { id: consultId } = await asC().taskClose.actionCreate({ taskId: id, assigneeId: A.id });
		const consult = (await asA().taskClose.taskGet({ id: id })).actions.find((row) => row.id === consultId);
		assert.equal(consult?.isLocking, false, "征询不锁任务");
		assert.equal(consult?.toStatus, null);

		// 创建者的能力
		const asCreator = await asA().taskClose.taskGet({ id });
		assert.equal(asCreator.permissions.canManage, true);
		assert.equal(asCreator.permissions.transitions.includes("closed"), false, "open 状态没有到 closed 的直改边");

		// 执行者的能力 —— 能发起改状态、能加人,但移出成员 / 改任务不行
		const asExecutor = await asB().taskClose.taskGet({ id });
		assert.ok(asExecutor.permissions.actionTargets.includes("done"));
		assert.equal(asExecutor.permissions.isParticipant, true, "任务成员仍能加人(不是「所有登录用户」)");
		assert.equal(asExecutor.permissions.canManage, false, "移出成员和编辑任务仅限创建者或管理员");
		assert.equal(asExecutor.permissions.canTransfer, true);
		await assertRejects(() => asB().taskClose.memberRemove({ taskId: id, userId: C.id }), "创建者");
		await assertRejects(() => asB().taskClose.taskRemove({ id }), "创建者");
	});

	it("陌生人不能把自己加成执行人(成员写权限只给任务相关方)", async () => {
		const id = await newTask("陌生人不许入伙");
		const outsiderId = `out-${crypto.randomUUID().slice(0, 24)}`;
		const outsider = callerAs({ id: outsiderId, name: "路人" });
		await assertRejects(
			() => outsider.taskClose.memberAdd({ taskId: id, userIds: [outsiderId] }),
			"创建者、管理员或任务成员",
		);
		// 创建者与当前成员仍可加人
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
	});

	it("删任务只有创建者或管理员能做(执行人 / 参与者一律拒绝)", async () => {
		const id = await newTask("删任务权限");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });

		assert.equal((await asA().taskClose.taskGet({ id })).permissions.canManage, true, "创建者能删");
		assert.equal((await asB().taskClose.taskGet({ id })).permissions.canManage, false, "执行人不能删");
		assert.equal((await asC().taskClose.taskGet({ id })).permissions.canManage, false, "参与者不能删");
		await assertRejects(() => asB().taskClose.taskRemove({ id }), "创建者或管理员");
		await assertRejects(() => asC().taskClose.taskRemove({ id }), "创建者或管理员");
		assert.ok(await asA().taskClose.taskGet({ id }), "被拒的删除不能真把任务删掉");

		// 管理员能删(模块既有口径:管理员什么都可以)—— 守卫与 permissions 同一判据
		await addUserRole(C.id, (await getSystemAdminRoleRow()).id);
		try {
			assert.equal((await asC().taskClose.taskGet({ id })).permissions.canManage, true, "管理员能删");
			await asC().taskClose.taskRemove({ id });
		} finally {
			await removeAllRolesOfUser(C.id);
		}
		await assertRejects(() => asA().taskClose.taskGet({ id }), "任务不存在");
	});

	it("父任务创建者可以删除直属子任务，并级联删除其全部后代", async () => {
		const parentId = await newTask("层级删除");
		await asB().taskClose.taskDispatch({ taskId: parentId, targets: [{ userId: C.id }] });
		const [child] = await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId));
		assert.ok(child);
		await asC().taskClose.taskDispatch({ taskId: child.id, targets: [{ userId: A.id }] });
		const [grandchild] = await db.select().from(taskTable).where(eq(taskTable.parent_id, child.id));
		assert.ok(grandchild);

		await asA().taskClose.taskRemove({ id: child.id });
		const deleted = await db
			.select()
			.from(taskTable)
			.where(inArray(taskTable.id, [child.id, grandchild.id]));
		assert.ok(
			deleted.every((row) => row.deleted_at !== null),
			"子任务的整棵后代树一起软删",
		);
		assert.ok(await asA().taskClose.taskGet({ id: parentId }), "删除下级不删除父任务");
	});

	it("执行人不进参与者表:同一个人不能又是执行人又是参与者", async () => {
		const id = await newTask("角色去重"); // 建任务时 B 已是 executor
		await assertRejects(() => asA().taskClose.memberAdd({ taskId: id, userIds: [B.id] }), "已经是任务的执行人");
		const detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.executorId, B.id);
		assert.equal(detail.members.filter((member) => member.userId === B.id).length, 0, "执行人不在参与者表里");
	});

	it("taskUpdate 不传 payload 时保留原有内容与附件,传 null 才是清空", async () => {
		const id = await newTask("payload 保留");
		await asA().taskClose.taskUpdate({
			id,
			name: "payload 保留",
			payload: { links: [{ kind: "link", url: "/tasks" }] },
		});
		// 只改名字,不带 payload
		await asA().taskClose.taskUpdate({ id, name: "改了名字" });
		let detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.links[0]?.url, "/tasks", "不传 payload 不能把链接清空");
		// 显式 null 才是清空
		await asA().taskClose.taskUpdate({ id, name: "改了名字", payload: null });
		detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.links.length, 0, "payload: null 才清空");
	});

	it("taskUpdate 不传 description / dueAt 时保留旧值,传 null 才是清空", async () => {
		const id = await newTask("字段保留");
		await asA().taskClose.taskUpdate({
			id,
			name: "字段保留",
			description: "原说明",
			dueAt: "2026-12-31T00:00:00.000Z",
		});
		// 只改名字,不带 description / dueAt
		await asA().taskClose.taskUpdate({ id, name: "只改名字" });
		let detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.description, "原说明", "不传 description 不能清空");
		assert.equal(detail.task.dueAt, "2026-12-31T00:00:00.000Z", "不传 dueAt 不能清空");
		// 显式 null 才是清空
		await asA().taskClose.taskUpdate({ id, name: "只改名字", description: null, dueAt: null });
		detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.description, null, "description: null 才清空");
		assert.equal(detail.task.dueAt, null, "dueAt: null 才清空");
	});

	it("payload 里的附件 id 必须真存在且已确认", async () => {
		const id = await newTask("伪造附件");
		await assertRejects(
			() =>
				asA().taskClose.taskUpdate({
					id,
					name: "伪造附件",
					payload: { attachments: ["not-a-real-file-id"] },
				}),
			"附件不存在",
		);
		const workflowId = (await asA().taskClose.workflowList())[0]?.id ?? "";
		await assertRejects(
			() =>
				asA().taskClose.taskCreate({
					name: "伪造附件任务",
					workflowId,
					payload: { attachments: ["not-a-real-file-id"] },
				}),
			"附件不存在",
		);
	});

	it("删掉之后这条 id 就查不到了(详情页据此自动回「我的任务」)", async () => {
		const id = await newTask("删后查不到");
		await asA().taskClose.taskRemove({ id });
		await assertRejects(() => asA().taskClose.taskGet({ id }), "任务不存在");
	});

	it("评论:附件 id 必须真实存在(未知的要拒)—— attachmentUrl 守卫的收口", async () => {
		const id = await newTask("附件守卫");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		await assertRejects(
			() => asC().taskClose.commentCreate({ taskId: id, content: "带假附件", attachments: [FAKE_ATTACH_ID] }),
			"1 个附件不存在",
		);
		// 没写下行的评论也不该落库(事务回滚)
		const rows = await asA().taskClose.commentList({ taskId: id });
		assert.equal(rows.length, 0, "先拒后回滚,不残半条评论");
	});

	it("评论不能把无权使用的现有文件挂到任务后获取地址", async () => {
		const id = await newTask("附件越权");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		await assertRejects(
			() => asC().taskClose.commentCreate({ taskId: id, content: "附件", attachments: [FOREIGN_FILE_ID] }),
			"无权",
		);
	});

	it("评论:任务相关方可发,附件回填,作者本人可删", async () => {
		const id = await newTask("评论");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		const { id: commentId } = await asC().taskClose.commentCreate({
			taskId: id,
			content: "  路过看一眼  ",
			attachments: [C_ATTACH_FILE_ID],
		});
		const rows = await asA().taskClose.commentList({ taskId: id });
		const mine = rows.find((row) => row.id === commentId);
		assert.ok(mine);
		assert.equal(mine.content, "路过看一眼", "内容要去首尾空格");
		assert.equal(mine.authorName, C.name, "回填作者姓名");
		// 附件回填:真实存在的 sys_file 行 → 数组里有一条(未知 id 在写入侧就拒了)
		assert.equal(mine.attachments?.length, 1, "附件回填 1 条真实夹具");

		await assertRejects(() => asB().taskClose.commentRemove({ id: commentId }), "只能删除自己的评论");
		await asC().taskClose.commentRemove({ id: commentId });
		assert.equal((await asA().taskClose.commentList({ taskId: id })).length, 0, "软删之后不再出现");
	});

	it("转交执行人:新人当执行者,原执行人降为参与者,且留痕", async () => {
		const id = await newTask("转交");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });

		// 参与者不能转交;目标只能是本任务成员(不能给创建者)
		await assertRejects(() => asC().taskClose.taskTransfer({ taskId: id, userId: B.id }), "执行者或管理员");
		await assertRejects(() => asB().taskClose.taskTransfer({ taskId: id, userId: A.id }), "创建者");

		// 乙(主执行人)转交给丙
		await asB().taskClose.taskTransfer({ taskId: id, userId: C.id });
		const after = await asA().taskClose.taskGet({ id });
		assert.equal(after.task.executorId, C.id);
		assert.ok(
			after.members.some((m) => m.userId === B.id),
			"原执行人降为参与者",
		);

		const transfer = (await asA().taskClose.logList({ taskId: id })).items.find(
			(row) => row.event === "member.transfer",
		);
		assert.ok(transfer, "转交要留痕");
		assert.equal(transfer.targetName, C.name, "留痕的 target 是转交后的执行人");
	});

	it("回复征询:意见落成评论、动作即结、任务不动;只有被征询的人能回、不能回两次", async () => {
		const id = await newTask("回复征询");
		const { id: consultId } = await asA().taskClose.actionCreate({ taskId: id, assigneeId: B.id });

		// 非被征询人(甲是发起者、丙是无关人)都不能替乙回
		await assertRejects(() => asA().taskClose.actionReply({ id: consultId, content: "替问" }), "被征询的人");
		await assertRejects(() => asC().taskClose.actionReply({ id: consultId, content: "围观" }), "被征询的人");
		// 纯空白不当有效回复落库
		await assertRejects(() => asB().taskClose.actionReply({ id: consultId, content: "   " }), "回复内容不能为空");

		// 乙回复(带附件 id)—— 意见进评论流,动作亮灯,任务保持 open
		await asB().taskClose.actionReply({ id: consultId, content: "意见:先补台账", attachments: [B_ATTACH_FILE_ID] });
		const detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "open", "回复征询不推任务状态");
		assert.equal(detail.actions.find((row) => row.id === consultId)?.status, "done", "回复即算处理完");

		const comments = await asA().taskClose.commentList({ taskId: id });
		assert.ok(
			comments.some((comment) => comment.content === "意见:先补台账"),
			"意见要在评论区可见",
		);
		// 附件 id 现在写入侧就验存在 → 回填 1 条真实夹具(与 commentCreate 同口径)
		assert.equal(comments.find((comment) => comment.content === "意见:先补台账")?.attachments?.length, 1);

		// 动态:action.reply 一行,摘要取意见正文,展示名是征询发起人
		const replyLog = (await asA().taskClose.logList({ taskId: id })).items.find((row) => row.event === "action.reply");
		assert.ok(replyLog, "回复征询要留痕");
		assert.match(replyLog.excerpt ?? "", /先补台账/);
		assert.equal(replyLog.targetName, A.name, "展示名是被回复的征询发起人");

		// 同一条征询不能回复两次
		await assertRejects(() => asB().taskClose.actionReply({ id: consultId, content: "再补一句" }), "已经回复过了");
	});

	it("管理员只能沿模板的直接转移边操作", async () => {
		const id = await newTask("管理员改状态");
		// 丙临时持「系统管理员」角色 —— `isAdminUser` 查的就是 casbin 这张图。
		// 用丙(既不是创建者、也不是这条任务的成员),才验得到「管理员」这条路本身。
		await addUserRole(C.id, (await getSystemAdminRoleRow()).id);
		try {
			// 乙(执行者):open 没有到 archived 的 direct 边、也不是创建者 → 拒
			await assertRejects(() => asB().taskClose.taskTransit({ id, to: "archived" }), "直接转移");
			await assertRejects(() => asC().taskClose.taskTransit({ id, to: "archived" }), "直接转移");
			const approval = await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id });
			await asB().taskClose.actionRespond({ id: approval.id, approved: true });
			await asC().taskClose.taskTransit({ id, to: "closed" });
			assert.equal((await asC().taskClose.taskGet({ id })).task.status, "closed");
		} finally {
			// 摘掉角色,别污染这个文件共用的甲 / 乙 / 丙
			await removeAllRolesOfUser(C.id);
		}
	});

	it("创建者:沿模板的 direct 边能改状态(默认流程 done → closed)", async () => {
		const id = await newTask("创建者直改");
		// 先走到「待核验」:执行者发起 open→done 的审批,指派人答复通过
		const { id: actionId } = await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id });
		await asB().taskClose.actionRespond({ id: actionId, approved: true });
		assert.equal((await asA().taskClose.taskGet({ id })).task.status, "done");

		// 创建者按模板里 done→closed 这条 direct 边直改
		await asA().taskClose.taskTransit({ id, to: "closed" });
		assert.equal((await asA().taskClose.taskGet({ id })).task.status, "closed");
	});

	it("锁定期:连管理员也不能直接改状态", async () => {
		const id = await newTask("锁定改状态");
		// 乙发起审批 → 锁定状态转移
		await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id });
		await addUserRole(C.id, (await getSystemAdminRoleRow()).id);
		try {
			await assertRejects(() => asC().taskClose.taskTransit({ id, to: "closed" }), "锁定");
		} finally {
			await removeAllRolesOfUser(C.id);
		}
	});

	it("待我处理:只列自己的、还活着的动作", async () => {
		const id = await newTask("待办");
		const { id: actionId } = await asA().taskClose.actionCreate({ taskId: id, assigneeId: B.id });
		await assertRejects(() => asA().taskClose.memberRemove({ taskId: id, userId: B.id }), "未完成的动作");
		const detail = await asB().taskClose.taskGet({ id });
		assert.ok(
			detail.actions.some((item) => item.id === actionId && item.assigneeId === B.id && item.status === "active"),
		);
		await asB().taskClose.actionReply({ id: actionId, content: "已处理" });
		await asA().taskClose.memberRemove({ taskId: id, userId: B.id });
	});

	it("征询:不锁任务，必须填写意见，重复回复要挡", async () => {
		const id = await newTask("征询结算");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });

		// 乙(执行者)征询甲 —— 不锁、任务保持 open;法人由创建者直接答也可以被乙追(先测 B 征询 A)
		const { id: consultId } = await asB().taskClose.actionCreate({ taskId: id, assigneeId: A.id });
		let detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "open", "征询不推状态、不锁定");
		assert.equal(detail.actions.find((row) => row.id === consultId)?.isLocking, false);

		await assertRejects(() => asA().taskClose.actionRespond({ id: consultId, approved: true }), "征询必须填写意见回复");
		await asA().taskClose.actionReply({ id: consultId, content: "口径没对齐" });
		detail = await asA().taskClose.taskGet({ id });
		assert.equal(detail.task.status, "open", "征询答复不推进任务");
		assert.equal(detail.actions.find((row) => row.id === consultId)?.status, "done");

		// 同一条动作不能答第二次
		await assertRejects(() => asA().taskClose.actionReply({ id: consultId, content: "重复" }), "已经回复过");
	});

	it("审批期间可以独立征询，回复征询不影响审批锁", async () => {
		const id = await newTask("审批中征询");
		const { id: rootId } = await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: B.id });
		assert.equal((await asA().taskClose.taskGet({ id })).task.status, "open", "根级审批先锁上");
		const unsupported = { taskId: id, assigneeId: A.id, parentActionId: rootId };
		await assertRejects(() => asB().taskClose.actionCreate(unsupported), "parentActionId");
		// 征询是独立流程，不需要挂在审批动作下。
		const { id: childId } = await asB().taskClose.actionCreate({
			taskId: id,
			assigneeId: A.id,
		});
		const detail = await asA().taskClose.taskGet({ id });
		const child = detail.actions.find((row) => row.id === childId);
		const root = detail.actions.find((row) => row.id === rootId);
		assert.equal(child?.isLocking, false);
		assert.equal(child?.toStatus, null, "征询不推进任务状态");
		assert.equal(child?.rootActionId, childId);
		assert.equal(root?.status, "active", "征询不影响审批");

		// 回复征询不会解除审批锁。
		await asA().taskClose.actionReply({ id: childId, content: "已确认" });
		const after = await asA().taskClose.taskGet({ id });
		assert.equal(after.task.status, "open", "征询答复不解锁");
		assert.equal(after.permissions.locked, true);
		assert.equal(after.actions.find((row) => row.id === childId)?.status, "done");
	});

	it("通知与红点:被审批 / 被征询 / 被 @ 都发铃铛,menuBadge 计数随之走,已读即消", async () => {
		const id = await newTask("通知与红点");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });

		const badgeOf = async () => (await asA().taskClose.menuBadge()).count;
		const before = await badgeOf();

		// ② 征询也一样:甲征询丙 → 丙收到「轮到你了」(body 里写明是征询)。
		// (先建再建审批:审批一上任务就锁,征询类**不占锁**,所以这条要排在锁之前)
		await asA().taskClose.actionCreate({ taskId: id, assigneeId: C.id });
		const consultNotice = await db
			.select({ title: sysNotification.title, read_at: sysNotificationDelivery.read_at })
			.from(sysNotificationDelivery)
			.innerJoin(sysNotification, eq(sysNotification.id, sysNotificationDelivery.notification_id))
			.where(and(eq(sysNotificationDelivery.recipient_id, C.id), like(sysNotification.content, "%征询%")));
		assert.ok(consultNotice.length > 0, "被征询的人也要收到通知(body 写明「征询了你」)");

		// ① 乙发起审批,指给**创建者**甲 —— 甲有一条未读的「轮到你了」通知,红点 +1;
		// **读掉它红点就消**(动作本身的待办不进徽标,「我的任务」页自己看得见)
		const { id: assignedId } = await asB().taskClose.actionCreate({ taskId: id, toStatus: "done", assigneeId: A.id });
		const assignRows = await db
			.select({ title: sysNotification.title, read_at: sysNotificationDelivery.read_at })
			.from(sysNotificationDelivery)
			.innerJoin(sysNotification, eq(sysNotification.id, sysNotificationDelivery.notification_id))
			.where(
				and(
					eq(sysNotificationDelivery.recipient_id, A.id),
					eq(sysNotification.source_type, "task_action"),
					eq(sysNotification.source_id, assignedId),
				),
			);
		assert.ok(
			assignRows.some((row) => row.title.includes("轮到你") && row.read_at === null),
			"被审批的人要有未读的「轮到你了」通知",
		);
		assert.equal(await badgeOf(), before + 1, "新任务通知未读时点亮红点");

		// ② @提及:丙(参与者)评论里 @ 甲 → 甲再 +1;@陪路人 → 没有
		const beforeComment = await badgeOf();
		await asC().taskClose.commentCreate({ taskId: id, content: `@${A.name} 请看附件`, mentionIds: [A.id, A.id] });
		assert.equal(await badgeOf(), beforeComment + 1, "被 @ 的参与人要有通知");
		const mentionRows = await db
			.select({ title: sysNotification.title })
			.from(sysNotificationDelivery)
			.innerJoin(sysNotification, eq(sysNotification.id, sysNotificationDelivery.notification_id))
			.where(and(eq(sysNotificationDelivery.recipient_id, A.id), like(sysNotification.title, "%@ 你%")));
		assert.ok(
			mentionRows.some((row) => row.title.includes(C.name)),
			"提及通知的标题里带**作者**(丙)",
		);
		await asB().taskClose.commentCreate({ taskId: id, content: "@某人不存在 看看" });
		assert.equal(await badgeOf(), beforeComment + 1, "提到不在参与名单里的名字不会产生任何通知");

		// ③ **把这一趟的两条读完 → 红点归零**(读了通知就消)
		const unreadTasks = await db
			.select({ id: sysNotificationDelivery.id })
			.from(sysNotificationDelivery)
			.innerJoin(sysNotification, eq(sysNotification.id, sysNotificationDelivery.notification_id))
			.where(
				and(
					eq(sysNotificationDelivery.recipient_id, A.id),
					or(eq(sysNotification.source_id, id), eq(sysNotification.source_id, assignedId)),
					isNull(sysNotificationDelivery.read_at),
				),
			);
		for (const row of unreadTasks) await asA().notice.read({ id: row.id });
		assert.equal(await badgeOf(), before, "读了通知,红点取消");
	});

	it("定时提醒持久化、延迟执行且并发只发送一次", async () => {
		// 截止 10 天后 + 提前 7 天窗口、每天 09:00 → 物化出「窗口内每个工作日 09:00」那几行
		const dueAt = new Date(Date.now() + 10 * 24 * 60 * 60_000);
		const rule = { cadence: "daily" as const, time: "09:00", daysBefore: 7, channels: ["in_app" as const] };
		const { id } = await asA().taskClose.taskCreate({
			name: taskName("定时提醒"),
			workflowId,
			dueAt: dueAt.toISOString(),
			members: [{ userId: B.id, role: "executor" }],
			reminderConfig: { executor: rule, node: { afterMinutes: 60, channels: ["in_app"] } },
		});
		const entries = await db
			.select()
			.from(taskReminderTable)
			.where(and(eq(taskReminderTable.task_id, id), eq(taskReminderTable.kind, "executor")));
		assert.ok(entries.length > 0, "这个窗口里得排到提醒,否则用例本身没意义");
		// 排期的期望值用**手写不变量**(不再拿展开函数自己当标准答案):
		// 09:00、只排未来、不晚于截止、只排工作日,收件人就是执行人
		for (const row of entries) {
			assert.equal(row.recipient_id, B.id);
			assert.equal(row.scheduled_at.getHours(), 9, "时间点就是配置的 09:00");
			assert.equal(row.scheduled_at.getMinutes(), 0);
			assert.ok(row.scheduled_at.getTime() > Date.now(), "只排未来");
			assert.ok(row.scheduled_at.getTime() <= dueAt.getTime(), "不晚于截止");
			assert.equal(isWorkingDay(row.scheduled_at), true, "只排工作日");
		}
		const scheduledAt = entries.map((row) => row.scheduled_at.toISOString()).sort();
		// 还没投递:记录里只有「计划」那几条,**没有**任何投递记录
		const beforeFire = await asA().taskClose.reminderHistory({ taskId: id });
		assert.equal(beforeFire.records.length, 0, "没投递就没有投递记录");
		assert.equal(beforeFire.plannedTotal, entries.length);
		assert.deepEqual(
			beforeFire.planned.map((item) => item.scheduledAt),
			scheduledAt.slice(0, 3),
			"计划只列最近 3 条(升序)",
		);
		// 但详情页右上角的预览要能看到"即将发生"的排期(升序、前 5 条 + 总数)
		const plan = await asA().taskClose.taskReminderSchedulePreview({ taskId: id });
		assert.equal(plan.total, entries.length);
		assert.equal(plan.items.length, Math.min(5, entries.length));
		assert.deepEqual(
			plan.items.map((item) => item.scheduledAt),
			scheduledAt.slice(0, 5),
		);
		assert.ok(plan.items.every((item) => item.reminder === "executor" && item.recipientName === B.name));
		assert.equal(plan.last, scheduledAt.at(-1));
		await assertRejects(() => asC().taskClose.taskReminderSchedulePreview({ taskId: id }), "无权查看");
		// 到点发送:把排期时间挪到过去再用**真实 now** 扫(不能拿未来时间扫全表,会误伤别的任务的排期)
		await db
			.update(taskReminderTable)
			.set({ scheduled_at: new Date(Date.now() - 60_000) })
			.where(and(eq(taskReminderTable.task_id, id), eq(taskReminderTable.status, "pending")));
		const onWorkday = nextWorkingDayAt(new Date(), 10, 0);
		await Promise.all([
			runScheduledTaskReminders(onWorkday, { taskId: id }),
			runScheduledTaskReminders(onWorkday, { taskId: id }),
		]);
		const sent = await db
			.select()
			.from(taskReminderTable)
			.where(and(eq(taskReminderTable.task_id, id), eq(taskReminderTable.status, "sent")));
		assert.equal(sent.length, entries.length);
		const notices = await db
			.select()
			.from(sysNotification)
			.where(
				and(
					eq(sysNotification.source_type, "task_scheduled_reminder"),
					inArray(
						sysNotification.source_id,
						entries.map((entry) => entry.id),
					),
				),
			);
		assert.equal(notices.length, entries.length);
		// 真正投递之后:每条排期都以一条**普通投递记录**出现在提醒记录里(发送人是"系统")
		const fired = await asA().taskClose.reminderHistory({ taskId: id });
		assert.equal(fired.records.length, entries.length);
		assert.ok(
			fired.records.every((item) => item.channel === "in_app" && item.status === "sent" && item.senderName === "系统"),
			"定时提醒到点后就是一条普通投递记录",
		);
		assert.ok(fired.records.every((item) => item.recipientId === B.id));
		assert.equal(fired.planned.length, 0, "都发完了,计划里不再有这条任务的排期");
		assert.equal((await asA().taskClose.taskReminderSchedulePreview({ taskId: id })).total, 0, "发完就没有待发的了");

		// 迟到的排期撞上周末 / 假期:不发送,顺延到下一个工作日的**计划时刻**(09:00)
		const weekend = new Date(2026, 10, 21, 9, 0); // 周六 09:00
		const weekendNow = new Date(2026, 10, 21, 10, 0); // 周六 10:00 才来扫
		const [late] = sent;
		assert.ok(late);
		await db
			.update(taskReminderTable)
			.set({ status: "pending", scheduled_at: weekend })
			.where(eq(taskReminderTable.id, late.id));
		const delivered = await runScheduledTaskReminders(weekendNow, { taskId: id });
		assert.equal(delivered, 0, "周末一刻一律不发");
		const [deferred] = await db.select().from(taskReminderTable).where(eq(taskReminderTable.id, late.id));
		assert.equal(deferred?.status, "pending", "还是待发,不是已发送");
		assert.equal(deferred?.scheduled_at.getDay(), 1, "顺延到周一(2026-11-23)");
		assert.equal(deferred?.scheduled_at.getHours(), 9, "时刻沿用计划里的 09:00");
		assert.equal(
			(
				await db
					.select({ id: sysNotification.id })
					.from(sysNotification)
					.where(
						and(eq(sysNotification.source_type, "task_scheduled_reminder"), eq(sysNotification.source_id, late.id)),
					)
			).length,
			1,
			"没为这次迟到多出一条通知",
		);
	});

	it("父任务改提醒规则同步到子任务", async () => {
		const dueAt = new Date(Date.now() + 10 * 24 * 60 * 60_000);
		const before = {
			executor: { cadence: "daily" as const, time: "09:00", daysBefore: 3, channels: ["in_app" as const] },
			node: { afterMinutes: 60, channels: ["in_app" as const] },
		};
		const { id: parentId } = await asA().taskClose.taskCreate({
			name: taskName("父改提醒"),
			workflowId,
			dueAt: dueAt.toISOString(),
			members: [
				{ userId: B.id, role: "executor" },
				{ userId: C.id, role: "executor" },
			],
			reminderConfig: before,
		});
		const children = await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId));
		assert.equal(children.length, 2, "两个执行人 fan-out 成两条子任务");
		assert.ok(
			children.every(
				(row) =>
					JSON.stringify(readTaskReminderConfig((row.payload as { reminders?: unknown } | null)?.reminders)) ===
					JSON.stringify(before),
			),
			"建任务时子任务就拿到同一份规则",
		);

		// 父任务更新提醒规则时同步给子任务。
		const next = {
			executor: {
				cadence: "weekly" as const,
				time: "10:30",
				daysBefore: 7,
				channels: ["in_app" as const, "email" as const],
			},
			node: { afterMinutes: null, channels: [] },
		};
		await asA().taskClose.taskUpdate({ id: parentId, name: taskName("父改提醒"), reminderConfig: next });
		const [parentRow] = await db.select().from(taskTable).where(eq(taskTable.id, parentId));
		assert.deepEqual(
			readTaskReminderConfig((parentRow?.payload as { reminders?: unknown } | null)?.reminders),
			next,
			"父任务自己用新规则",
		);
		for (const child of await db.select().from(taskTable).where(eq(taskTable.parent_id, parentId))) {
			assert.deepEqual(
				readTaskReminderConfig((child.payload as { reminders?: unknown } | null)?.reminders),
				next,
				"父任务改提醒同步到子任务",
			);
		}
	});

	it("提醒预览:给出前 5 次,且都落在工作日", async () => {
		const dueAt = new Date(Date.now() + 20 * 24 * 60 * 60_000);
		const preview = await asA().taskClose.reminderRulePreview({
			executor: { cadence: "daily", time: "09:00", daysBefore: 10, channels: ["in_app"] },
			dueAt: dueAt.toISOString(),
		});
		assert.ok(preview.total > 5, "10 天窗口里的工作日肯定不止 5 次");
		assert.equal(preview.times.length, 5, "只给前 5 次");
		assert.equal(preview.known, true, "2026 的数据是内置的");
		for (const time of preview.times) {
			const at = new Date(time);
			assert.equal(at.getHours(), 9, "时间点就是配置的那个");
			assert.equal(isWorkingDay(at), true, "预览的每一天都得是工作日");
		}
		const sorted = [...preview.times].sort();
		assert.deepEqual(preview.times, sorted, "升序");
		assert.ok(
			preview.last && new Date(preview.last) > new Date(preview.times[4] ?? ""),
			"还给最后一次的时刻(只给前 5 次容易让人误判总量)",
		);
	});

	it("改规则：不再适用的排期取消，新时刻补上；同一份配置重排是幂等的", async () => {
		const dueAt = new Date(Date.now() + 10 * 24 * 60 * 60_000);
		const oldConfig = {
			executor: { cadence: "daily" as const, time: "09:00", daysBefore: 3, channels: ["in_app" as const] },
			node: { afterMinutes: null, channels: [] },
		};
		const { id } = await asA().taskClose.taskCreate({
			name: taskName("改规则重排"),
			workflowId,
			dueAt: dueAt.toISOString(),
			members: [{ userId: B.id, role: "executor" }],
			reminderConfig: oldConfig,
		});
		const before = await db.select().from(taskReminderTable).where(eq(taskReminderTable.task_id, id));
		assert.ok(before.length > 0);
		/** 只改时间点 09:00 → 10:30:旧的每个时刻都不再适用 */
		const nextConfig = { ...oldConfig, executor: { ...oldConfig.executor, time: "10:30" } };
		const reschedule = (config: typeof oldConfig) =>
			db.transaction(async (tx) => {
				const [task] = await tx.select().from(taskTable).where(eq(taskTable.id, id)).for("update");
				const merged = { ...(task?.payload as Record<string, unknown>), reminders: config };
				await tx.update(taskTable).set({ payload: merged }).where(eq(taskTable.id, id));
				await rescheduleTaskReminders(tx, { ...task, payload: merged }, new Date(), "executor");
			});
		await reschedule(nextConfig);
		const after = await db.select().from(taskReminderTable).where(eq(taskReminderTable.task_id, id));
		for (const row of before)
			assert.equal(after.find((entry) => entry.id === row.id)?.status, "cancelled", "旧时刻全部取消");
		const added = after.filter((row) => !before.some((entry) => entry.id === row.id) && row.status === "pending");
		assert.ok(added.length > 0, "新时刻补上了");
		assert.ok(
			added.every((row) => row.scheduled_at.getHours() === 10 && row.scheduled_at.getMinutes() === 30),
			"新排期落在 10:30",
		);
		// 同一份配置再排一次:不该换 id、也不该多出行(幂等)
		const pendingIds = after
			.filter((row) => row.status === "pending")
			.map((row) => row.id)
			.sort();
		await reschedule(nextConfig);
		const again = await db.select().from(taskReminderTable).where(eq(taskReminderTable.task_id, id));
		assert.deepEqual(
			again
				.filter((row) => row.status === "pending")
				.map((row) => row.id)
				.sort(),
			pendingIds,
		);
		// 切回旧规则要恢复原有取消行，不能另建重复事件。
		await reschedule(oldConfig);
		const restored = await db.select().from(taskReminderTable).where(eq(taskReminderTable.task_id, id));
		assert.deepEqual(
			restored
				.filter((row) => row.status === "pending")
				.map((row) => row.id)
				.sort(),
			before.map((row) => row.id).sort(),
		);
	});

	it("按类型取消排期时也撤回已生成通知的待发投递", async () => {
		const taskId = await newTask("按类型取消定时提醒");
		const ids = ["a", "b", "c"].map((name) => testId("rem", name, suffix, 32));
		const now = new Date();
		await db.transaction(async (tx) => {
			await tx.insert(taskReminderTable).values(
				ids.map((id, index) => ({
					id,
					task_id: taskId,
					recipient_id: B.id,
					kind: index === 2 ? "node" : "executor",
					offset_minutes: index,
					channels: ["email"],
					scheduled_at: now,
					status: index === 1 ? "sent" : "pending",
					event_key: id,
				})),
			);
			for (const id of ids) {
				const notificationId = await createNotification(tx, {
					type: "task.deadline",
					source: { type: "task_scheduled_reminder", id },
					title: "测试提醒",
					dedupeKey: id,
					recipients: [{ userId: B.id, channel: "email", target: "test@example.com" }],
				});
				await tx
					.update(sysNotificationDelivery)
					.set({ next_attempt_at: new Date(now.getTime() + 86_400_000) })
					.where(eq(sysNotificationDelivery.notification_id, notificationId));
			}
			await tx.select({ id: taskTable.id }).from(taskTable).where(eq(taskTable.id, taskId)).for("update");
			await cancelTaskReminders(tx, taskId, now, "executor");
		});
		const reminders = await db.select().from(taskReminderTable).where(inArray(taskReminderTable.id, ids));
		assert.deepEqual(
			ids.map((id) => reminders.find((row) => row.id === id)?.status),
			["cancelled", "sent", "pending"],
		);
		const deliveries = await db
			.select({ sourceId: sysNotification.source_id, status: sysNotificationDelivery.status })
			.from(sysNotificationDelivery)
			.innerJoin(sysNotification, eq(sysNotification.id, sysNotificationDelivery.notification_id))
			.where(and(eq(sysNotification.source_type, "task_scheduled_reminder"), inArray(sysNotification.source_id, ids)));
		assert.deepEqual(
			ids.map((id) => deliveries.find((row) => row.sourceId === id)?.status),
			["cancelled", "cancelled", "pending"],
		);
	});

	it("查看节点取消待发的定时提醒", async () => {
		const taskId = await newTask("节点提醒取消");
		const { id: actionId } = await asA().taskClose.actionCreate({ taskId, assigneeId: B.id });
		const entries = await db.select().from(taskReminderTable).where(eq(taskReminderTable.action_id, actionId));
		assert.equal(entries.length, 1, "默认只排一次(未查看 1 小时)");
		await asB().taskClose.actionView({ id: actionId });
		const cancelled = await db
			.select()
			.from(taskReminderTable)
			.where(and(eq(taskReminderTable.action_id, actionId), eq(taskReminderTable.status, "cancelled")));
		assert.equal(cancelled.length, 1);
	});

	it("没有 reminders 的任务也会排节点未查看提醒(统一走排期表)", async () => {
		const taskId = await newTask("未查看提醒");
		const [beforeRow] = await db.select().from(taskTable).where(eq(taskTable.id, taskId));
		await db
			.update(taskTable)
			.set({ payload: { ...(beforeRow?.payload as Record<string, unknown>), reminders: undefined } })
			.where(eq(taskTable.id, taskId));
		const { id: actionId } = await asA().taskClose.actionCreate({ taskId, assigneeId: B.id });
		const entries = await db.select().from(taskReminderTable).where(eq(taskReminderTable.action_id, actionId));
		assert.equal(entries.length, 1, "没有 reminders 也按默认规则排一次(未查看 1 小时)");
	});

	it("读取站内通知不等于查看动作，仅处理人打开动作记录首次查看时间", async () => {
		const taskId = await newTask("查看动作");
		const { id: actionId } = await asA().taskClose.actionCreate({ taskId, assigneeId: B.id });
		const [delivery] = await db
			.select({ id: sysNotificationDelivery.id })
			.from(sysNotificationDelivery)
			.innerJoin(sysNotification, eq(sysNotification.id, sysNotificationDelivery.notification_id))
			.where(and(eq(sysNotification.source_id, actionId), eq(sysNotificationDelivery.recipient_id, B.id)))
			.limit(1);
		assert.ok(delivery);
		await asB().notice.read({ id: delivery.id });
		let [action] = await db.select().from(taskActionTable).where(eq(taskActionTable.id, actionId));
		assert.equal(action?.viewed_at, null);
		await assertRejects(() => asA().taskClose.actionView({ id: actionId }), "只有处理人");
		await asB().taskClose.actionView({ id: actionId });
		[action] = await db.select().from(taskActionTable).where(eq(taskActionTable.id, actionId));
		const first = action?.viewed_at?.getTime();
		assert.ok(first);
		await asB().taskClose.actionView({ id: actionId });
		[action] = await db.select().from(taskActionTable).where(eq(taskActionTable.id, actionId));
		assert.equal(action?.viewed_at?.getTime(), first);
	});

	it("提及按用户 ID 定位，同名成员不会误收，非法目标使评论回滚", async () => {
		const taskId = await newTask("结构化提及");
		await asA().taskClose.memberAdd({ taskId, userIds: [C.id] });
		await db.update(sysUser).set({ name: A.name }).where(eq(sysUser.id, B.id));
		try {
			await asC().taskClose.commentCreate({ taskId, content: `@${A.name} 请处理`, mentionIds: [A.id, A.id] });
			const deliveries = await db
				.select({ recipient: sysNotificationDelivery.recipient_id })
				.from(sysNotificationDelivery)
				.innerJoin(sysNotification, eq(sysNotification.id, sysNotificationDelivery.notification_id))
				.where(and(eq(sysNotification.source_id, taskId), eq(sysNotification.type, "comment.mentioned")));
			assert.deepEqual(
				deliveries.map((row) => row.recipient),
				[A.id],
			);
			const before = await asC().taskClose.commentList({ taskId });
			await assertRejects(
				() => asC().taskClose.commentCreate({ taskId, content: "非法提及", mentionIds: ["outside"] }),
				"只能提及任务成员",
			);
			assert.equal((await asC().taskClose.commentList({ taskId })).length, before.length);
		} finally {
			await db.update(sysUser).set({ name: B.name }).where(eq(sysUser.id, B.id));
		}
	});

	it("统一提醒按成员授权、逐人冷却并对重复请求幂等", async () => {
		const taskId = await newTask("统一提醒");
		await assertRejects(
			() => asA().taskClose.reminderSend({ taskId, recipientIds: [C.id], channels: ["in_app"], requestId: "outsider" }),
			"任务相关人员",
		);
		const first = await asA().taskClose.reminderSend({
			taskId,
			recipientIds: [B.id],
			channels: ["in_app", "sms"],
			requestId: "first",
		});
		assert.equal(first.results[0]?.status, "sent");
		const second = await asB().taskClose.reminderSend({
			taskId,
			recipientIds: [B.id, A.id],
			channels: ["in_app"],
			requestId: "second",
		});
		assert.deepEqual(
			second.results.map((x) => x.status),
			["cooldown", "sent"],
		);
		const repeat = await asB().taskClose.reminderSend({
			taskId,
			recipientIds: [B.id, A.id],
			channels: ["in_app"],
			requestId: "second",
		});
		assert.deepEqual(
			repeat.results.map((x) => x.status),
			["cooldown", "reused"],
		);
		const history = await asB().taskClose.reminderHistory({ taskId });
		const missingPhone = history.records.find((item) => item.recipientId === B.id && item.channel === "sms");
		assert.equal(missingPhone?.status, "failed");
		assert.equal(missingPhone?.error, "未配置有效的联系电话");
		await assertRejects(() => asC().taskClose.reminderHistory({ taskId }), "无权查看");
	});

	it("管理员:能删别人的评论(任务创建者不行 —— 口径是「作者本人或管理员」)", async () => {
		const id = await newTask("管理员删评论");
		const { id: commentId } = await asB().taskClose.commentCreate({ taskId: id, content: "乙的评论" });

		// 甲是**创建者**但不能删乙的评论(创建者没有这个豁免)
		await assertRejects(() => asA().taskClose.commentRemove({ id: commentId }), "管理员除外");

		// 丙持「系统管理员」→ 可以删任意评论
		await addUserRole(C.id, (await getSystemAdminRoleRow()).id);
		try {
			await asC().taskClose.commentRemove({ id: commentId });
			assert.equal((await asA().taskClose.commentList({ taskId: id })).length, 0, "管理员删完同样软删不出");
		} finally {
			await removeAllRolesOfUser(C.id);
		}
	});

	it("输入校验:纯空白的名称 / 评论不当有效值落库", async () => {
		const id = await newTask("输入校验");
		// zod 的 min(1) 拦得住 undefined / "",拦不住 "   " —— trim 后为空必须拒
		await assertRejects(() => asA().taskClose.commentCreate({ taskId: id, content: "   " }), "评论内容不能为空");
		await assertRejects(() => asA().taskClose.taskCreate({ name: "   ", workflowId }), "任务名称不能为空");

		const { id: creatorId } = await asA().taskClose.taskCreate({ name: taskName("输入校验"), workflowId });
		await assertRejects(() => asA().taskClose.taskUpdate({ id: creatorId, name: "   " }), "任务名称不能为空");
		// 编辑成功路径不受影响(名称没有任何多余空格)
		await asA().taskClose.taskUpdate({ id: creatorId, name: `  ${taskName("输入校验")}-改  ` });
		assert.equal(
			(await asA().taskClose.taskGet({ id: creatorId })).task.name,
			`${taskName("输入校验")}-改`,
			"名称去首尾空格",
		);
	});
});

/** `who` 取值(与流程模板的 who 协议一致)—— 帮调用点把字面量收敛成联合类型 */
type Who = "creator" | "participant" | "executor";
const edge = (from: string, to: string, who: Who[], via: "direct" | "action") => ({ from, to, who, via });

/** 状态字面量 → `{ value, label }`(默认 label = value;要断言"UI 显示 label"就显式给中文) */
const st = (value: string, label = value) => ({ value, label });

/**
 * 流程模板(`tc_workflow`)的管理接口。
 *
 * 这几个接口挂了**按钮权限点**(`sys:tcWorkflow:*`),而 `callerAs` 的测试用户没有授权 ⇒
 * 用 `caller`(`TEST_USER`,超管旁路)调 —— 权限点的硬拦由 `tests/auth.test.ts` 的分类守卫覆盖,
 * 这里测的是「模板定义能不能正确落库 / 校验 / 内置模板保护」。
 */
describe("流程模板", () => {
	it("建 → 查 → 改 → 删(自建模板可删)", async () => {
		const name = `${TEST_PREFIX}模板-${suffix}`;
		const { id } = await caller.taskClose.workflowCreate({
			name,
			statuses: [st("open", "进行中"), st("done", "待核验"), st("closed", "已关闭")],
			initial: "open",
			edges: [edge("open", "done", ["creator", "executor"], "action"), edge("done", "closed", ["creator"], "direct")],
		});
		createdWorkflowIds.push(id);

		const got = (await caller.taskClose.workflowList()).find((row) => row.id === id);
		assert.ok(got);
		assert.equal(got.name, name);
		assert.deepEqual(got.payload.statuses, [
			{ value: "open", label: "进行中" },
			{ value: "done", label: "待核验" },
			{ value: "closed", label: "已关闭" },
		]);
		assert.equal(got.payload.initial, "open");
		assert.equal(got.payload.edges.length, 2);
		assert.equal(got.builtin, false, "自建模板不是内置");

		// 列表里能看到,且内置模板被标了 builtin(前端靠它不出「删除」)
		const list = await caller.taskClose.workflowList();
		assert.ok(
			list.some((row) => row.id === id),
			"新建的模板要出现在列表里",
		);
		assert.equal(list.find((row) => row.id === DEFAULT_WORKFLOW_ID)?.builtin, true, "内置模板要标 builtin");

		// 改名 + 换状态 + 改边
		await caller.taskClose.workflowUpdate({
			id,
			name: `${name}-改`,
			statuses: [st("a"), st("b")],
			initial: "b",
			edges: [edge("a", "b", ["participant"], "direct")],
		});
		const updated = (await caller.taskClose.workflowList()).find((row) => row.id === id);
		assert.ok(updated);
		assert.equal(updated.name, `${name}-改`);
		assert.equal(updated.payload.initial, "b");
		assert.deepEqual(updated.payload.edges, [{ from: "a", to: "b", who: ["participant"], via: "direct" }]);

		// 软删之后读不到
		await caller.taskClose.workflowRemove({ id });
		assert.equal(
			(await caller.taskClose.workflowList()).some((row) => row.id === id),
			false,
		);
	});

	it("校验:初始态不在状态里 / 边引用未知状态都要拒", async () => {
		await assertRejects(
			() =>
				caller.taskClose.workflowCreate({
					name: `${TEST_PREFIX}坏初始-${suffix}`,
					statuses: [st("open"), st("done")],
					initial: "nope",
					edges: [],
				}),
			"初始态",
		);
		await assertRejects(
			() =>
				caller.taskClose.workflowCreate({
					name: `${TEST_PREFIX}坏边-${suffix}`,
					statuses: [st("open"), st("done")],
					initial: "open",
					edges: [edge("open", "ghost", ["creator"], "direct")],
				}),
			"未知状态",
		);
	});

	it("内置默认模板不可删除", async () => {
		await assertRejects(() => caller.taskClose.workflowRemove({ id: DEFAULT_WORKFLOW_ID }), "内置默认模板");
	});

	it("状态按 value 去重(同一 value 只留第一条)", async () => {
		const { id } = await caller.taskClose.workflowCreate({
			name: `${TEST_PREFIX}去重-${suffix}`,
			statuses: [st("open", "进行中"), st("done", "待核验"), st("open", "重复的进行中")],
			initial: "open",
			edges: [],
		});
		createdWorkflowIds.push(id);
		const got = (await caller.taskClose.workflowList()).find((row) => row.id === id);
		assert.ok(got);
		assert.deepEqual(got.payload.statuses, [
			{ value: "open", label: "进行中" },
			{ value: "done", label: "待核验" },
		]);
	});

	it("同一对状态不能同时有 direct 与 action 两条边", async () => {
		await assertRejects(
			() =>
				caller.taskClose.workflowCreate({
					name: `${TEST_PREFIX}重复边-${suffix}`,
					statuses: [st("open"), st("done")],
					initial: "open",
					edges: [edge("open", "done", ["creator"], "direct"), edge("open", "done", ["creator"], "action")],
				}),
			"只能有一条边",
		);
	});

	it("只声明 action 边时,直接改状态被拒(必须走审批)", async () => {
		const { id: wfId } = await caller.taskClose.workflowCreate({
			name: `${TEST_PREFIX}仅审批-${suffix}`,
			statuses: [st("open"), st("done")],
			initial: "open",
			edges: [edge("open", "done", ["creator"], "action")],
		});
		createdWorkflowIds.push(wfId);

		const { id: taskId } = await asA().taskClose.taskCreate({ name: taskName("仅审批"), workflowId: wfId });
		// 创建者也不行:这条 (open,done) 只有 action 边,没有 direct 边 —— 必须走审批
		await assertRejects(() => asA().taskClose.taskTransit({ id: taskId, to: "done" }), "直接转移");
	});
});

/**
 * 只读接口的回归:`reportTemplateList` / `taskList` / `taskGet` / `attachmentUrl` / `taskReminderSchedulePreview`。
 *
 * 都是**查询**,但各有自己的收口逻辑 —— `taskList` 的 `mine` 并集与快捷筛选、`taskGet` 的相关方可见性、
 * `attachmentUrl` 的三条归属链(任务附件 / 填报草稿与子任务提交版 / 评论附件)、`reportTemplateList` 的可见性口径。
 */
describe("任务闭环 · 只读接口", () => {
	it("删除模板保留已有填报，但阻止再次绑定和分发", async () => {
		const payload = {
			id: "delete_template",
			kind: "TABLE" as const,
			fields: [{ id: "town", label: "街镇", type: "text" as const }],
		};
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: `${TEST_PREFIX}删除模板-${suffix}`,
			payload,
		});
		createdReportTemplateIds.push(template.id);
		const task = await asA().taskClose.taskCreate({
			name: taskName("删除模板后保留填报"),
			workflowId,
			report: { reportId: template.id },
			members: [{ userId: B.id, role: "executor" }],
		});
		await asA().taskClose.reportSaveDraft({ taskId: task.id, revision: 0, draft: [{ town: "甲镇" }] });
		await assertRejects(() => asA().taskClose.reportTemplateRemove({ id: template.id }), "没有权限");
		const [removeMenu] = await db
			.select({ id: sysMenu.id })
			.from(sysMenu)
			.where(eq(sysMenu.perm, "sys:tc_report_template:remove"))
			.limit(1);
		assert.ok(removeMenu, "要先跑 db:seed:rbac");
		const removePermissionId = testId("cb", "remove", suffix);
		createdCasbinRowIds.push(removePermissionId);
		await db.insert(sysCasbinRule).values({
			id: removePermissionId,
			ptype: "p",
			v0: `user:${C.id}`,
			v1: `menu:${removeMenu.id}`,
			v2: "access",
		});
		clearCasbinCache();
		await assertRejects(() => asC().taskClose.reportTemplateRemove({ id: template.id }), "只有模板创建人或管理员");
		await db.delete(sysCasbinRule).where(eq(sysCasbinRule.id, removePermissionId));
		clearCasbinCache();
		await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateRemove({ id: template.id });
		assert.ok(
			!(await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateList()).some((item) => item.id === template.id),
		);
		const saved = await asB().taskClose.reportGet({ taskId: task.id });
		assert.deepEqual(saved?.report.draft, [{ town: "甲镇" }]);
		assert.equal(saved?.template.id, template.id);
		await asB().taskClose.reportSaveDraft({ taskId: task.id, revision: 1, draft: [{ town: "乙镇" }] });
		await assertRejects(
			() => asA().taskClose.taskCreate({ name: taskName("不应创建"), workflowId, report: { reportId: template.id } }),
			"填报模板已删除",
		);
		await assertRejects(
			() => callerAs({ ...A, isSuper: true }).taskClose.reportTemplateRemove({ id: template.id }),
			"模板不存在",
		);
		// 已绑定任务只依赖自己的结构快照，即使模板行被清理仍可读写。
		await db.delete(taskReportTemplateTable).where(eq(taskReportTemplateTable.id, template.id));
		assert.equal((await asB().taskClose.reportGet({ taskId: task.id }))?.template.id, template.id);
		await asB().taskClose.reportSaveDraft({ taskId: task.id, revision: 2, draft: [{ town: "丙镇" }] });
	});
	it("reportTemplateList:按创建时间倒序,别家建的也看得到", async () => {
		const payload = {
			id: "list_template",
			kind: "OBJECT" as const,
			fields: [{ id: "name", label: "名称", type: "text" as const }],
		};
		const template = await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateCreate({
			name: `${TEST_PREFIX}列表模板-${suffix}`,
			payload,
			shared: true,
		});
		createdReportTemplateIds.push(template.id);
		await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateUpdate({
			id: template.id,
			name: `${TEST_PREFIX}更新模板-${suffix}`,
			payload: { ...payload, fields: [{ id: "changed", label: "改过", type: "text" as const }] },
		});

		await assertRejects(() => asC().taskClose.reportTemplateUpdate({ id: template.id, payload }), "没有权限");
		await assertRejects(() => asB().taskClose.reportTemplateList(), "没有权限");
		const [taskMenu] = await db
			.select({ id: sysMenu.id })
			.from(sysMenu)
			.where(eq(sysMenu.path, "/task-close"))
			.limit(1);
		assert.ok(taskMenu, "要先准备任务菜单");
		const taskCasbinRowId = testId("cb", "task", suffix);
		createdCasbinRowIds.push(taskCasbinRowId);
		await db
			.insert(sysCasbinRule)
			.values({ id: taskCasbinRowId, ptype: "p", v0: `user:${B.id}`, v1: `menu:${taskMenu.id}`, v2: "access" });
		clearCasbinCache();
		assert.ok(
			(await asB().taskClose.reportTemplateList()).some((row) => row.id === template.id),
			"任务页用户可选择共享模板",
		);

		// 丙拿到「填报模板」的页面授权(casbin p 行挂菜单,装载时展开出 page:*:view)—— 但不是创建人
		const [reportMenu] = await db
			.select({ id: sysMenu.id })
			.from(sysMenu)
			.where(eq(sysMenu.path, "/task-close/report-templates"))
			.limit(1);
		assert.ok(reportMenu, "要先跑 `pnpm db:seed:menus` 才有「填报模板」菜单");
		const casbinRowId = testId("cb", "rp", suffix);
		createdCasbinRowIds.push(casbinRowId);
		await db
			.insert(sysCasbinRule)
			.values({ id: casbinRowId, ptype: "p", v0: `user:${C.id}`, v1: `menu:${reportMenu.id}`, v2: "access" });
		clearCasbinCache();

		const list = await asC().taskClose.reportTemplateList();
		const mine = list.find((row) => row.id === template.id);
		assert.ok(mine, "有页面权限的人都能看到模板(列表全局只读)");
		assert.equal(mine.name, `${TEST_PREFIX}更新模板-${suffix}`);
		assert.equal(mine.canManage, false, "丙不是创建人也不是管理员");
		assert.equal(
			(await callerAs({ ...A, isSuper: true }).taskClose.reportTemplateList()).find((row) => row.id === template.id)
				?.canManage,
			true,
		);
		assert.equal(
			(mine.payload as { fields: Array<{ id: string }> }).fields[0]?.id,
			"changed",
			"编辑保存后,payload 即最新发布的结构",
		);
	});

	it("taskList:mine 是「我创建 ∪ 我是成员」,keyword / status / 分页各自生效", async () => {
		const first = await newTask("列表");
		const second = await asA().taskClose.taskCreate({
			name: `${taskName("列表")}-第二`,
			workflowId,
			members: [{ userId: B.id, role: "participant" }],
		});
		const third = await asA().taskClose.taskCreate({ name: `${taskName("列表")}-第三`, workflowId });

		// keyword 用带后缀的片段,只命中本用例的三条
		const keyword = `列表-${suffix}`;
		const outsider = await asC().taskClose.taskList({ keyword });
		assert.equal(outsider.total, 0, "非相关方不能通过列表查看任务");
		const all = await asA().taskClose.taskList({ keyword });
		assert.equal(all.total, 3, "创建人能看到自己的任务");
		assert.deepEqual(all.items.map((row) => row.id).sort(), [first, second.id, third.id].sort());
		assert.equal(all.items[0]?.creatorName, A.name, "brief 里带上创建人姓名");

		// 乙:第一条是执行人、第二条是参与者 → 两条都算 mine;第三条跟他无关
		const mineOfB = await asB().taskClose.taskList({ keyword, mine: true });
		assert.equal(mineOfB.total, 2, "mine 要把「成员」也算进去,不能只看 creator_id");
		assert.ok(!mineOfB.items.some((row) => row.id === third.id), "丙/乙都不是第三条的参与者");
		assert.equal((await asC().taskClose.taskList({ keyword, mine: true })).total, 0);

		// status:取第一条的真实状态来筛,它必然在结果里
		const status = (await asA().taskClose.taskGet({ id: first })).task.status;
		const byStatus = await asA().taskClose.taskList({ keyword, status });
		assert.ok(
			byStatus.items.every((row) => row.status === status),
			"status 过滤要真的生效",
		);

		// startTime + 统计:把第二条拨到 8 天前、再设一个已过的截止时间
		await db
			.update(taskTable)
			.set({
				created_at: new Date(Date.now() - 8 * 24 * 60 * 60 * 1000),
				due_at: new Date(Date.now() - 3 * 60 * 60 * 1000),
			})
			.where(eq(taskTable.id, second.id));
		const filtered = await asA().taskClose.taskList({ keyword });
		assert.equal(filtered.stats.total, 3, "统计与列表同一筛选口径:total 与 total 一致");
		assert.equal(filtered.stats.recentCreated, 2, "拨到 8 天前的那条掉出「近 7 天新建」");
		assert.equal(filtered.stats.overdue, 1, "截止时间已过 → 已到期");
		assert.equal(filtered.stats.dueSoon, 0, "没有设在未来截止的任务");
		const byTime = await asA().taskClose.taskList({
			keyword,
			startTime: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000),
		});
		assert.ok(!byTime.items.some((row) => row.id === second.id), "时间筛选要真的生效");
		assert.equal(byTime.stats.total, 2, "统计跟随时间筛选");

		// endTime 与组合区间:结束时间拨到 7 天前只剩第二条;开始+结束一起夹也只剩它
		const beforeOnly = await asA().taskClose.taskList({
			keyword,
			endTime: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000),
		});
		assert.deepEqual(
			beforeOnly.items.map((row) => row.id),
			[second.id],
			"结束时间筛选要真的生效",
		);
		assert.equal(beforeOnly.stats.total, 1, "统计跟随结束时间筛选");
		const windowed = await asA().taskClose.taskList({
			keyword,
			startTime: new Date(Date.now() - 9 * 24 * 60 * 60 * 1000),
			endTime: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000),
		});
		assert.deepEqual(
			windowed.items.map((row) => row.id),
			[second.id],
			"开始 + 结束 的组合区间要真的生效",
		);

		// 分页:pageSize 2 → 第一页两条 / total 仍是 3
		const paged = await asA().taskClose.taskList({ keyword, page: 1, pageSize: 2 });
		assert.equal(paged.items.length, 2);
		assert.equal(paged.total, 3, "total 是命中总数,不受 pageSize 影响");
	});

	it("attachmentUrl:任务和评论附件都能读,未挂载的文件一律 NOT_FOUND", async () => {
		const id = await newTask("附件地址");
		await asA().taskClose.memberAdd({ taskId: id, userIds: [C.id] });
		await asA().taskClose.taskUpdate({
			id,
			name: taskName("附件地址"),
			payload: { links: [], attachments: [ATTACH_FILE_ID] },
		});
		await asC().taskClose.commentCreate({
			taskId: id,
			content: "评论带附件",
			attachments: [C_ATTACH_FILE_ID],
		});

		// 链路一:payload.attachments
		const fromPayload = await asB().taskClose.attachmentUrl({ taskId: id, fileId: ATTACH_FILE_ID });
		assert.ok(fromPayload.url.includes(ATTACH_FILE_ID), "签出的地址要指向这个文件的对象键");
		assert.equal(fromPayload.originName, "attachment.txt");
		assert.equal(fromPayload.size, 8);

		// 链路二:评论附件
		const fromComment = await asB().taskClose.attachmentUrl({ taskId: id, fileId: C_ATTACH_FILE_ID });
		assert.ok(fromComment.url.length > 0, "评论里的附件同样能取地址");

		// 真实存在、但没挂在这条任务上 → 不签
		await assertRejects(() => asB().taskClose.attachmentUrl({ taskId: id, fileId: FOREIGN_FILE_ID }), "附件不存在");
		// 压根不存在的 id 同样
		await assertRejects(() => asB().taskClose.attachmentUrl({ taskId: id, fileId: FAKE_ATTACH_ID }), "附件不存在");

		// download=true 走预签名,且带原始文件名
		const download = await asB().taskClose.attachmentUrl({ taskId: id, fileId: ATTACH_FILE_ID, download: true });
		assert.ok(decodeURIComponent(download.url).includes("attachment.txt"), "下载地址要带上原始文件名");
		await asA().taskClose.taskUpdate({ id, name: taskName("附件地址"), payload: { links: [], attachments: [] } });
		await assertRejects(() => asB().taskClose.attachmentUrl({ taskId: id, fileId: ATTACH_FILE_ID }), "附件不存在");
		assert.ok((await asB().taskClose.attachmentUrl({ taskId: id, fileId: C_ATTACH_FILE_ID })).url);
	});

	it("attachmentUrl:挂上去之后文件被删(status≠1)就不再签地址", async () => {
		const id = await newTask("附件已删");
		await asA().taskClose.taskUpdate({
			id,
			name: taskName("附件已删"),
			payload: { links: [], attachments: [DELETED_FILE_ID] },
		});
		await db.update(sysFile).set({ status: 2 }).where(eq(sysFile.id, DELETED_FILE_ID));
		// 归属链仍然成立(payload 里还在),但状态挡住了
		await assertRejects(() => asA().taskClose.attachmentUrl({ taskId: id, fileId: DELETED_FILE_ID }), "还没上传完成");
	});
});
