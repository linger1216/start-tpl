-- 质量运行记录增加实时进度字段。
ALTER TABLE `qc_run`
  ADD COLUMN `progress_total` int NOT NULL DEFAULT '0' COMMENT '计划检查项总数' AFTER `error_message`,
  ADD COLUMN `progress_done` int NOT NULL DEFAULT '0' COMMENT '已完成检查项数' AFTER `progress_total`,
  ADD COLUMN `current_case_id` varchar(64) NOT NULL DEFAULT '' COMMENT '当前运行的检查项 id' AFTER `progress_done`,
  ADD COLUMN `current_case_category` varchar(32) NOT NULL DEFAULT '' COMMENT '当前运行的类别名' AFTER `current_case_id`,
  ADD COLUMN `current_case_title` varchar(255) NOT NULL DEFAULT '' COMMENT '当前运行的检查项名称' AFTER `current_case_category`,
  ADD COLUMN `progress_detail` varchar(500) NOT NULL DEFAULT '' COMMENT '子进度说明' AFTER `current_case_title`;
