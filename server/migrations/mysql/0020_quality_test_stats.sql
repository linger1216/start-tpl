-- 测试用例累计计数器：记录每条测试用例被运行的总次数与失败次数。
CREATE TABLE IF NOT EXISTS `qc_test_stat` (
  `id` varchar(36) NOT NULL COMMENT '主键',
  `test_id` varchar(255) NOT NULL COMMENT '测试用例 ID（与报告 tests[].id 一致）',
  `run_count` int NOT NULL DEFAULT '0' COMMENT '累计运行次数',
  `fail_count` int NOT NULL DEFAULT '0' COMMENT '累计失败次数',
  `last_status` varchar(16) NOT NULL DEFAULT '' COMMENT '最近一次结果',
  `last_run_at` datetime(6) DEFAULT NULL COMMENT '最近一次运行时间',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) COMMENT '创建时间',
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6) COMMENT '更新时间',
  `deleted_at` datetime(6) DEFAULT NULL COMMENT '软删除时间(null = 未删除)',
  `created_by` varchar(36) DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) DEFAULT NULL COMMENT '修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '是否启用',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_qc_test_stat_test_id` (`test_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='测试用例累计运行统计';

ALTER TABLE `qc_run`
  ADD COLUMN `stats_recorded` tinyint NOT NULL DEFAULT '0' COMMENT '累计统计是否已记入 qc_test_stat' AFTER `progress_detail`;
