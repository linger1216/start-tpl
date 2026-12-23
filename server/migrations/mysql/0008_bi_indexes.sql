-- 报表报告(BI)索引收敛:
-- 1. 评论按目标查询是 WHERE target_type=? AND target_id=? AND deleted_at IS NULL AND status=1
--    ORDER BY created_at ASC, 旧索引缺少 created_at; 当前无按用户查询评论的链路, 删除 idx_bi_comment_user。
-- 2. 资源表真实查询是 WHERE deleted_at IS NULL AND created_by=? ORDER BY created_at DESC,
--    旧索引 (created_by,status) 不匹配; 重建为 (created_by,deleted_at,created_at)。
-- 3. 保留 0007 的 bi_share 索引与 0004 的 idx_bi_data_source_ref(导入去重查询使用)。

ALTER TABLE `bi_comment`
  DROP INDEX `idx_bi_comment_target`,
  DROP INDEX `idx_bi_comment_user`,
  ADD KEY `idx_bi_comment_target` (`target_type`,`target_id`,`status`,`created_at`);

ALTER TABLE `bi_data_source`
  DROP INDEX `idx_bi_data_source_owner`,
  ADD KEY `idx_bi_data_source_owner` (`created_by`,`deleted_at`,`created_at`);

ALTER TABLE `bi_group_mapping`
  DROP INDEX `idx_bi_group_mapping_owner`,
  ADD KEY `idx_bi_group_mapping_owner` (`created_by`,`deleted_at`,`created_at`);

ALTER TABLE `bi_filter`
  DROP INDEX `idx_bi_filter_owner`,
  ADD KEY `idx_bi_filter_owner` (`created_by`,`deleted_at`,`created_at`);

ALTER TABLE `bi_metric`
  DROP INDEX `idx_bi_metric_owner`,
  ADD KEY `idx_bi_metric_owner` (`created_by`,`deleted_at`,`created_at`);

ALTER TABLE `bi_sheet`
  DROP INDEX `idx_bi_sheet_owner`,
  ADD KEY `idx_bi_sheet_owner` (`created_by`,`deleted_at`,`created_at`);

ALTER TABLE `bi_report`
  DROP INDEX `idx_bi_report_owner`,
  ADD KEY `idx_bi_report_owner` (`created_by`,`deleted_at`,`created_at`);
