-- 任务闭环 9 张表的最终基线;已有库执行时 no-op。

CREATE TABLE IF NOT EXISTS `tc_workflow` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键 UUID(nanoid)',
  `payload` json NOT NULL COMMENT '状态图定义(name / statuses / initial / edges)',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除);口径见 lib/soft-delete.ts',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='状态图模板(tc_close 模块:payload 装整套 statuses/initial/edges 定义;建任务时会快照一份到 tc_task.workflow 列)';

CREATE TABLE IF NOT EXISTS `tc_task` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键 UUID(nanoid)',
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '标题',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci COMMENT '任务说明',
  `flow_status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '工作流当前状态值,取值来自 payload.workflow.statuses(与 sys_*.status 的启停语义无关)',
  `creator_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '创建人;任务的固有属性,唯一恒定',
  `executor_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '唯一执行人;任务的固有属性,至多一个(由本列保证),null=未指派',
  `due_at` datetime DEFAULT NULL COMMENT '任务期限',
  `priority` tinyint DEFAULT NULL COMMENT '任务优先级:0=P0 / 1=P1 / 2=P2;null=未设置',
  `payload` json NOT NULL COMMENT '一列装四样:内容区(links/attachments)+ 状态图快照 workflow + 提醒规则 reminders + 填报绑定 report',
  `parent_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '→ tc_task.id(父任务;多执行人 + 填报模板建任务时 fan-out 产生)',
  `closed_at` datetime DEFAULT NULL COMMENT '进入模板终态的时间;重开时清空',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除);口径见 lib/soft-delete.ts',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  PRIMARY KEY (`id`),
  KEY `idx_task_status_created` (`flow_status`,`created_at`),
  KEY `idx_task_creator_status` (`creator_id`,`flow_status`),
  KEY `idx_task_parent` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务本体(payload 一列装四样:内容区 + 状态图快照 + 提醒规则 + 填报绑定;软删走 deleted_at)';

CREATE TABLE IF NOT EXISTS `tc_task_reminder` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键',
  `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务 ID',
  `action_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '节点动作 ID;执行人提醒为空',
  `recipient_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '提醒接收人 ID',
  `kind` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '提醒类型:executor 或 node',
  `offset_minutes` int NOT NULL COMMENT '距截止时间或节点激活时间的分钟数',
  `channels` json NOT NULL COMMENT '提醒渠道列表',
  `scheduled_at` datetime NOT NULL COMMENT '计划执行时间',
  `reminder_status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '提醒执行状态',
  `event_key` varchar(191) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '事件幂等键',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_reminder_event` (`event_key`),
  KEY `idx_task_reminder_due` (`reminder_status`,`scheduled_at`),
  KEY `idx_task_reminder_task` (`task_id`,`reminder_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务定时提醒记录(事件键去重;工作进程按计划时间投递)';

CREATE TABLE IF NOT EXISTS `tc_action` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键 (nanoid)',
  `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '所属任务',
  `root_action_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '根动作 ID;同一处理链中的动作共用',
  `parent_action_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '上级 action;根级为 NULL(只有根级能推进 tc_task.status,子 action 的 from/to 必须 NULL)',
  `is_locking` tinyint(1) NOT NULL COMMENT '是否锁任务状态(挂载期间任何人都不能直接 transit)',
  `from_status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '声明的转移起点;子 action 必须 NULL',
  `to_status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '结算后推进到的状态;子 action 必须 NULL',
  `sequence` int NOT NULL COMMENT '同 root_action_id 内顺序 1,2,3... 用于逐级审批',
  `creator_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '发起人',
  `assignee_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '处理人;多人处理时每人一条动作',
  `action_status` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'queued/active/approved/rejected/withdrawn/cancelled',
  `viewed_at` datetime DEFAULT NULL COMMENT '处理人首次查看时间',
  `activated_at` datetime DEFAULT NULL COMMENT '动作激活时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)',
  PRIMARY KEY (`id`),
  KEY `idx_action_task_root` (`task_id`,`root_action_id`,`sequence`),
  KEY `idx_action_assignee_status` (`assignee_id`,`action_status`),
  KEY `idx_action_parent` (`parent_action_id`),
  KEY `idx_action_unviewed` (`action_status`,`viewed_at`,`activated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='外挂动作,审批/征询/监督同一种模式(列结构+锁语义统一)';

