/**
 * **系统表的建表脚本**(设置五张 + 认证六张 + 权限四张 + 数据权限两张 + `sys_file` / `sys_log` /
 * `sys_notification*` / `sys_scheduled_job` / `sys_job_execution` / `demo_grid` / `sys_share_token`
 * 及任务闭环 `tc_*`)—— 幂等,可重复执行。
 *
 * 为什么需要它:`src/db/data-base-schema.ts` 里写着「DDL 由建表脚本维护」,但仓库里
 * 一直没有这个脚本(旧注释指向的 `doc/表结构设计.sql` 已经归档),于是 `sys_tag` 从来没在库里建起来 ——
 * 「标签管理」页一打开就报错,而代码侧看着一切正常。本脚本补上这一环。
 *
 * 口径:
 *  - **只 `create table if not exists`**:已存在的表一个字节都不动,不会丢数据;
 *  - 建完表会调 `syncTableMeta()`:把**列注释与索引名**对齐到最新口径(见 `sync-table-meta.ts`)——
 *    表名/列名改过之后,注释和索引名不会自动跟着变,那是最容易误导人的残留;
 *  - 表结构必须与 `src/db/data-base-schema.ts` **逐列对齐**(改了那边记得回来改这里,
 *    并在开头补一条 ALTER,给已经建过表的环境用);
 *  - 表名/列名以**最新 DDL** 为准:`sys_para`(旧 `sys_config`,列 `para_key` / `para_value` / `para_type`);
 *  - 不 drop、不 truncate、不 seed —— 灌种子走 `pnpm db:seed:menus` / `db:seed:dicts` /
 *    `db:seed:paras` / `db:seed:tags`。
 *
 * 用法:`pnpm db:create`
 */
import "dotenv/config";

import { sql } from "drizzle-orm";

import { db } from "../web/src/db/index.ts";
import { syncTableMeta } from "./sync-table-meta.ts";

/**
 * 列注释**不写在这里**:唯一真源是 `scripts/sync-table-meta.ts` 的 `COLUMN_COMMENTS`。
 * 建表末尾会调 `syncTableMeta()` 把库里的列注释对齐过去 —— 两边都写必然漂移、而且没人会发现。
 * 下面这些 CREATE 以及后面的补列 / 改列型定义,都只写结构、不带列注释。
 */
