-- 去掉 better-auth 遗留命名,改为通用认证命名。
alter table sys_account change column `account_id` `identifier` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '登录标识(本地密码登录时为邮箱)';
alter table sys_account change column `provider_id` `provider` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '登录方式(本地密码 = credential)';
alter table sys_account drop index uk_sys_account_provider;
alter table sys_account add unique key uk_sys_account_identifier (`provider`,`identifier`);
alter table sys_session change column `token` `session_token` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '会话令牌(唯一)';

-- 注释清理
alter table sys_user
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid)',
  modify column `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  modify column `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间';
alter table sys_account
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid)',
  modify column `password` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci COMMENT '密码哈希(scrypt)',
  modify column `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  modify column `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间';
alter table sys_session
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid)',
  modify column `expires_at` datetime NOT NULL COMMENT '过期时间',
  modify column `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  modify column `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间';
alter table sys_verification
  modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid)',
  modify column `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  modify column `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间';

alter table sys_user comment '用户';
alter table sys_account comment '登录凭据(本地密码 provider = credential)';
alter table sys_session comment '登录会话';
alter table sys_verification comment '一次性验证令牌';
