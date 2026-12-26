-- 质量运行记录增加测试用例维度的统计（与质量检查项统计分开）。
ALTER TABLE `qc_run`
  ADD COLUMN `test_total_count` int NOT NULL DEFAULT '0' COMMENT '测试用例总数' AFTER `unverified_count`,
  ADD COLUMN `test_passed_count` int NOT NULL DEFAULT '0' COMMENT '测试用例通过数' AFTER `test_total_count`,
  ADD COLUMN `test_failed_count` int NOT NULL DEFAULT '0' COMMENT '测试用例失败数' AFTER `test_passed_count`,
  ADD COLUMN `test_unverified_count` int NOT NULL DEFAULT '0' COMMENT '测试用例未验证数' AFTER `test_failed_count`;
