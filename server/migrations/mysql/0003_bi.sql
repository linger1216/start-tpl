-- 报表报告(BI)模块:数据源 / 分组映射 / 筛选条件 / 指标 / 报表 / 报告 / 分享评论
-- 遵循仓库表规范:id varchar(36)、通用审计字段、无外键、软删 deleted_at。

CREATE TABLE IF NOT EXISTS `bi_data_source` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL,
  `source_type` varchar(16) NOT NULL COMMENT 'mysql / postgresql',
  `connection_json` json NOT NULL COMMENT '连接配置:host/port/database/username/password',
  `share` tinyint NOT NULL DEFAULT '0' COMMENT '0 私有 / 1 公开',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_data_source_owner` (`created_by`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-数据源';

CREATE TABLE IF NOT EXISTS `bi_group_mapping` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL,
  `config_json` json NOT NULL COMMENT '映射行:[{source,target}]',
  `share` tinyint NOT NULL DEFAULT '0',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_group_mapping_owner` (`created_by`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-分组映射';

CREATE TABLE IF NOT EXISTS `bi_filter` (
  `id` varchar(36) NOT NULL,
  `name` varchar(191) NOT NULL,
  `description` text,
  `config_json` json NOT NULL COMMENT '{dataSourceId,mainTableName,joins,conditions}',
  `share` tinyint NOT NULL DEFAULT '0',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_filter_owner` (`created_by`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-筛选条件';

CREATE TABLE IF NOT EXISTS `bi_metric` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL,
  `description` text,
  `config_json` json NOT NULL COMMENT '指标配置:数据源/主表/分组/聚合/筛选/时间范围/合计',
  `share` tinyint NOT NULL DEFAULT '0',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_metric_owner` (`created_by`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-指标';

CREATE TABLE IF NOT EXISTS `bi_sheet` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL,
  `description` text,
  `config_json` json NOT NULL COMMENT '报表配置:列树/合计/外观',
  `share` tinyint NOT NULL DEFAULT '0',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_sheet_owner` (`created_by`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-表格报表';

CREATE TABLE IF NOT EXISTS `bi_report` (
  `id` varchar(36) NOT NULL,
  `name` varchar(191) NOT NULL,
  `description` text,
  `config_json` json NOT NULL COMMENT '报告配置:组件/画布',
  `share` tinyint NOT NULL DEFAULT '0',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_report_owner` (`created_by`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-画布报告';

CREATE TABLE IF NOT EXISTS `bi_share` (
  `id` varchar(36) NOT NULL,
  `target_type` varchar(16) NOT NULL COMMENT 'METRIC / SHEET / REPORT',
  `target_id` varchar(36) NOT NULL,
  `from_user_id` varchar(36) NOT NULL,
  `to_user_id` varchar(36) DEFAULT NULL COMMENT '空 = 链接分享',
  `permission` varchar(16) NOT NULL DEFAULT 'ALLOW' COMMENT 'DENY / ALLOW',
  `parent_share_id` varchar(36) DEFAULT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_share_from` (`from_user_id`,`status`),
  KEY `idx_bi_share_to` (`to_user_id`,`status`),
  KEY `idx_bi_share_target` (`target_type`,`target_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-分享';

CREATE TABLE IF NOT EXISTS `bi_comment` (
  `id` varchar(36) NOT NULL,
  `target_type` varchar(16) NOT NULL,
  `target_id` varchar(36) NOT NULL,
  `user_id` varchar(36) NOT NULL,
  `content` text NOT NULL,
  `parent_id` varchar(36) DEFAULT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_bi_comment_target` (`target_type`,`target_id`,`status`),
  KEY `idx_bi_comment_user` (`user_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-评论';

CREATE TABLE IF NOT EXISTS `bi_comment_mention` (
  `id` varchar(36) NOT NULL,
  `comment_id` varchar(36) NOT NULL,
  `user_id` varchar(36) NOT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_bi_comment_mention` (`comment_id`,`user_id`),
  KEY `idx_bi_comment_mention_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-评论提及';

-- ─── 菜单与权限点 ──────────────────────────────────────
INSERT IGNORE INTO `sys_menu`
(`id`,`parent_id`,`name`,`path`,`icon`,`sort`,`visible`,`created_at`,`updated_at`,`type`,`perm`,`deleted_at`,`created_by`,`updated_by`,`status`) VALUES
('bi-menu',NULL,'报表报告','/bi','bar-chart-3',5,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',1,'',NULL,NULL,NULL,1),
('bi-menu-source','bi-menu','数据源','/bi/sources','database',1,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',2,'',NULL,NULL,NULL,1),
('bi-menu-mapping','bi-menu','分组映射','/bi/mappings','git-merge',2,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',2,'',NULL,NULL,NULL,1),
('bi-menu-filter','bi-menu','筛选条件','/bi/filters','sliders-horizontal',3,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',2,'',NULL,NULL,NULL,1),
('bi-menu-metric','bi-menu','指标库','/bi/metrics','crosshair',4,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',2,'',NULL,NULL,NULL,1),
('bi-menu-sheet','bi-menu','报表','/bi/sheets','table',5,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',2,'',NULL,NULL,NULL,1),
('bi-menu-report','bi-menu','报告','/bi/reports','file-text',6,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',2,'',NULL,NULL,NULL,1),
('bi-menu-share','bi-menu','分享协作','/bi/shares','share-2',7,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',2,'',NULL,NULL,NULL,1);

INSERT IGNORE INTO `sys_menu`
(`id`,`parent_id`,`name`,`path`,`icon`,`sort`,`visible`,`created_at`,`updated_at`,`type`,`perm`,`deleted_at`,`created_by`,`updated_by`,`status`) VALUES
('bi-perm-source-add','bi-menu-source','新增数据源','#perm/sys:bi_datasource:add',NULL,90,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_datasource:add',NULL,NULL,NULL,1),
('bi-perm-source-edit','bi-menu-source','编辑数据源','#perm/sys:bi_datasource:edit',NULL,91,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_datasource:edit',NULL,NULL,NULL,1),
('bi-perm-source-remove','bi-menu-source','删除数据源','#perm/sys:bi_datasource:remove',NULL,92,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_datasource:remove',NULL,NULL,NULL,1),
('bi-perm-mapping-add','bi-menu-mapping','新增分组映射','#perm/sys:bi_mapping:add',NULL,90,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_mapping:add',NULL,NULL,NULL,1),
('bi-perm-mapping-edit','bi-menu-mapping','编辑分组映射','#perm/sys:bi_mapping:edit',NULL,91,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_mapping:edit',NULL,NULL,NULL,1),
('bi-perm-mapping-remove','bi-menu-mapping','删除分组映射','#perm/sys:bi_mapping:remove',NULL,92,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_mapping:remove',NULL,NULL,NULL,1),
('bi-perm-filter-add','bi-menu-filter','新增筛选条件','#perm/sys:bi_filter:add',NULL,90,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_filter:add',NULL,NULL,NULL,1),
('bi-perm-filter-edit','bi-menu-filter','编辑筛选条件','#perm/sys:bi_filter:edit',NULL,91,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_filter:edit',NULL,NULL,NULL,1),
('bi-perm-filter-remove','bi-menu-filter','删除筛选条件','#perm/sys:bi_filter:remove',NULL,92,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_filter:remove',NULL,NULL,NULL,1),
('bi-perm-metric-add','bi-menu-metric','新增指标','#perm/sys:bi_metric:add',NULL,90,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_metric:add',NULL,NULL,NULL,1),
('bi-perm-metric-edit','bi-menu-metric','编辑指标','#perm/sys:bi_metric:edit',NULL,91,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_metric:edit',NULL,NULL,NULL,1),
('bi-perm-metric-remove','bi-menu-metric','删除指标','#perm/sys:bi_metric:remove',NULL,92,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_metric:remove',NULL,NULL,NULL,1),
('bi-perm-sheet-add','bi-menu-sheet','新增报表','#perm/sys:bi_sheet:add',NULL,90,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_sheet:add',NULL,NULL,NULL,1),
('bi-perm-sheet-edit','bi-menu-sheet','编辑报表','#perm/sys:bi_sheet:edit',NULL,91,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_sheet:edit',NULL,NULL,NULL,1),
('bi-perm-sheet-remove','bi-menu-sheet','删除报表','#perm/sys:bi_sheet:remove',NULL,92,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_sheet:remove',NULL,NULL,NULL,1),
('bi-perm-report-add','bi-menu-report','新增报告','#perm/sys:bi_report:add',NULL,90,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_report:add',NULL,NULL,NULL,1),
('bi-perm-report-edit','bi-menu-report','编辑报告','#perm/sys:bi_report:edit',NULL,91,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_report:edit',NULL,NULL,NULL,1),
('bi-perm-report-remove','bi-menu-report','删除报告','#perm/sys:bi_report:remove',NULL,92,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_report:remove',NULL,NULL,NULL,1),
('bi-perm-report-clone','bi-menu-report','复制报告','#perm/sys:bi_report:clone',NULL,93,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_report:clone',NULL,NULL,NULL,1),
('bi-perm-share-add','bi-menu-share','发起分享','#perm/sys:bi_share:add',NULL,90,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_share:add',NULL,NULL,NULL,1),
('bi-perm-share-remove','bi-menu-share','撤销分享','#perm/sys:bi_share:remove',NULL,91,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_share:remove',NULL,NULL,NULL,1),
('bi-perm-comment-add','bi-menu-share','发表评论','#perm/sys:bi_comment:add',NULL,92,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_comment:add',NULL,NULL,NULL,1),
('bi-perm-comment-remove','bi-menu-share','删除评论','#perm/sys:bi_comment:remove',NULL,93,1,'2026-12-21 00:00:00','2026-12-21 00:00:00',3,'sys:bi_comment:remove',NULL,NULL,NULL,1);
