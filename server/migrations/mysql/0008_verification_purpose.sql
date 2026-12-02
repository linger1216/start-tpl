-- 邮箱验证 / 换绑需要区分用途与归属用户。
alter table sys_verification
  add column `user_id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '发起验证的用户 id' after `id`,
  add column `purpose` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'email_verification' COMMENT '用途:email_verification / email_change' after `identifier`,
  add index `idx_sys_verification_user_id` (`user_id`),
  add index `idx_sys_verification_expires_at` (`expires_at`);
