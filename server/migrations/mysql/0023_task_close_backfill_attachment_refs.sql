-- 回填任务/评论附件引用。可重复执行；报表附件引用由运行时同步写入，历史数据不再回退扫描 JSON。
insert into `tc_attachment_ref`
  (`id`, `task_id`, `source_type`, `source_id`, `file_id`, `sort`, `status`, `created_by`, `updated_by`, `created_at`, `updated_at`)
select uuid(), t.`id`, 'task', t.`id`, j.`file_id`, j.`ordinality` - 1, 1,
       t.`created_by`, t.`created_by`, ifnull(t.`created_at`, now()), now()
  from `tc_task` t
  join json_table(t.`payload`, '$.attachments[*]' columns (
    `ordinality` for ordinality,
    `file_id` varchar(36) path '$'
  )) j
 where t.`deleted_at` is null
   and j.`file_id` is not null
   and j.`file_id` <> ''
on duplicate key update
  `deleted_at` = null,
  `task_id` = values(`task_id`),
  `sort` = values(`sort`),
  `updated_at` = values(`updated_at`);

insert into `tc_attachment_ref`
  (`id`, `task_id`, `source_type`, `source_id`, `file_id`, `sort`, `status`, `created_by`, `updated_by`, `created_at`, `updated_at`)
select uuid(), c.`task_id`, 'comment', c.`id`, j.`file_id`, j.`ordinality` - 1, 1,
       c.`author_id`, c.`author_id`, ifnull(c.`created_at`, now()), now()
  from `tc_comment` c
  join json_table(c.`attachments`, '$[*]' columns (
    `ordinality` for ordinality,
    `file_id` varchar(36) path '$'
  )) j
 where c.`deleted_at` is null
   and j.`file_id` is not null
   and j.`file_id` <> ''
on duplicate key update
  `deleted_at` = null,
  `task_id` = values(`task_id`),
  `sort` = values(`sort`),
  `updated_at` = values(`updated_at`);