const TABLES: Array<{ name: string; ddl: string }> = [
	{
		name: "sys_menu",
		ddl: `create table if not exists \`sys_menu\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`parent_id\` varchar(32) collate utf8mb4_unicode_ci default null,
			\`name\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`path\` varchar(128) collate utf8mb4_unicode_ci not null,
			\`type\` tinyint not null default 2,
			\`perm\` varchar(64) collate utf8mb4_unicode_ci default null,
			\`icon\` varchar(32) collate utf8mb4_unicode_ci default null,
			\`sort\` int not null default 0,
			\`visible\` tinyint(1) not null default 1,
			\`created_at\` datetime(3) not null default current_timestamp(3),
			\`updated_at\` datetime(3) not null default current_timestamp(3) on update current_timestamp(3),
			\`deleted_at\` datetime default null,
			primary key (\`id\`),
			unique key \`uk_sys_menu_path\` (\`path\`),
			key \`idx_sys_menu_parent_sort\` (\`parent_id\`, \`sort\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '菜单'`,
	},
	{
		name: "sys_dict",
		ddl: `create table if not exists \`sys_dict\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`code\` varchar(64) collate utf8mb4_unicode_ci not null,
			\`name\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`items\` json default null,
			\`remark\` varchar(255) character set utf8mb4 collate utf8mb4_unicode_ci default null,
			\`status\` tinyint not null default 1,
			\`created_at\` datetime default current_timestamp,
			\`updated_at\` datetime default current_timestamp on update current_timestamp,
			\`deleted_at\` datetime default null,
			primary key (\`id\`),
			unique key \`uk_sys_dict_code\` (\`code\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '系统字典(全系统共用的枚举;读写走 trpc.dict)'`,
	},
	{
		name: "sys_para",
		ddl: `create table if not exists \`sys_para\` (
			\`para_key\` varchar(64) collate utf8mb4_unicode_ci not null,
			\`para_value\` text collate utf8mb4_unicode_ci not null,
			\`para_type\` tinyint not null,
			\`para_group\` varchar(32) collate utf8mb4_unicode_ci default null,
			\`status\` tinyint not null default 1,
			\`remark\` varchar(255) collate utf8mb4_unicode_ci default null,
			\`editable\` tinyint not null default 1,
			\`created_at\` datetime default current_timestamp,
			\`updated_at\` datetime default current_timestamp on update current_timestamp,
			\`deleted_at\` datetime default null,
			primary key (\`para_key\`),
			key \`idx_para_group\` (\`para_group\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '系统参数(系统设置 ▸ 参数管理)'`,
	},
	{
		name: "sys_tag",
		ddl: `create table if not exists \`sys_tag\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`parent_id\` varchar(32) collate utf8mb4_unicode_ci default null,
			\`label\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`value\` varchar(32) collate utf8mb4_unicode_ci default null,
			\`desc\` text collate utf8mb4_unicode_ci default null,
			\`sort\` int not null default 0,
			\`created_at\` datetime not null default current_timestamp,
			\`updated_at\` datetime not null default current_timestamp on update current_timestamp,
			\`deleted_at\` datetime default null,
			primary key (\`id\`),
			key \`idx_sys_tag_parent_sort\` (\`parent_id\`, \`sort\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '标签树(维度 = 一级节点,标签 = 叶子)'`,
	},
	{
		name: "sys_tag_relation",
		ddl: `create table if not exists \`sys_tag_relation\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`tag_id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`obj_id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`obj_type\` tinyint not null,
			\`created_at\` datetime not null default current_timestamp,
			primary key (\`id\`),
			unique key \`uk_tag_rel_unique\` (\`tag_id\`, \`obj_type\`, \`obj_id\`),
			key \`idx_tag_rel_tag\` (\`tag_id\`),
			key \`idx_tag_rel_obj\` (\`obj_type\`, \`obj_id\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '标签与业务对象的关联(多态多对多)'`,
	},
	// ── 认证四表(Better Auth 内核;「形状」见 src/db/data-base-schema.ts)────────────
	// auth 是系统内部服务,所以和上面一样吃 sys_ 前缀、同样由本脚本维护(不进 drizzle 迁移)。
	// ⚠️ 前缀去掉之后 better-auth 就找不到模型了 —— 它按 `src/lib/auth.ts` 传进去的**键名**找表。
	{
		name: "sys_user",
		ddl: `create table if not exists \`sys_user\` (
			\`id\` varchar(36) not null,
			\`name\` varchar(128) not null,
			\`email\` varchar(255) not null,
			\`phone\` varchar(32) default null,
			\`email_verified\` tinyint(1) not null default 0,
			\`image\` varchar(512) default null,
			\`created_at\` timestamp not null default current_timestamp,
			\`updated_at\` timestamp not null default current_timestamp on update current_timestamp,
			\`deleted_at\` datetime default null,
			primary key (\`id\`),
			unique key \`uk_sys_user_email\` (\`email\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "sys_session",
		ddl: `create table if not exists \`sys_session\` (
			\`id\` varchar(36) not null,
			\`expires_at\` timestamp not null,
			\`token\` varchar(255) not null,
			\`ip_address\` text,
			\`user_agent\` text,
			\`user_id\` varchar(36) not null,
			\`created_at\` timestamp not null default current_timestamp,
			\`updated_at\` timestamp not null default current_timestamp on update current_timestamp,
			primary key (\`id\`),
			unique key \`uk_sys_session_token\` (\`token\`),
			key \`idx_sys_session_user\` (\`user_id\`),
			constraint \`fk_sys_session_user\` foreign key (\`user_id\`) references \`sys_user\` (\`id\`) on delete cascade
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "sys_account",
		ddl: `create table if not exists \`sys_account\` (
			\`id\` varchar(36) not null,
			\`account_id\` varchar(255) not null,
			\`provider_id\` varchar(64) not null,
			\`user_id\` varchar(36) not null,
			\`access_token\` text,
			\`refresh_token\` text,
			\`id_token\` text,
			\`access_token_expires_at\` timestamp null default null,
			\`refresh_token_expires_at\` timestamp null default null,
			\`scope\` varchar(255) default null,
			\`password\` text,
			\`created_at\` timestamp not null default current_timestamp,
			\`updated_at\` timestamp not null default current_timestamp on update current_timestamp,
			primary key (\`id\`),
			unique key \`uk_sys_account_provider\` (\`provider_id\`, \`account_id\`),
			key \`idx_sys_account_user\` (\`user_id\`),
			constraint \`fk_sys_account_user\` foreign key (\`user_id\`) references \`sys_user\` (\`id\`) on delete cascade
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "sys_verification",
		ddl: `create table if not exists \`sys_verification\` (
			\`id\` varchar(36) not null,
			\`identifier\` varchar(255) not null,
			\`value\` text not null,
			\`expires_at\` timestamp not null,
			\`created_at\` timestamp not null default current_timestamp,
			\`updated_at\` timestamp not null default current_timestamp on update current_timestamp,
			primary key (\`id\`),
			key \`idx_sys_verification_identifier\` (\`identifier\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	// ── 登录风控(失败计数 + 锁定;m23422 风格的连续失败 → 锁定表)────────────
	// 见 src/lib/auth-lockout.ts 的阈值(默认 5 次失败锁 15 分钟)。
	{
		name: "sys_account_lockout",
		ddl: `create table if not exists \`sys_account_lockout\` (
			\`email\` varchar(255) not null,
			\`failed_attempts\` int not null default 0,
			\`locked_until\` timestamp null,
			\`last_failed_at\` timestamp null,
			\`last_failed_ip\` varchar(64) null,
			primary key (\`email\`),
			key \`idx_sys_account_lockout_until\` (\`locked_until\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	// ── 限流计数(better-auth secondaryStorage 落地;A1)────────────────
	// 配合 src/lib/rate-limit-storage.ts,实现跨进程 / 多副本的 IP 限流。
	// 列:value 用来存 session cache 等 KV 数据(BA secondaryStorage 的另一种用途);
	//      count 用来存限流计数;两套逻辑都靠 expires_at 控制生命周期。
	{
		name: "sys_rate_limit",
		ddl: `create table if not exists \`sys_rate_limit\` (
			\`key\` varchar(191) not null,
			\`count\` int not null default 0,
			\`value\` text null,
			\`expires_at\` timestamp null,
			primary key (\`key\`),
			key \`idx_sys_rate_limit_expires\` (\`expires_at\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	// ── 外链访客令牌(用户管理 ▸ 访客管理;机制见 doc/外链分享.md)────────────
	// 凭证表硬删(无 deleted_at,与 sys_rate_limit 同档,见 lib/soft-delete.ts 的运维表口径)。
	{
		name: "sys_share_token",
		ddl: `create table if not exists \`sys_share_token\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`token\` varchar(64) collate utf8mb4_unicode_ci not null,
			\`remark\` varchar(255) collate utf8mb4_unicode_ci not null default '',
			\`allowed_paths\` text collate utf8mb4_unicode_ci not null,
			\`expires_at\` datetime default null,
			\`enabled\` tinyint not null default 1,
			\`created_at\` datetime not null default current_timestamp,
			\`updated_at\` datetime not null default current_timestamp on update current_timestamp,
			primary key (\`id\`),
			unique key \`uk_sys_share_token\` (\`token\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '外链访客令牌(用户管理 ▸ 访客管理;见 doc/外链分享.md)'`,
	},
	// ── 权限四表(部门 / 角色;形状与理由见 src/db/data-base-schema.ts)──────────
	{
		name: "sys_dept",
		ddl: `create table if not exists \`sys_dept\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`parent_id\` varchar(32) collate utf8mb4_unicode_ci default null,
			\`name\` varchar(64) collate utf8mb4_unicode_ci not null,
			\`sort\` int not null default 0,
			\`status\` tinyint not null default 1,
			\`remark\` varchar(255) collate utf8mb4_unicode_ci default null,
			\`created_at\` datetime not null default current_timestamp,
			\`updated_at\` datetime not null default current_timestamp on update current_timestamp,
			\`deleted_at\` datetime default null,
			primary key (\`id\`),
			key \`idx_sys_department_parent_sort\` (\`parent_id\`, \`sort\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '部门树'`,
	},
	{
		name: "sys_role",
		ddl: `create table if not exists \`sys_role\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`name\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`sort\` int not null default 0,
			\`status\` tinyint not null default 1,
			\`remark\` varchar(255) collate utf8mb4_unicode_ci default null,
			\`created_at\` datetime not null default current_timestamp,
			\`updated_at\` datetime not null default current_timestamp on update current_timestamp,
			\`deleted_at\` datetime default null,
			primary key (\`id\`),
			unique key \`uk_sys_role_name\` (\`name\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '角色(全局定义;谁有哪些角色见 sys_casbin_rule 的 g 行)'`,
	},
	{
		name: "sys_user_dept",
		ddl: `create table if not exists \`sys_user_dept\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`department_id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`user_id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`created_at\` datetime not null default current_timestamp,
			primary key (\`id\`),
			unique key \`uk_sys_dm_unique\` (\`department_id\`, \`user_id\`),
			key \`idx_sys_dm_user\` (\`user_id\`),
			constraint \`fk_sys_dm_department\` foreign key (\`department_id\`) references \`sys_dept\` (\`id\`) on delete cascade,
			constraint \`fk_sys_dm_user\` foreign key (\`user_id\`) references \`sys_user\` (\`id\`) on delete cascade
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '部门成员(谁在哪个部门;角色是全局的,见 sys_casbin_rule 的 g 行)'`,
	},
	{
		name: "sys_casbin_rule",
		ddl: `create table if not exists \`sys_casbin_rule\` (
			\`id\` varchar(32) collate utf8mb4_unicode_ci not null,
			\`ptype\` varchar(8) collate utf8mb4_unicode_ci not null,
			\`v0\` varchar(80) collate utf8mb4_unicode_ci not null,
			\`v1\` varchar(128) collate utf8mb4_unicode_ci not null,
			\`v2\` varchar(16) collate utf8mb4_unicode_ci not null default '',
			\`created_at\` datetime not null default current_timestamp,
			\`updated_at\` datetime not null default current_timestamp on update current_timestamp,
			primary key (\`id\`),
			unique key \`uk_sys_casbin_rule\` (\`ptype\`, \`v0\`, \`v1\`, \`v2\`),
			key \`idx_sys_casbin_rule_v0\` (\`ptype\`, \`v0\`),
			key \`idx_sys_casbin_rule_v1\` (\`ptype\`, \`v1\`)
		) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '功能权限策略(Casbin;判定与存储同一处,见 src/lib/casbin.ts)'`,
	},
	/** 文件元数据(字节存 MinIO;见 doc/文件管理.md) */
	{
		name: "sys_file",
		ddl: `create table if not exists \`sys_file\` (
      \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
      \`bucket\` varchar(64) collate utf8mb4_unicode_ci not null,
      \`object_key\` varchar(512) collate utf8mb4_unicode_ci not null,
      \`origin_name\` varchar(255) collate utf8mb4_unicode_ci not null,
      \`ext\` varchar(16) collate utf8mb4_unicode_ci default null,
      \`content_type\` varchar(128) collate utf8mb4_unicode_ci default null,
      \`size\` bigint not null default 0,
      \`hash\` char(64) collate utf8mb4_unicode_ci default null,
      \`uploader_id\` varchar(36) collate utf8mb4_unicode_ci default null,
      \`status\` tinyint not null default 0,
      \`created_at\` datetime not null default current_timestamp,
      \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
      primary key (\`id\`),
      unique key \`uk_sys_file_object\` (\`bucket\`, \`object_key\`),
      key \`idx_sys_file_status\` (\`status\`, \`created_at\`),
      key \`idx_sys_file_hash\` (\`hash\`)
    ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '文件元数据(字节存 MinIO,见 doc/文件管理.md)'`,
	},
	/** 审计日志(谁在什么时候对什么做了什么;只增不改,见 doc/审计日志.md) */
	{
		name: "sys_log",
		ddl: `create table if not exists \`sys_log\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`trace_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`path\` varchar(64) collate utf8mb4_unicode_ci not null,
    \`label\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`type\` varchar(16) collate utf8mb4_unicode_ci default null,
    \`operator_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`operator_name\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`ip\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`target\` varchar(255) collate utf8mb4_unicode_ci default null,
    \`status\` tinyint not null default 1,
    \`error_code\` varchar(48) collate utf8mb4_unicode_ci default null,
    \`error_message\` varchar(255) collate utf8mb4_unicode_ci default null,
    \`input\` text,
    \`duration_ms\` int default null,
    \`created_at\` datetime not null default current_timestamp,
    primary key (\`id\`),
    key \`idx_sys_log_time\` (\`created_at\`),
    key \`idx_sys_log_operator\` (\`operator_id\`, \`created_at\`),
    key \`idx_sys_log_path\` (\`path\`, \`created_at\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '审计日志(只增不改;见 doc/审计日志.md)'`,
	},
	{
		name: "sys_notification",
		ddl: `create table if not exists \`sys_notification\` (
    \`id\` varchar(32) not null primary key, \`type\` varchar(64) not null, \`source_type\` varchar(64), \`source_id\` varchar(32), \`title\` varchar(128) not null, \`content\` text, \`path\` varchar(255) default null, \`level\` varchar(16) not null default 'info', \`operator_id\` varchar(36) default null, \`dedupe_key\` varchar(191) not null, \`created_at\` datetime not null,
    unique key \`uk_notification_dedupe\` (\`dedupe_key\`),
    key \`idx_notification_source\` (\`source_type\`, \`source_id\`, \`type\`, \`created_at\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "sys_notification_delivery",
		ddl: `create table if not exists \`sys_notification_delivery\` (
    \`id\` varchar(32) not null primary key, \`notification_id\` varchar(32) not null, \`recipient_id\` varchar(36) not null, \`channel\` varchar(16) not null, \`target\` varchar(255), \`status\` varchar(16) not null, \`read_at\` datetime, \`attempts\` int not null default 0, \`next_attempt_at\` datetime, \`locked_until\` datetime, \`lock_token\` varchar(32), \`provider_message_id\` varchar(255), \`sent_at\` datetime, \`last_error\` text, \`created_at\` datetime not null, \`updated_at\` datetime not null,
    unique key \`uk_notification_recipient_channel\` (\`notification_id\`,\`recipient_id\`,\`channel\`),
    key \`idx_delivery_recipient\` (\`recipient_id\`,\`channel\`,\`read_at\`,\`created_at\`),
    key \`idx_delivery_pending\` (\`status\`,\`next_attempt_at\`,\`locked_until\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "sys_notification_attempt",
		ddl: `create table if not exists \`sys_notification_attempt\` (
    \`id\` varchar(32) not null primary key, \`delivery_id\` varchar(32) not null, \`attempt_no\` int not null, \`status\` varchar(16) not null, \`provider\` varchar(64), \`error\` text, \`started_at\` datetime not null, \`finished_at\` datetime,
    unique key \`uk_delivery_attempt\` (\`delivery_id\`,\`attempt_no\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "sys_scheduled_job",
		ddl: `create table if not exists \`sys_scheduled_job\` (
    \`id\` varchar(32) not null primary key, \`name\` varchar(128) not null, \`handler\` varchar(128) not null, \`interval_seconds\` int not null, \`cron_expression\` varchar(128) default null, \`timezone\` varchar(64) not null default 'UTC', \`timeout_seconds\` int not null default 60, \`max_attempts\` int not null default 3, \`retry_delay_seconds\` int not null default 30, \`enabled\` tinyint(1) not null default 1, \`next_run_at\` datetime not null, \`locked_until\` datetime, \`lock_token\` varchar(32), \`attempts\` int not null default 0, \`created_at\` datetime not null, \`updated_at\` datetime not null,
    unique key \`uk_scheduled_job_name\` (\`name\`),
    key \`idx_job_due\` (\`enabled\`,\`next_run_at\`,\`locked_until\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "sys_job_execution",
		ddl: `create table if not exists \`sys_job_execution\` (
    \`id\` varchar(32) not null primary key, \`job_id\` varchar(32) not null, \`started_at\` datetime not null, \`finished_at\` datetime, \`status\` varchar(16) not null, \`error\` text, \`duration_ms\` int,
    key \`idx_execution_job\` (\`job_id\`,\`started_at\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	/** Demo:综合网格履职(见 doc/测试数据/README.md) */
	{
		name: "demo_grid",
		ddl: `create table if not exists \`demo_grid\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`name\` varchar(64) collate utf8mb4_unicode_ci not null,
    \`town_name\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`town_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`owner_name\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`owner_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`duty\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`remark\` varchar(255) collate utf8mb4_unicode_ci default null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    \`deleted_at\` datetime default null,
    primary key (\`id\`),
    key \`idx_demo_grid_town\` (\`town_id\`),
    key \`idx_demo_grid_owner\` (\`owner_id\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = 'Demo:综合网格履职'`,
	},
	/**
	 * 数据权限:**规则**(谁看得到哪些行,见 `src/lib/data-scope.ts`)。
	 *
	 * 合法形状只有三种(`lib/data-scope-spec.ts` 的 `validatePolicyCombo()` 是唯一实现):
	 *  - `column` / `plugin_key` 都不填 = 整类可见;
	 *  - `column` + `plugin_key`(插件填了域 = 「给值」)= `<column> in 插件(我)`;
	 *  - `plugin_key`(插件填了资源表 = 「给行」,不填 column)= `<主键> in 插件(我, 资源)`。
	 *
	 * m23422 起插件那句读作 `<column> in 插件(我).value_key` —— 规则多一列 `value_key`,
	 * 说"从插件输出的每行里取哪个 key 的值";留空 = 老规则,按 `<column>` 推断。
	 */
	{
		name: "sys_data_policy",
		ddl: `create table if not exists \`sys_data_policy\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`status\` tinyint not null default 1,
    \`subject\` varchar(48) collate utf8mb4_unicode_ci not null,
    \`resource\` varchar(64) collate utf8mb4_unicode_ci not null,
    \`column\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`value_key\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`plugin_key\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`remark\` varchar(255) collate utf8mb4_unicode_ci default null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    \`deleted_at\` datetime default null,
    primary key (\`id\`),
    key \`idx_sys_data_policy_resource\` (\`resource\`, \`status\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '数据权限规则(谁看得到哪些行,见 src/lib/data-scope.ts)'`,
	},
	/**
	 * 数据权限:**值域插件登记**(见 `src/lib/data-scope-plugins.ts`)。
	 *
	 * **v2(m20034)起**:这张表登记的**只能是「指定清单」(fixed)类**插件。
	 * 用户在表单里**逐行手填** `[{key, value}]`,存进 `output_values` json 列;
	 * 函数体(`fn` / `code`)已删——那是地基内置插件的事,在 `lib/data-scope-plugins.ts` 的代码里:
	 * `self` / `my_departments` / `my_dept_ancestors` / `my_street` 四个。
	 * 引擎按 `output_values` 拼 SQL 的 `in (...)`,再丢到规则的 `column` 列上去比
	 * —— 「值」是**插件的属性**,不是规则的属性。
	 */
	{
		name: "sys_data_plugin",
		ddl: `create table if not exists \`sys_data_plugin\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`plugin_key\` varchar(64) collate utf8mb4_unicode_ci not null,
    \`label\` varchar(64) collate utf8mb4_unicode_ci not null,
    \`output_values\` json default null,
    \`status\` tinyint not null default 1,
    \`remark\` varchar(255) collate utf8mb4_unicode_ci default null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    \`deleted_at\` datetime default null,
    primary key (\`id\`),
    unique key \`uk_sys_data_plugin_key\` (\`plugin_key\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '数据权限值域插件登记(v2 起:只能登记指定清单(由用户编辑 output_values);函数体走内置,见 src/lib/data-scope-plugins.ts)'`,
	},
	// ── 任务闭环(task-close):状态图 / 任务本体 / 外挂动作(三张不走 drizzle 迁移;理由见 data-base-schema.ts 的头注释)
	// ── 任务闭环(tc_close):状态图 / 任务本体 / 外挂动作(三张不进 drizzle 迁移;理由见 data-base-schema.ts 头注释)
	{
		name: "tc_report_template",
		ddl: `create table if not exists \`tc_report_template\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`name\` varchar(255) collate utf8mb4_unicode_ci not null,
    \`creator_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`payload\` json default null,
    \`shared\` tinyint not null default 0,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    \`deleted_at\` datetime default null,
    primary key (\`id\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '填报模板(单版本:编辑即覆盖 payload;shared=1 全员可见)'`,
	},
	{
		name: "tc_task_report",
		ddl: `create table if not exists \`tc_task_report\` (
    \`id\` varchar(32) not null,
    \`task_id\` varchar(32) not null,
    \`draft\` json default null,
    \`synced\` json default null,
    \`revision\` int not null default 0,
    \`created_at\` datetime default current_timestamp,
    \`updated_at\` datetime default current_timestamp,
    primary key (\`id\`),
    unique key \`uk_task_report_task\` (\`task_id\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "tc_workflow",
		ddl: `create table if not exists \`tc_workflow\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`payload\` json not null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime(3) not null default current_timestamp(3) on update current_timestamp(3),
    \`deleted_at\` datetime default null,
    primary key (\`id\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '状态图模板(tc_close 模块:payload 装整套 statuses/initial/edges 定义)'`,
	},
	{
		name: "tc_task",
		ddl: `create table if not exists \`tc_task\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`name\` varchar(255) collate utf8mb4_unicode_ci not null,
    \`description\` text collate utf8mb4_unicode_ci default null,
    \`flow_status\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`creator_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`executor_id\` varchar(36) collate utf8mb4_unicode_ci default null,
    \`due_at\` datetime default null,
    \`priority\` tinyint default null,
    \`payload\` json not null,
    \`parent_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`deleted_at\` datetime default null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime(3) not null default current_timestamp(3) on update current_timestamp(3),
    primary key (\`id\`),
    key \`idx_task_status_created\` (\`flow_status\`, \`created_at\`),
    key \`idx_task_creator_status\` (\`creator_id\`, \`flow_status\`),
    key \`idx_task_parent\` (\`parent_id\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '任务本体(tc_close 模块:payload 一列装四样 = 内容区 + 状态图快照 workflow + 提醒规则 reminders + 填报绑定 report;软删走 deleted_at)'`,
	},
	{
		name: "tc_task_reminder",
		ddl: `create table if not exists \`tc_task_reminder\` (
    \`id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`task_id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`action_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`recipient_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`kind\` varchar(20) collate utf8mb4_unicode_ci not null,
    \`offset_minutes\` int not null,
    \`channels\` json not null,
    \`scheduled_at\` datetime not null,
    \`status\` varchar(20) collate utf8mb4_unicode_ci not null,
    \`event_key\` varchar(191) collate utf8mb4_unicode_ci not null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    primary key (\`id\`),
    unique key \`uk_task_reminder_event\` (\`event_key\`),
    key \`idx_task_reminder_due\` (\`status\`, \`scheduled_at\`),
    key \`idx_task_reminder_task\` (\`task_id\`, \`status\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci`,
	},
	{
		name: "tc_action",
		ddl: `create table if not exists \`tc_action\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`task_id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`root_action_id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`parent_action_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`is_locking\` tinyint(1) not null,
    \`from_status\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`to_status\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`sequence\` int not null,
    \`creator_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`assignee_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`status\` varchar(16) collate utf8mb4_unicode_ci not null,
    \`viewed_at\` datetime default null,
    \`activated_at\` datetime default null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    primary key (\`id\`),
    key \`idx_action_task_root\` (\`task_id\`, \`root_action_id\`, \`sequence\`),
    key \`idx_action_assignee_status\` (\`assignee_id\`, \`status\`),
    key \`idx_action_parent\` (\`parent_action_id\`),
    key \`idx_action_unviewed\` (\`status\`, \`viewed_at\`, \`activated_at\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '外挂动作(tc_close 模块:审批/征询/监督同一种模式)'`,
	},
	// ── tc_close:任务-参与人关系(参与者集合;creator/executor 是 tc_task 的列)
	{
		name: "tc_member",
		ddl: `create table if not exists \`tc_member\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`task_id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`user_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    primary key (\`id\`),
    unique key \`uk_member_unique\` (\`task_id\`, \`user_id\`),
    key \`idx_member_user\` (\`user_id\`),
    key \`idx_member_task\` (\`task_id\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '任务-参与人关系(tc_close 模块:参与者集合,一人一行;creator 是 tc_task.creator_id、executor 是 tc_task.executor_id,都不入此表)'`,
	},
	// ── tc_close:任务评论(文字 + 附件;附件复用 sys_file)
	{
		name: "tc_comment",
		ddl: `create table if not exists \`tc_comment\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`task_id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`author_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`content\` text collate utf8mb4_unicode_ci not null,
    \`attachments\` json default null,
    \`deleted_at\` datetime default null,
    \`created_at\` datetime not null default current_timestamp,
    \`updated_at\` datetime not null default current_timestamp on update current_timestamp,
    primary key (\`id\`),
    key \`idx_comment_task_created\` (\`task_id\`, \`created_at\`),
    key \`idx_comment_author\` (\`author_id\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '任务评论(tc_close 模块:content 文字 + attachments JSON 存 sys_file.id 数组)'`,
	},
	// ── tc_close:活动日志(只增不改;在**业务同一个事务**里写)
	{
		name: "tc_log",
		ddl: `create table if not exists \`tc_log\` (
    \`id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`task_id\` varchar(32) collate utf8mb4_unicode_ci not null,
    \`event\` varchar(48) collate utf8mb4_unicode_ci not null,
    \`from_status\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`to_status\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`target_id\` varchar(32) collate utf8mb4_unicode_ci default null,
    \`actor_id\` varchar(36) collate utf8mb4_unicode_ci not null,
    \`actor_name\` varchar(64) collate utf8mb4_unicode_ci default null,
    \`detail\` json default null,
    \`created_at\` datetime(3) not null default current_timestamp(3),
    primary key (\`id\`),
    key \`idx_log_task_created\` (\`task_id\`, \`created_at\`),
    key \`idx_log_task_event\` (\`task_id\`, \`event\`, \`created_at\`),
    key \`idx_log_actor\` (\`actor_id\`, \`created_at\`),
    key \`idx_log_target\` (\`target_id\`, \`created_at\`)
  ) engine = InnoDB default charset = utf8mb4 collate = utf8mb4_unicode_ci comment = '任务闭环活动日志(tc_close 模块:只增不改;from/to_status 是事件前后的任务状态,没动就是 NULL;由 resolver 在同一事务里写)'`,
	},
];

