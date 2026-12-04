-- 任务闭环结构优化:终态时间 + 列表/动作/提醒/日志索引。
-- MySQL 8 不支持 ADD COLUMN IF NOT EXISTS,这里用 information_schema 守卫,保证现有库可重复执行。

set @sql = (
  select if(count(*) = 0,
    'alter table `tc_task` add column `closed_at` datetime default null comment ''进入模板终态的时间;重开时清空'' after `parent_id`',
    'select 1')
  from information_schema.columns
  where table_schema = database() and table_name = 'tc_task' and column_name = 'closed_at'
);
prepare stmt from @sql; execute stmt; deallocate prepare stmt;

alter table `tc_task`
  add key `idx_task_deleted_closed_due` (`deleted_at`, `closed_at`, `due_at`),
  add key `idx_task_deleted_parent_created` (`deleted_at`, `parent_id`, `created_at`, `id`),
  add key `idx_task_creator_deleted_created` (`creator_id`, `deleted_at`, `created_at`, `id`),
  add key `idx_task_executor_deleted_created` (`executor_id`, `deleted_at`, `created_at`, `id`);

alter table `tc_action`
  add key `idx_action_task_lock_status` (`task_id`, `is_locking`, `action_status`),
  add key `idx_action_root_status_seq` (`root_action_id`, `action_status`, `sequence`),
  add key `idx_action_assignee_status_task` (`assignee_id`, `action_status`, `task_id`);

alter table `tc_task_reminder`
  add key `idx_reminder_action_status` (`action_id`, `reminder_status`),
  add key `idx_reminder_status_scheduled` (`reminder_status`, `scheduled_at`, `id`);

alter table `tc_log`
  add key `idx_log_task_created_id` (`task_id`, `created_at`, `id`);
