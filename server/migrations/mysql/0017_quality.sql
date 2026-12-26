-- 质量管理：测试运行记录表 + 菜单。
CREATE TABLE IF NOT EXISTS `qc_run` (
  `id` varchar(36) NOT NULL COMMENT '主键',
  `trigger_scope` varchar(500) NOT NULL DEFAULT 'all' COMMENT '运行范围：all 或 categories:/cases: 列表',
  `run_status` varchar(16) NOT NULL DEFAULT 'running' COMMENT '运行状态：running/success/failed/error',
  `total_count` int NOT NULL DEFAULT '0' COMMENT '用例总数',
  `passed_count` int NOT NULL DEFAULT '0' COMMENT '通过数',
  `failed_count` int NOT NULL DEFAULT '0' COMMENT '失败数',
  `unverified_count` int NOT NULL DEFAULT '0' COMMENT '未验证数',
  `duration_ms` int NOT NULL DEFAULT '0' COMMENT '耗时毫秒',
  `report_json` longtext NULL COMMENT '完整质量报告 JSON',
  `error_message` varchar(500) NOT NULL DEFAULT '' COMMENT '执行错误信息',
  `started_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) COMMENT '开始时间',
  `finished_at` datetime(6) DEFAULT NULL COMMENT '结束时间',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) COMMENT '创建时间',
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6) COMMENT '更新时间',
  `deleted_at` datetime(6) DEFAULT NULL COMMENT '软删除时间(null = 未删除)',
  `created_by` varchar(36) DEFAULT NULL COMMENT '创建人 id',
  `updated_by` varchar(36) DEFAULT NULL COMMENT '最后修改人 id',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '是否启用',
  PRIMARY KEY (`id`),
  KEY `idx_qc_run_started` (`started_at`),
  KEY `idx_qc_run_status` (`run_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='质量测试运行记录';

INSERT IGNORE INTO `sys_menu`
(`id`,`parent_id`,`name`,`path`,`icon`,`sort`,`visible`,`created_at`,`updated_at`,`type`,`perm`,`deleted_at`,`created_by`,`updated_by`,`status`) VALUES
('quality-menu',NULL,'质量管理','/quality','shield-check',9,1,'2026-12-25 16:00:00','2026-12-25 16:00:00',2,'',NULL,NULL,NULL,1),
('quality-menu-run','quality-menu','运行测试','#perm/sys:quality:run',NULL,90,1,'2026-12-25 16:00:00','2026-12-25 16:00:00',3,'sys:quality:run',NULL,NULL,NULL,1);