/**
 * **老库改表名** —— 必须跑在**建表之前**,否则必然失效:
 * `create table if not exists` 会先把**新名字**那张空表建出来,接着改名就会看到「新旧两张表同时存在」
 * 而不敢合并 —— 数据留在旧表里、新表空着,而且**每次执行都重复这一幕**。
 * 先改名再建表:老库把旧表搬成新名(`rename table`,数据原样保留),随后建表只是"已存在"。
 *
 * `create table if not exists` 只认新名字,**老库里还叫旧名的表它管不着**,所以才需要这张登记表。
 * 幂等(旧名不在 → 跳过;新旧同时存在 → 跳过并要求人工确认,不自动合并)。
 */
const TABLE_RENAMES: Array<{ from: string; to: string }> = [
	{ from: "sys_department", to: "sys_dept" },
	{ from: "sys_department_member", to: "sys_user_dept" },
	// 功能权限策略表改名:补上 `sys_` 前缀 —— 这个前缀在本仓库就是「系统表、不进 drizzle 迁移」的标记,
	// 它是唯一一张漏了的。Casbin 官方 SQL adapter 习惯叫 `casbin_rule`,但我们用的是自写 adapter
	// (见 `lib/casbin.ts`),那条惯例换不来任何东西。
	{ from: "casbin_rule", to: "sys_casbin_rule" },
];

