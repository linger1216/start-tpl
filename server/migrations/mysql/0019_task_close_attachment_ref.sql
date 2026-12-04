-- 任务附件引用表:替代扫描 tc_task.payload / tc_comment.attachments / tc_task_report JSON。
-- 历史 JSON 仍保留一个版本做回滚兼容;读取以本表为准。
create table if not exists `tc_attachment_ref` (
  `id` varchar(36) character set utf8mb4 collate utf8mb4_unicode_ci not null,
  `task_id` varchar(36) character set utf8mb4 collate utf8mb4_unicode_ci not null comment '任务 ID,便于整树查询',
  `source_type` varchar(24) character set utf8mb4 collate utf8mb4_unicode_ci not null comment 'task/comment/report_draft/report_synced/report_template',
  `source_id` varchar(36) character set utf8mb4 collate utf8mb4_unicode_ci not null comment '任务/评论 ID；report_draft/report_synced 与 task_id 相同',
  `file_id` varchar(36) character set utf8mb4 collate utf8mb4_unicode_ci not null comment '→ sys_file.id',
  `sort` int not null default 0,
  `created_at` datetime not null default current_timestamp,
  `updated_at` datetime not null default current_timestamp on update current_timestamp,
  `created_by` varchar(36) character set utf8mb4 collate utf8mb4_unicode_ci default null,
  `updated_by` varchar(36) character set utf8mb4 collate utf8mb4_unicode_ci default null,
  `status` tinyint not null default 1,
  `deleted_at` datetime default null,
  primary key (`id`),
  unique key `uk_attachment_source_file` (`source_type`, `source_id`, `file_id`),
  key `idx_attachment_task` (`task_id`, `source_type`),
  key `idx_attachment_file` (`file_id`)
) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '任务附件引用(统一归属/删除引用)';
