-- 报表报告(BI)评论提及合并:把 bi_comment_mention 收敛为 bi_comment.mentions_json。
-- 行为不变:mentions_json 存被 @ 提及的用户 ID 数组(JSON 字符串数组),无提及时为 NULL。

ALTER TABLE `bi_comment`
  ADD COLUMN `mentions_json` json DEFAULT NULL COMMENT '被@提及的用户 ID 数组' AFTER `parent_id`;

-- 把未删且启用的提及记录按 comment_id 聚合成 JSON 数组;按首次提及时间、用户 ID 排序保证稳定。
UPDATE `bi_comment` c
JOIN (
  SELECT `comment_id`, JSON_ARRAYAGG(`user_id`) AS `mentions_json`
  FROM (
    SELECT `comment_id`, `user_id`
    FROM `bi_comment_mention`
    WHERE `deleted_at` IS NULL
      AND `status` = 1
    GROUP BY `comment_id`, `user_id`
    ORDER BY `comment_id`, MIN(`created_at`), `user_id`
  ) dedup
  GROUP BY `comment_id`
) agg ON agg.`comment_id` = c.`id`
SET c.`mentions_json` = agg.`mentions_json`;

DROP TABLE IF EXISTS `bi_comment_mention`;