for (const rename of TABLE_RENAMES) {
	const present = (
		await db.execute(sql`select table_name as name from information_schema.tables where table_schema = database()`)
	)[0] as unknown as Array<{ name: string }>;
	const names = new Set(present.map((row) => row.name));
	if (!names.has(rename.from)) {
		console.log(`· ${rename.from} 不存在(已是新名或新库),跳过`);
		continue;
	}
	if (names.has(rename.to)) {
		console.log(`· ${rename.from} 与 ${rename.to} 同时存在 —— 不自动合并,请人工确认后处理`);
		continue;
	}
	await db.execute(sql.raw(`rename table \`${rename.from}\` to \`${rename.to}\``));
	console.log(`✓ 表改名 ${rename.from} → ${rename.to}`);
}

// 快照取在改名**之后** —— 否则刚搬过去的表会被报成「✓ 新建」(它此前的名字不在这份名单里)。
const before = new Set(
	((await db.execute(sql`show tables`))[0] as unknown as Array<Record<string, unknown>>).map((row) =>
		String(Object.values(row)[0]),
	),
);

for (const table of TABLES) {
	await db.execute(sql.raw(table.ddl));
	const created = !before.has(table.name);
	console.log(`${created ? "✓ 新建" : "· 已存在"} ${table.name}`);
}

