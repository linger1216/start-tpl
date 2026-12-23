-- 报表报告(BI)资源表合并:bi_group_mapping / bi_filter / bi_metric / bi_sheet / bi_report
-- 收敛为单表 bi_resource,用 kind 区分资源类型;bi_data_source 连接语义独立,保持不动。
-- 行为不变:保留原 id/config_json/share/status/审计字段与软删记录;group_mapping 无 description 列,统一补 NULL。

CREATE TABLE IF NOT EXISTS `bi_resource` (
  `id` varchar(36) NOT NULL,
  `kind` varchar(32) NOT NULL COMMENT 'group_mapping/filter/metric/sheet/report',
  `name` varchar(191) NOT NULL,
  `description` text,
  `config_json` json NOT NULL COMMENT '资源配置,结构随 kind 变化',
  `share` tinyint NOT NULL DEFAULT '0',
  `status` tinyint NOT NULL DEFAULT '1',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_bi_resource_owner` (`kind`,`created_by`,`deleted_at`,`created_at`),
  KEY `idx_bi_resource_scope` (`kind`,`deleted_at`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报表报告-资源(分组映射/筛选条件/指标/报表/报告)';

INSERT INTO `bi_resource`
  (`id`,`kind`,`name`,`description`,`config_json`,`share`,`status`,`created_at`,`updated_at`,`deleted_at`,`created_by`,`updated_by`)
SELECT
  `id`, 'group_mapping', `name`, NULL, `config_json`, `share`, `status`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`
FROM `bi_group_mapping`;

INSERT INTO `bi_resource`
  (`id`,`kind`,`name`,`description`,`config_json`,`share`,`status`,`created_at`,`updated_at`,`deleted_at`,`created_by`,`updated_by`)
SELECT
  `id`, 'filter', `name`, `description`, `config_json`, `share`, `status`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`
FROM `bi_filter`;

INSERT INTO `bi_resource`
  (`id`,`kind`,`name`,`description`,`config_json`,`share`,`status`,`created_at`,`updated_at`,`deleted_at`,`created_by`,`updated_by`)
SELECT
  `id`, 'metric', `name`, `description`, `config_json`, `share`, `status`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`
FROM `bi_metric`;

INSERT INTO `bi_resource`
  (`id`,`kind`,`name`,`description`,`config_json`,`share`,`status`,`created_at`,`updated_at`,`deleted_at`,`created_by`,`updated_by`)
SELECT
  `id`, 'sheet', `name`, `description`, `config_json`, `share`, `status`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`
FROM `bi_sheet`;

INSERT INTO `bi_resource`
  (`id`,`kind`,`name`,`description`,`config_json`,`share`,`status`,`created_at`,`updated_at`,`deleted_at`,`created_by`,`updated_by`)
SELECT
  `id`, 'report', `name`, `description`, `config_json`, `share`, `status`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`
FROM `bi_report`;

DROP TABLE IF EXISTS `bi_group_mapping`, `bi_filter`, `bi_metric`, `bi_sheet`, `bi_report`;
