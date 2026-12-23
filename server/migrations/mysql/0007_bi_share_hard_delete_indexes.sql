-- 报表报告(BI)分享授权关系 bi_share 收敛为纯硬删活跃关系表:
-- 1. 清理历史软删/停用行,不再保留软删墓碑;
-- 2. 规范化空串为 NULL(链接分享 to_user_id、无父分享 parent_share_id);
-- 3. 去重活跃重复授权(同 target_type/target_id/to_user_id/from_user_id 只保留 id 字典序最小的一条);
-- 4. 用唯一键兜底并发重复分享,并按真实查询重建索引。

DELETE FROM `bi_share` WHERE `deleted_at` IS NOT NULL OR `status` = 0;

UPDATE `bi_share` SET `to_user_id` = NULL WHERE `to_user_id` = '';
UPDATE `bi_share` SET `parent_share_id` = NULL WHERE `parent_share_id` = '';

-- 自连接去重:同一授权键下存在更小 id 的行即删除,最终保留 id 最小的一条。
DELETE duplicate_row
FROM `bi_share` duplicate_row
JOIN `bi_share` kept_row
  ON kept_row.`target_type` = duplicate_row.`target_type`
 AND kept_row.`target_id` = duplicate_row.`target_id`
 AND kept_row.`to_user_id` <=> duplicate_row.`to_user_id`
 AND kept_row.`from_user_id` = duplicate_row.`from_user_id`
 AND kept_row.`id` < duplicate_row.`id`;

ALTER TABLE `bi_share`
  DROP INDEX `idx_bi_share_from`,
  DROP INDEX `idx_bi_share_target`,
  DROP INDEX `idx_bi_share_to`;

ALTER TABLE `bi_share`
  ADD UNIQUE KEY `uk_bi_share_grant` (`target_type`,`target_id`,`to_user_id`,`from_user_id`),
  ADD KEY `idx_bi_share_from` (`from_user_id`,`target_type`),
  ADD KEY `idx_bi_share_to` (`to_user_id`,`target_type`,`permission`),
  ADD KEY `idx_bi_share_parent` (`parent_share_id`);