/**
 * **老库补列** —— `create table if not exists` **不会**给已存在的表加列。
 * 往 `data-base-schema.ts` 加列之后,必须在这里登记一条,老库(以及已经有了 sys_session 的环境)才能跟上。
 * 幂等:列已存在就跳过。
 */
const COLUMN_UPGRADES: Array<{ table: string; column: string; ddl: string }> = [
	{ table: "sys_file", column: "uploader_id", ddl: "varchar(36) collate utf8mb4_unicode_ci default null" },
	{ table: "sys_scheduled_job", column: "cron_expression", ddl: "varchar(128) default null" },
	{ table: "sys_scheduled_job", column: "timezone", ddl: "varchar(64) not null default 'UTC'" },
	{ table: "sys_user", column: "phone", ddl: "varchar(32) default null" },
	{ table: "sys_scheduled_job", column: "timeout_seconds", ddl: "int not null default 60" },
	{ table: "sys_scheduled_job", column: "max_attempts", ddl: "int not null default 3" },
	{ table: "sys_scheduled_job", column: "retry_delay_seconds", ddl: "int not null default 30" },
	{ table: "tc_action", column: "viewed_at", ddl: "datetime default null" },
	{ table: "tc_action", column: "activated_at", ddl: "datetime default null" },
	{ table: "tc_task", column: "priority", ddl: "tinyint default null" },
	{ table: "sys_notification", column: "path", ddl: "varchar(255) default null" },
	{ table: "sys_notification", column: "level", ddl: "varchar(16) not null default 'info'" },
	{ table: "sys_notification", column: "operator_id", ddl: "varchar(36) default null" },
	{
		table: "sys_menu",
		column: "type",
		ddl: "tinyint not null default 2",
	},
	{
		table: "sys_menu",
		column: "perm",
		ddl: "varchar(64) collate utf8mb4_unicode_ci default null",
	},
	// 数据权限 v2 (m20034):「输出值」搬到 plugin.output_values(原 plugin.fn / rule.params 已删)
	{
		table: "sys_data_plugin",
		column: "output_values",
		ddl: "json default null",
	},
	// 数据权限 m23422:规则多一列「从插件输出行里取哪个 key」
	{
		table: "sys_data_policy",
		column: "value_key",
		ddl: "varchar(64) collate utf8mb4_unicode_ci default null",
	},
	// 统一软删 (m27126 #9):业务表补 `deleted_at`(sys_file 已有 status=2 行级软删,不叠这一列)
	{
		table: "sys_menu",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	// 父子任务(批次退役):parent_id 指向父任务(report 已并入 payload.report,不再单独成列)
	{
		table: "tc_task",
		column: "parent_id",
		ddl: "varchar(32) collate utf8mb4_unicode_ci default null",
	},
	// 执行人下沉到任务列(原 tc_member.role=executor);两个单例(creator/executor)都由列保证唯一
	{
		table: "tc_task",
		column: "executor_id",
		ddl: "varchar(32) collate utf8mb4_unicode_ci default null",
	},
	// 填报「一表两槽」:draft = 工作稿,synced = 提交给父任务的那一版
	{
		table: "tc_task_report",
		column: "synced",
		ddl: "json default null",
	},
	// 填报模板合并版本表:schema → payload(结构搬进模板行)+ shared 可见性标志
	{
		table: "tc_report_template",
		column: "payload",
		ddl: "json default null",
	},
	{
		table: "tc_report_template",
		column: "shared",
		ddl: "tinyint not null default 0",
	},
	{
		table: "tc_report_template",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_dict",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_para",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_tag",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_user",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_dept",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_role",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "demo_grid",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_data_policy",
		column: "deleted_at",
		ddl: "datetime default null",
	},
	{
		table: "sys_data_plugin",
		column: "deleted_at",
		ddl: "datetime default null",
	},
];

for (const upgrade of COLUMN_UPGRADES) {
	const cols = (
		await db.execute(
			sql`select column_name as name from information_schema.columns where table_schema = database() and table_name = ${upgrade.table}`,
		)
	)[0] as unknown as Array<{ name: string }>;
	if (cols.length === 0) {
		console.log(`· ${upgrade.table} 表不存在,跳过补列`);
		continue;
	}
	if (cols.some((row) => row.name === upgrade.column)) {
		console.log(`· ${upgrade.table}.${upgrade.column} 已存在,跳过`);
		continue;
	}
	await db.execute(sql.raw(`alter table \`${upgrade.table}\` add column \`${upgrade.column}\` ${upgrade.ddl}`));
	console.log(`✓ ${upgrade.table} 补列 ${upgrade.column}`);
}

// 任务批次迁移开始
/**
 * **填报批次退役** —— 版本表已并入模板(上一轮已删),批次两张表一并删除:
 * `tc_report_batch` / `tc_report_batch_task` 是过程性簿记,不迁移;开发库删掉重来。
 */
{
	const batchTables = (await db.execute(sql`show tables like 'tc_report_batch%'`))[0] as unknown as Array<
		Record<string, unknown>
	>;
	if (batchTables.length > 0) {
		await db.execute(sql`drop table \`tc_report_batch_task\`, \`tc_report_batch\``);
		console.log(`✓ 已删除 tc_report_batch / tc_report_batch_task(批次概念退役,数据规则并入建任务)`);
	}
}
// 任务批次迁移结束

/**
 * **老库改列型** —— `create table if not exists` 既不加列、也**不会**改已存在列的型。
 *
 * 与 `COLUMN_UPGRADES` 的分工:那个补**新列**,这个修**旧列的型**。什么时候需要:
 * 库里的型与 `data-base-schema.ts` / 上面的 DDL 对不上 —— 最典型的是 `sys_dict.items`:
 * 老库里是 `text`,而 schema 声明 `json(...)`。MySQL 驱动**只对真正的 json 列**做解析,
 * 声明成 `json()` 却落在 `text` 列上,读出来是**字符串**而不是数组 —— `items.length` 成了字符个数,
 * 字典下拉会在运行时炸(测试里表现为 `actual: 53, expected: 2`)。
 *
 * 幂等:`data_type` 已是目标型就跳过。注意改型前库里必须都是合法 JSON,否则 MySQL 会拒绝。
 */
const COLUMN_TYPE_FIXES: Array<{ table: string; column: string; type: string; ddl: string }> = [
	{
		table: "sys_dict",
		column: "items",
		type: "json",
		ddl: "json default null",
	},
];

for (const fix of COLUMN_TYPE_FIXES) {
	const cols = (
		await db.execute(
			sql`select data_type as type from information_schema.columns
				where table_schema = database() and table_name = ${fix.table} and column_name = ${fix.column}`,
		)
	)[0] as unknown as Array<{ type: string }>;
	const current = cols[0]?.type;
	if (current === undefined) {
		console.log(`· ${fix.table}.${fix.column} 不存在,跳过`);
		continue;
	}
	if (current === fix.type) {
		console.log(`· ${fix.table}.${fix.column} 已是 ${fix.type},跳过`);
		continue;
	}
	await db.execute(sql.raw(`alter table \`${fix.table}\` modify column \`${fix.column}\` ${fix.ddl}`));
	console.log(`✓ ${fix.table}.${fix.column} 列型 ${current} → ${fix.type}`);
}

/**
 * **老库收窄 varchar** —— 列宽从 `191` 收到实际需要的长度。
 *
 * `191` 是 MySQL 老版本 `utf8mb4` 索引键上限(767 字节 ÷ 4)的兼容写法,现在早已不需要。
 * 项目里的 id 全是 `nanoid()`(21 字符),用户 id 对齐 `sys_user.id`(36)。
 * 收窄之后联合索引的键长小 6 倍,索引页与缓冲池压力同步下降。
 *
 * 幂等:按 `character_maximum_length` 判断,已经是目标宽度就跳过。
 * 数据原样保留 —— 只是把「允许的最大长度」改小,现有值(21 / 36 字符)远小于新上限。
 */
const VARCHAR_NARROWINGS: Array<{ table: string; column: string; length: number }> = [
	// 内部主键 / 外键(nanoid 21 字符)
	{ table: "tc_workflow", column: "id", length: 32 },
	{ table: "tc_task", column: "id", length: 32 },
	{ table: "tc_task", column: "parent_id", length: 32 },
	{ table: "tc_action", column: "id", length: 32 },
	{ table: "tc_action", column: "task_id", length: 32 },
	{ table: "tc_action", column: "root_action_id", length: 32 },
	{ table: "tc_action", column: "parent_action_id", length: 32 },
	{ table: "tc_member", column: "id", length: 32 },
	{ table: "tc_member", column: "task_id", length: 32 },
	{ table: "tc_task_report", column: "task_id", length: 32 },
	{ table: "tc_task_reminder", column: "task_id", length: 32 },
	{ table: "tc_task_reminder", column: "action_id", length: 32 },
	{ table: "tc_comment", column: "task_id", length: 32 },
	{ table: "tc_log", column: "task_id", length: 32 },
	{ table: "tc_log", column: "target_id", length: 32 },
	{ table: "tc_report_template", column: "id", length: 32 },
	{ table: "sys_notification", column: "source_id", length: 32 },
	// 用户 id(对齐 sys_user.id 的 36)
	{ table: "tc_task", column: "creator_id", length: 36 },
	{ table: "tc_task", column: "executor_id", length: 36 },
	{ table: "tc_action", column: "creator_id", length: 36 },
	{ table: "tc_action", column: "assignee_id", length: 36 },
	{ table: "tc_task_reminder", column: "recipient_id", length: 36 },
];

for (const narrow of VARCHAR_NARROWINGS) {
	const cols = (
		await db.execute(
			sql`select character_maximum_length as len from information_schema.columns
				where table_schema = database() and table_name = ${narrow.table} and column_name = ${narrow.column}`,
		)
	)[0] as unknown as Array<{ len: number | string | null }>;
	if (cols.length === 0) {
		console.log(`· ${narrow.table}.${narrow.column} 不存在,跳过`);
		continue;
	}
	const current = Number(cols[0]?.len ?? 0);
	if (current <= narrow.length) {
		console.log(`· ${narrow.table}.${narrow.column} 已是 varchar(${current}),跳过`);
		continue;
	}
	await db.execute(
		sql.raw(
			`alter table \`${narrow.table}\` modify column \`${narrow.column}\` varchar(${narrow.length}) collate utf8mb4_unicode_ci`,
		),
	);
	console.log(`✓ ${narrow.table}.${narrow.column} 收窄 varchar(${current}) → varchar(${narrow.length})`);
}

/**
 * **老库改列名** —— 字段被重命名时在这里登记一条。
 *
 * `column_rename` 用的也是 `ALTER TABLE ... CHANGE` 语法,MySQL 上它既能改列名、也能
 * 顺手改型 —— 数据原样保留(`new_type` 兼容时才安全,`TEXT` ↔ `TEXT` 没问题)。
 *
 * 幂等:`from` 列不在 + `to` 列已在 ⇒ 跳过(已经改过了)。
 */
const COLUMN_RENAMES: Array<{
	table: string;
	from: string;
	to: string;
	newType: string;
}> = [
	{
		table: "tc_task",
		from: "status",
		to: "flow_status",
		newType: "varchar(32) collate utf8mb4_unicode_ci not null",
	},
	{
		table: "tc_action",
		from: "created_id",
		to: "creator_id",
		newType: "varchar(32) collate utf8mb4_unicode_ci not null",
	},
	{
		table: "tc_action",
		from: "handle_id",
		to: "assignee_id",
		newType: "varchar(32) collate utf8mb4_unicode_ci not null",
	},
	{
		table: "tc_action",
		from: "serial_no",
		to: "root_action_id",
		newType: "varchar(32) collate utf8mb4_unicode_ci not null",
	},
	// 数据权限 v1.3 (m18228):`code` → `fn`(user:字段名是函数体,叫 fn 更贴切)
	{
		table: "sys_data_plugin",
		from: "code",
		to: "fn",
		newType: "text",
	},
];

for (const ren of COLUMN_RENAMES) {
	const cols = (
		await db.execute(
			sql`select column_name as name from information_schema.columns
				where table_schema = database() and table_name = ${ren.table}`,
		)
	)[0] as unknown as Array<{ name: string }>;
	const names = new Set(cols.map((c) => c.name));
	if (names.has(ren.to) && !names.has(ren.from)) {
		console.log(`· ${ren.table}.${ren.from} → ${ren.to} 已改过,跳过`);
		continue;
	}
	if (!names.has(ren.from)) {
		console.log(`· ${ren.table}.${ren.from} 不存在(可能新表),跳过`);
		continue;
	}
	if (names.has(ren.from) && names.has(ren.to)) {
		console.log(`· ${ren.table} 同时存在 ${ren.from} 和 ${ren.to},人工处理`);
		continue;
	}
	await db.execute(sql.raw(`alter table \`${ren.table}\` change column \`${ren.from}\` \`${ren.to}\` ${ren.newType}`));
	console.log(`✓ ${ren.table}.${ren.from} → ${ren.to}`);
}

/**
 * **老库删列** —— 列被合并 / 废弃时要在这里登记一条。不登记的话老库里那列会一直留着:
 * 它多半是 `not null` 而新代码不再写它,**下一次插入就会违反非空约束**(静默失败最烦人)。
 * 幂等:列不存在就跳过。MySQL 上一列若还挂在某个外键下,必须先删外键再删列。
 *
 * `rename`(从 `code` → `fn`)不在这里 —— 字段重命名归「老库改列名」管,
 * 见上面 `COLUMN_RENAMES` 那一段。`COLUMN_DROPS` 只管**真删**。
 */
const COLUMN_DROPS: Array<{ table: string; column: string; constraint?: string }> = [
	{ table: "sys_notification_delivery", column: "provider" },
	{ table: "sys_user_dept", column: "role_id", constraint: "fk_sys_dm_role" },
	// 菜单的「启用 / 停用」从来没人读(上下线走 visible,且带子树语义)—— 死列,删掉
	{ table: "sys_menu", column: "status" },
	// sys_para 的 id 是无意义代理键(主键是 para_key),界面上也只是显示一行短串 —— 删掉
	{ table: "sys_para", column: "id" },
	// 这两张表只增不改(标签关联行 / 部门成员)—— `updated_at` 永远等于 created_at,白列
	{ table: "sys_tag_relation", column: "updated_at" },
	{ table: "sys_user_dept", column: "updated_at" },
	// 通知的 path / level 升成真列之后,payload 只剩死写入(commentId / actionId / taskId 从没被读回);
	// 唯一有人读的 operatorId 也升了列 —— 整列删掉
	{ table: "sys_notification", column: "payload" },
	// 父任务视图是读时组合(composeRows),没有任何查询读「提交时刻」—— 死列
	{ table: "tc_task_report", column: "synced_at" },
	// 填报合并版本表:version_id 概念移除,模板引用统一走 tc_task.report.reportId
	{ table: "tc_task_report", column: "version_id" },
	{ table: "tc_task_report", column: "status" },
	{ table: "tc_member", column: "is_primary" },
	// 执行人不再是成员表的一种角色 —— 下沉到 tc_task.executor_id,该列废弃(删列后 UK 自动收成 (task_id,user_id))
	{ table: "tc_member", column: "role" },
	// 填报快照表退役:提交的那一版改存 tc_task_report.synced,指针列废弃
	{ table: "tc_task_report", column: "current_submission_id" },
	// 三列 JSON 合一:状态图快照 / 提醒规则搬进 tc_task.payload(先跑 scripts/migrate-task-payload.mjs 回填)
	{ table: "tc_task", column: "workflow" },
	{ table: "tc_task", column: "reminder_config" },
	// 填报绑定搬进 tc_task.payload.report(回填见下方「report 并入 payload」段)
	{ table: "tc_task", column: "report" },
	// 数据权限 v1.1:「给值 / 给行」不再是字段,改由 `domain` / `resource` 推导(`data-scope-spec.ts` 的 `producesOf()`)
	{ table: "sys_data_plugin", column: "produces" },
	// 数据权限 v1.2:插件只剩「一段函数体」一档,`declared`(登记取数)整档删掉 —— 这两列随之废弃
	{ table: "sys_data_plugin", column: "impl_kind" },
	{ table: "sys_data_plugin", column: "decl" },
	// 数据权限 v1.3 (m18228):user 明确「插件不需要域概念」 —— domain / resource 全砍;code → fn
	{ table: "sys_data_plugin", column: "domain" },
	{ table: "sys_data_plugin", column: "resource" },
	// 数据权限 v2 (m20034):user 明确「新建插件只允许指定清单(fixed)类」 —— 函数体那段(fn)不进库;
	// 「输出值」搬到 plugin.output_values,规则行的 params 删(规则不再带参数)。
	{ table: "sys_data_plugin", column: "fn" },
	{ table: "sys_data_policy", column: "params" },
];

// 执行人从 tc_member.role 迁到 tc_task.executor_id —— 必须在下面的删列之前跑(两列都在时才跑,幂等)
{
	const mbCols = (
		await db.execute(
			sql`select column_name as name from information_schema.columns where table_schema = database() and table_name = 'tc_member'`,
		)
	)[0] as unknown as Array<{ name: string }>;
	const tkCols = (
		await db.execute(
			sql`select column_name as name from information_schema.columns where table_schema = database() and table_name = 'tc_task'`,
		)
	)[0] as unknown as Array<{ name: string }>;
	if (mbCols.some((row) => row.name === "role") && tkCols.some((row) => row.name === "executor_id")) {
		await db.execute(
			sql`update tc_task t set t.executor_id = (select min(m.user_id) from tc_member m where m.task_id = t.id and m.role = 'executor') where t.executor_id is null`,
		);
		// 老库的唯一键是 (task_id, user_id, role) ⇒ 同一人可以在同一任务留两行(既执行人又参与者)。
		// 删掉 role 列后 UK 收成 (task_id, user_id),重复行会让 ALTER 直接失败(1062 Duplicate entry)。
		// 执行人已经上提到 tc_task.executor_id(不再入成员表),所以 executor 行可以安全删掉;参与者行留下。
		await db.execute(sql`delete from tc_member where role = 'executor'`);
		console.log("✓ tc_member.role=executor 回填到 tc_task.executor_id,并清理执行人行");
	}
}

// 旧快照表 → tc_task_report.synced(必须在删 current_submission_id 之前跑;表/列都在时才跑,幂等)
{
	const trCols = (
		await db.execute(
			sql`select column_name as name from information_schema.columns where table_schema = database() and table_name = 'tc_task_report'`,
		)
	)[0] as unknown as Array<{ name: string }>;
	const subTables = (
		await db.execute(
			sql`select table_name as name from information_schema.tables where table_schema = database() and table_name = 'tc_report_submission'`,
		)
	)[0] as unknown as Array<{ name: string }>;
	if (trCols.some((row) => row.name === "current_submission_id") && subTables.length > 0) {
		await db.execute(
			sql`update tc_task_report r join tc_report_submission s on s.id = r.current_submission_id set r.synced = s.payload where r.synced is null`,
		);
		console.log("✓ tc_report_submission 最新快照回填到 tc_task_report.synced");
	}
}

/**
 * **退役表** —— 无人读的历史表,直接删(幂等)。
 *
 * ⚠️ 必须排在上面那些「回填」之后:`tc_report_submission` 的最新快照要先搬进 `tc_task_report.synced` 才删。
 * 加表时写清「为什么没用了」,别让它变成第二张没人敢删的孤岛表。
 */
const RETIRED_TABLES: Array<{ table: string; why: string }> = [
	{ table: "tc_report_submission", why: "提交的那一版改存 tc_task_report.synced,不再保留历史版本" },
	{ table: "tc_content_revision", why: "任务说明改成就地编辑(审计走 tc_log),不可变修订表无人读" },
];
for (const retired of RETIRED_TABLES) {
	const tables = (await db.execute(sql`show tables like ${retired.table}`))[0] as unknown as Array<
		Record<string, unknown>
	>;
	if (tables.length > 0) {
		await db.execute(sql.raw(`drop table \`${retired.table}\``));
		console.log(`✓ 已删除 ${retired.table}(${retired.why})`);
	}
}

// tc_task.report → payload.report(必须在下面的删列之前跑;两列都在时才跑,幂等)
{
	const tkCols = (
		await db.execute(
			sql`select column_name as name from information_schema.columns where table_schema = database() and table_name = 'tc_task'`,
		)
	)[0] as unknown as Array<{ name: string }>;
	if (tkCols.some((row) => row.name === "report")) {
		await db.execute(
			sql`update tc_task set payload = json_set(payload, '$.report', report) where report is not null and json_extract(payload, '$.report') is null`,
		);
		console.log("✓ tc_task.report 并入 payload.report");
	}
}

// rowId 机制退役:清掉历史填报里的 `__rowId`(表格行不再有内部身份),并抹掉 payload.report.allocatedRowIds
{
	const rows = (
		await db.execute(
			sql`select id, draft, synced from tc_task_report
				where cast(draft as char) like '%"__rowId"%' or cast(synced as char) like '%"__rowId"%'`,
		)
	)[0] as unknown as Array<{ id: string; draft: unknown; synced: unknown }>;
	const strip = (value: unknown) =>
		Array.isArray(value)
			? value.map((row) =>
					row && typeof row === "object" && "__rowId" in row
						? Object.fromEntries(Object.entries(row).filter(([key]) => key !== "__rowId"))
						: row,
				)
			: value;
	for (const row of rows) {
		await db.execute(
			sql`update tc_task_report set draft = ${JSON.stringify(strip(row.draft))}, synced = ${JSON.stringify(strip(row.synced))} where id = ${row.id}`,
		);
	}
	if (rows.length) console.log(`✓ 清理了 ${rows.length} 条历史填报里的 __rowId`);
	await db.execute(
		sql`update tc_task set payload = json_remove(payload, '$.report.allocatedRowIds') where json_extract(payload, '$.report.allocatedRowIds') is not null`,
	);
}

for (const drop of COLUMN_DROPS) {
	const cols = (
		await db.execute(
			sql`select column_name as name from information_schema.columns where table_schema = database() and table_name = ${drop.table}`,
		)
	)[0] as unknown as Array<{ name: string }>;
	if (!cols.some((row) => row.name === drop.column)) {
		console.log(`· ${drop.table}.${drop.column} 不存在,跳过`);
		continue;
	}
	if (drop.constraint) {
		const fks = (
			await db.execute(
				sql`select constraint_name as name from information_schema.table_constraints
					where table_schema = database() and table_name = ${drop.table} and constraint_type = 'FOREIGN KEY'`,
			)
		)[0] as unknown as Array<{ name: string }>;
		if (fks.some((row) => row.name === drop.constraint)) {
			await db.execute(sql.raw(`alter table \`${drop.table}\` drop foreign key \`${drop.constraint}\``));
			console.log(`· ${drop.table} 先删外键 ${drop.constraint}`);
		}
	}
	await db.execute(sql.raw(`alter table \`${drop.table}\` drop column \`${drop.column}\``));
	console.log(`✓ ${drop.table} 删列 ${drop.column}`);
}

/**
 * 老库补索引 —— `create table if not exists` 不会给**已存在的表**加索引,
 * 所以新索引挂在既有表上时必须在这里登记,否则老库静默漏掉(只剩全表扫描)。
 *
 * 幂等:查 `information_schema.statistics`,已有同名索引就跳过。
 */
const INDEX_UPGRADES: Array<{ table: string; index: string; columns: string }> = [
	// Worker 每分钟扫到点的定时提醒(见 lib/task/scheduled-reminders.ts)
	{ table: "tc_action", index: "idx_action_unviewed", columns: "`status`, `viewed_at`, `activated_at`" },
	// 任务列表:「状态筛选 + 按创建时间排序」要盖住一段 —— 原来是只索引 status 的单列索引
	{ table: "tc_task", index: "idx_task_status_created", columns: "`flow_status`, `created_at`" },
	// 成员表去 role 后索引改名(老库原为 idx_member_user_role / idx_member_task_role)
	{ table: "tc_member", index: "idx_member_user", columns: "`user_id`" },
	{ table: "tc_member", index: "idx_member_task", columns: "`task_id`" },
];

for (const upgrade of INDEX_UPGRADES) {
	// 同名索引**列不一样**时要重建(老库里可能还是旧的单列版本)
	const idxs = (
		await db.execute(
			sql`select index_name as name, seq_in_index as seq, column_name as col
				from information_schema.statistics
				where table_schema = database() and table_name = ${upgrade.table}
				order by index_name, seq_in_index`,
		)
	)[0] as unknown as Array<{ name: string; seq: number; col: string }>;
	const want = upgrade.columns
		.split(",")
		.map((part) => part.trim().replace(/`/g, ""))
		.join(",");
	const have = idxs
		.filter((row) => row.name === upgrade.index)
		.sort((a, b) => a.seq - b.seq)
		.map((row) => row.col)
		.join(",");
	if (have === want) {
		console.log(`· ${upgrade.table}.${upgrade.index} 已存在,跳过`);
		continue;
	}
	if (have) {
		await db.execute(sql.raw(`alter table \`${upgrade.table}\` drop index \`${upgrade.index}\``));
		console.log(`· ${upgrade.table}.${upgrade.index} 列已变(${have} → ${want}),重建`);
	}
	await db.execute(sql.raw(`alter table \`${upgrade.table}\` add index \`${upgrade.index}\` (${upgrade.columns})`));
	console.log(`✓ ${upgrade.table} 补索引 ${upgrade.index}`);
}

