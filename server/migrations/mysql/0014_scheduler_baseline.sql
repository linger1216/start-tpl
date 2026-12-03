-- 调度表基线:已有库执行时 CREATE TABLE IF NOT EXISTS 为 no-op。
create table if not exists `sys_scheduled_job` (
  `id` varchar(36) not null comment '主键',
  `name` varchar(128) not null comment '任务名称',
  `handler` varchar(128) not null comment '处理器名称',
  `interval_seconds` int not null comment '间隔秒数',
  `status` tinyint(1) not null default 1 comment '是否启用',
  `next_run_at` datetime not null comment '下次执行时间',
  `locked_until` datetime default null comment '租约截止时间',
  `lock_token` varchar(32) default null comment '租约令牌',
  `attempts` int not null default 0 comment '当前重试次数',
  `created_at` datetime not null comment '创建时间',
  `updated_at` datetime not null comment '更新时间',
  `timeout_seconds` int not null default 60 comment '超时秒数',
  `max_attempts` int not null default 3 comment '最大尝试次数',
  `retry_delay_seconds` int not null default 30 comment '重试间隔秒数',
  `cron_expression` varchar(128) default null comment 'Cron 表达式',
  `timezone` varchar(64) not null default 'UTC' comment 'Cron 时区',
  `created_by` varchar(36) default null comment '创建人 id',
  `updated_by` varchar(36) default null comment '最后修改人 id',
  `deleted_at` datetime default null comment '软删除时间(null = 未删除)',
  primary key (`id`),
  unique key `uk_scheduled_job_name` (`name`),
  key `idx_job_due` (`status`,`next_run_at`,`locked_until`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci comment='调度任务定义和租约';

create table if not exists `sys_job_execution` (
  `id` varchar(36) not null comment '主键',
  `job_id` varchar(36) not null comment '调度任务 ID',
  `started_at` datetime not null comment '开始时间',
  `finished_at` datetime default null comment '结束时间',
  `status` varchar(16) not null comment '执行状态',
  `error` text comment '错误信息',
  `duration_ms` int default null comment '耗时毫秒',
  primary key (`id`),
  key `idx_execution_job` (`job_id`,`started_at`)
) engine=InnoDB default charset=utf8mb4 collate=utf8mb4_unicode_ci comment='调度任务执行记录';