CREATE TABLE IF NOT EXISTS `tc_member` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid,由代码生成)',
  `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '→ tc_task.id(不建外键;审计保留已删任务)',
  `user_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '→ sys_user.id(不建外键;审计保留已删用户)',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_member_unique` (`task_id`,`user_id`),
  KEY `idx_member_user` (`user_id`),
  KEY `idx_member_task` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务-参与人关系(参与者集合,一人一行;creator 与 executor 都不入此表)';

CREATE TABLE IF NOT EXISTS `tc_comment` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid)',
  `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '→ tc_task.id(不建外键)',
  `author_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '→ sys_user.id(评论作者,不建外键)',
  `content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '评论正文',
  `attachments` json DEFAULT NULL COMMENT 'JSON 数组,每项为 sys_file.id(varchar(32));字节在 MinIO,详见 sys_file 表',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删);服务层 list 过滤,author 或 creator 可删',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间(评论允许编辑)',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  PRIMARY KEY (`id`),
  KEY `idx_comment_task_created` (`task_id`,`created_at`),
  KEY `idx_comment_author` (`author_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务评论(全员可评论;content 文字 + attachments JSON 存 sys_file.id 数组,字节走 sys_file/MinIO)';

CREATE TABLE IF NOT EXISTS `tc_log` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid;与 sys_log.id 同口径)',
  `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '→ tc_task.id(不建外键:审计要留住已删任务)',
  `event` varchar(48) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '事件码(英文):task.create / task.update / task.remove / task.transit / action.create / action.respond / action.reply / comment.create / comment.remove / member.add / member.remove / member.transfer',
  `from_status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '本次事件**之前**的任务状态(value);事件没动状态就是 NULL',
  `to_status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '本次事件**之后**的任务状态(value);事件没动状态就是 NULL(「这次想去哪」在 detail.intendedTo)',
  `target_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '作用对象 id:tc_action.id / tc_comment.id / sys_user.id;task.* 事件为 NULL(类型由 event 决定,不存 target_type)',
  `actor_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '操作人 → sys_user.id',
  `actor_name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '操作人姓名**快照**(账号被删后历史仍读得懂;与 sys_log.operator_name 同口径)',
  `detail` json DEFAULT NULL COMMENT '事件专属补充 JSON(结构由 event 判别,见 src/lib/task/close-log.ts)',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '事件时刻(MySQL 为毫秒精度 datetime(3)——一个事务里可能写多行,秒精度会撞点;达梦侧建表用的是 datetime,精度到秒,读取时靠 id 兜底排序,见 doc/达梦支持.md)',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)',
  PRIMARY KEY (`id`),
  KEY `idx_log_task_created` (`task_id`,`created_at`),
  KEY `idx_log_task_event` (`task_id`,`event`,`created_at`),
  KEY `idx_log_actor` (`actor_id`,`created_at`),
  KEY `idx_log_target` (`target_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务闭环活动日志(只增不改;from/to_status 是事件前后的任务状态,没动就是 NULL;由 resolver 在同一事务里写,业务回滚则日志一起没)';

CREATE TABLE IF NOT EXISTS `tc_report_template` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键',
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '模板名称',
  `creator_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '创建人',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  `payload` json DEFAULT NULL COMMENT '表单结构(kind / fields / rules;原版本表 schema 列并入)',
  `shared` tinyint NOT NULL DEFAULT '0' COMMENT '1 = 分享(所有人可见)/ 0 = 仅自己可见',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除);删除后历史填报仍可读,只是不能再绑定',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='填报模板(单版本:编辑即覆盖 payload;shared=1 全员可见)';

CREATE TABLE IF NOT EXISTS `tc_task_report` (
  `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键',
  `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '任务 ID',
  `draft` json DEFAULT NULL COMMENT '工作稿(600ms 防抖自动保存)',
  `synced` json DEFAULT NULL COMMENT '提交给父任务的那一版(点「提交」时从 draft 复制;null=从未提交)',
  `revision` int NOT NULL DEFAULT '0' COMMENT '工作稿的乐观锁版本',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 启用',
  `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_report_task` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务填报(draft = 工作稿;synced = 提交给父任务的那一版;一任务一行)';