/**
 * 真删索引 —— 和列一起在 demo_grid 上撤掉的 `idx_demo_grid_group`(m24215:不再限制 demo_grid)。
 * 幂等:索引不存在就跳过。
 */
const INDEX_DROPS: Array<{ table: string; index: string }> = [
	{ table: "tc_member", index: "idx_member_task_primary" },
	// 成员表去 role 后废弃的旧索引名(见 INDEX_UPGRADES 里新名)
	{ table: "tc_member", index: "idx_member_user_role" },
	{ table: "tc_member", index: "idx_member_task_role" },
	// demo_grid 去 group_id 时连带的(`sys_data_policy` 已经拿不到这列当判据)
	{ table: "demo_grid", index: "idx_demo_grid_group" },
	// workflow_id 列已删(不再存模板来源),索引一并撤掉
	{ table: "tc_task", index: "idx_task_workflow" },
];

for (const drop of INDEX_DROPS) {
	const idxs = (
		await db.execute(
			sql`select index_name as name from information_schema.statistics where table_schema = database() and table_name = ${drop.table}`,
		)
	)[0] as unknown as Array<{ name: string }>;
	if (!idxs.some((row) => row.name === drop.index)) {
		console.log(`· ${drop.table}.${drop.index} 不存在,跳过`);
		continue;
	}
	await db.execute(sql.raw(`alter table \`${drop.table}\` drop index \`${drop.index}\``));
	console.log(`✓ ${drop.table} 删索引 ${drop.index}`);
}

// 旧通知表 `sys_notice` 不在这里删:本脚本的立场是「不 drop、不 truncate」(见文件头),
// 而删表会丢数据 —— 老库用一句手工 SQL 收尾,见 `doc/通知中心.md`「数据库初始化」。
// 建完表再对齐一次列注释 / 索引名:老库通常是在更早的 DDL 下建的,注释里会留着旧列名
await syncTableMeta();

const after = ((await db.execute(sql`show tables`))[0] as unknown as Array<Record<string, unknown>>).map((row) =>
	String(Object.values(row)[0]),
);
console.log(`\n库里现有表:${after.sort().join(", ")}`);
console.log("提示:建好后灌种子 —— `pnpm db:seed:menus` / `db:seed:dicts` / `db:seed:paras` / `db:seed:tags`。");
process.exit(0);
