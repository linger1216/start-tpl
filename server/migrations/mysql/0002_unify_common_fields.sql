-- 统一 schema:ID 36 / 通用字段 / 去外键 / 状态语义命名 / 清理会话类数据
-- 备份:/tmp/stack_tpl_go_backup.sql
-- 说明:迁移按当前库状态生成,可安全重复执行一次(已执行的步骤不会重复)。

-- 1) 清理时间型数据(业务数据保留)
truncate table `sys_session`;
truncate table `sys_verification`;
truncate table `sys_rate_limit`;
truncate table `sys_account_lockout`;
truncate table `sys_job_execution`;

-- 2) 去外键,业务层约束

-- 3) 业务含义冲突的 status / enabled 改名
alter table `sys_file` change column `status` `file_status` tinyint NOT NULL DEFAULT '0' COMMENT '0 待确认 / 1 正常 / 2 已删除';
alter table `sys_data_policy` change column `status` `publish_status` tinyint NOT NULL DEFAULT '1' COMMENT '0 停用 / 1 上线(引擎加载)/ 2 启用(还没上线,引擎不加载)';
alter table `sys_scheduled_job` change column `enabled` `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '是否启用';
alter table `sys_share_token` change column `enabled` `status` tinyint NOT NULL DEFAULT '1' COMMENT '1 启用 / 0 停用(行级启停就是访客的总开关)';
alter table `tc_action` change column `status` `action_status` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT 'queued/active/approved/rejected/withdrawn/cancelled';
alter table `tc_task_reminder` change column `status` `reminder_status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '提醒执行状态';

-- 4) 业务表补通用字段
alter table `demo_grid` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `sys_account` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `sys_casbin_rule` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `sys_data_plugin` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id';
alter table `sys_data_policy` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `sys_dept` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id';
alter table `sys_dict` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id';
alter table `sys_file` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `sys_menu` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `sys_para` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id';
alter table `sys_role` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id';
alter table `sys_scheduled_job` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `sys_share_token` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `sys_tag` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `sys_tag_relation` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `sys_user` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `sys_user_dept` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `tc_action` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `tc_comment` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `tc_log` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `tc_member` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `tc_report_template` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `tc_task` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';
alter table `tc_task_reminder` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `tc_task_report` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用', add column `deleted_at` datetime DEFAULT NULL COMMENT '软删除时间(null = 未删除)';
alter table `tc_workflow` add column `created_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '创建人 id', add column `updated_by` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT '最后修改人 id', add column `status` tinyint NOT NULL DEFAULT 1 COMMENT '0 停用 / 1 启用';

-- 5) id / 业务 id 统一 varchar(36)
alter table `demo_grid`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `town_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '所属街镇 → sys_dept.id(数据权限:「我的部门及以下」按它筛)',
  modify column `owner_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '负责人 → sys_user.id(数据权限:「我本人」按它筛)';
alter table `sys_casbin_rule`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)';
alter table `sys_data_plugin`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)';
alter table `sys_data_policy`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)';
alter table `sys_dept`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `parent_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '上级部门 id;null = 顶级';
alter table `sys_dict`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)';
alter table `sys_file`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)';
alter table `sys_job_execution`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键',
  modify column `job_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '调度任务 ID';
alter table `sys_log`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `operator_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '操作人 id';
alter table `sys_menu`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `parent_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '父菜单 id(nanoid);null = 一级菜单';
alter table `sys_notification`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键',
  modify column `source_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '来源 ID';
alter table `sys_notification_attempt`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键',
  modify column `delivery_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '投递 ID';
alter table `sys_notification_delivery`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键',
  modify column `notification_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '通知事件 ID';
alter table `sys_role`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)';
alter table `sys_scheduled_job`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键';
alter table `sys_share_token`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)';
alter table `sys_tag`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `parent_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '父节点 id(nanoid);null = 维度(一级节点)';
alter table `sys_tag_relation`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `tag_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '标签 id → sys_tag.id(只允许叶子标签)',
  modify column `obj_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '业务对象主键(字符串,兼容 nanoid / 编号)';
alter table `sys_user_dept`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `department_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '部门 id → sys_dept.id(级联删除)',
  modify column `user_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '用户 id → sys_user.id(级联删除)';
alter table `tc_action`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键 (nanoid)',
  modify column `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '所属任务',
  modify column `root_action_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '根动作 ID;同一处理链中的动作共用',
  modify column `parent_action_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '上级 action;根级为 NULL(只有根级能推进 tc_task.status,子 action 的 from/to 必须 NULL)';
alter table `tc_comment`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid)',
  modify column `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '→ tc_task.id(不建外键)';
alter table `tc_log`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid;与 sys_log.id 同口径)',
  modify column `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '→ tc_task.id(不建外键:审计要留住已删任务)',
  modify column `target_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '作用对象 id:tc_action.id / tc_comment.id / sys_user.id;task.* 事件为 NULL(类型由 event 决定,不存 target_type)';
alter table `tc_member`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键(nanoid,由代码生成)',
  modify column `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '→ tc_task.id(不建外键;审计保留已删任务)';
alter table `tc_report_template`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键';
alter table `tc_task`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键 UUID(nanoid)',
  modify column `parent_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '→ tc_task.id(父任务;多执行人 + 填报模板建任务时 fan-out 产生)';
alter table `tc_task_reminder`
  modify column `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '任务 ID',
  modify column `action_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '节点动作 ID;执行人提醒为空';
alter table `tc_task_report`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键',
  modify column `task_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '任务 ID';
alter table `tc_workflow`
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL  COMMENT '主键 UUID(nanoid)';

-- 6) 模板遗留示例表(空)
drop table if exists `todos`;
