-- 管理工具箱：通知模板、导出任务、操作日志 before/after 快照。
CREATE TABLE IF NOT EXISTS `sys_notice_template` (
  `id` varchar(36) NOT NULL,
  `code` varchar(64) NOT NULL COMMENT '模板编码',
  `name` varchar(128) NOT NULL COMMENT '模板名称',
  `title` varchar(128) NOT NULL COMMENT '通知标题',
  `body` varchar(2000) NOT NULL DEFAULT '' COMMENT '通知正文',
  `path` varchar(255) NOT NULL DEFAULT '' COMMENT '默认跳转路径',
  `level` varchar(16) NOT NULL DEFAULT 'info' COMMENT 'info/success/warn/danger',
  `remark` varchar(255) NOT NULL DEFAULT '',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_notice_template_code` (`code`, `deleted_at`),
  KEY `idx_notice_template_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知模板';

CREATE TABLE IF NOT EXISTS `sys_export_task` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL COMMENT '任务名称',
  `resource` varchar(32) NOT NULL COMMENT 'users/dicts/logs/notice_templates',
  `filters` varchar(2000) NOT NULL DEFAULT '{}' COMMENT '导出筛选条件 JSON',
  `file_name` varchar(255) NOT NULL DEFAULT '',
  `bucket` varchar(64) NOT NULL DEFAULT '',
  `object_key` varchar(512) NOT NULL DEFAULT '',
  `file_size` bigint NOT NULL DEFAULT '0',
  `task_status` varchar(16) NOT NULL DEFAULT 'success' COMMENT 'success/failed',
  `error_message` varchar(500) NOT NULL DEFAULT '',
  `created_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `deleted_at` datetime(6) DEFAULT NULL,
  `created_by` varchar(36) DEFAULT NULL,
  `updated_by` varchar(36) DEFAULT NULL,
  `status` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_export_task_created` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='导出任务';

ALTER TABLE `sys_log`
  ADD COLUMN `before_data` mediumtext NULL COMMENT '修改前快照 JSON' AFTER `input`,
  ADD COLUMN `after_data` mediumtext NULL COMMENT '修改后快照 JSON' AFTER `before_data`,
  ADD KEY `idx_sys_log_created` (`created_at`),
  ADD KEY `idx_sys_log_path_created` (`path`, `created_at`),
  ADD KEY `idx_sys_log_operator_created` (`operator_id`, `created_at`),
  ADD KEY `idx_sys_log_status_created` (`status`, `created_at`);

INSERT IGNORE INTO `sys_menu`
(`id`,`parent_id`,`name`,`path`,`icon`,`sort`,`visible`,`created_at`,`updated_at`,`type`,`perm`,`deleted_at`,`created_by`,`updated_by`,`status`) VALUES
('settings-notice-templates','hTMMVkrZiImSc8B2ZZz4X','通知模板','/settings/notice-templates','message-square',24,1,'2026-12-24 16:30:00','2026-12-24 16:30:00',2,'',NULL,NULL,NULL,1),
('settings-notice-templates-add','settings-notice-templates','新增模板','#perm/sys:notice_template:add',NULL,90,1,'2026-12-24 16:30:00','2026-12-24 16:30:00',3,'sys:notice_template:add',NULL,NULL,NULL,1),
('settings-notice-templates-edit','settings-notice-templates','编辑模板','#perm/sys:notice_template:edit',NULL,91,1,'2026-12-24 16:30:00','2026-12-24 16:30:00',3,'sys:notice_template:edit',NULL,NULL,NULL,1),
('settings-notice-templates-remove','settings-notice-templates','删除模板','#perm/sys:notice_template:remove',NULL,92,1,'2026-12-24 16:30:00','2026-12-24 16:30:00',3,'sys:notice_template:remove',NULL,NULL,NULL,1),
('settings-transfer','hTMMVkrZiImSc8B2ZZz4X','导入导出','/settings/transfer','files',25,1,'2026-12-24 16:30:00','2026-12-24 16:30:00',2,'',NULL,NULL,NULL,1),
('settings-transfer-export','settings-transfer','发起导出','#perm/sys:transfer:export',NULL,90,1,'2026-12-24 16:30:00','2026-12-24 16:30:00',3,'sys:transfer:export',NULL,NULL,NULL,1),
('settings-transfer-remove','settings-transfer','删除导出任务','#perm/sys:transfer:remove',NULL,91,1,'2026-12-24 16:30:00','2026-12-24 16:30:00',3,'sys:transfer:remove',NULL,NULL,NULL,1);
