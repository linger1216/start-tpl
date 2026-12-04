-- 文件台账排序/清理、通知投递扫描与收件人列表的复合索引。
alter table `sys_file`
  add key `idx_sys_file_created` (`created_at`),
  add key `idx_sys_file_status_created` (`file_status`, `created_at`);

alter table `sys_notification_delivery`
  add key `idx_delivery_due` (`status`, `next_attempt_at`),
  add key `idx_delivery_lease` (`status`, `locked_until`),
  add key `idx_delivery_recipient_list` (`recipient_id`, `channel`, `status`, `created_at`);
