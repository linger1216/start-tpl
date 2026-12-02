-- 令牌按 value 等值查询,补索引;过期行由发信时惰性清理。
alter table sys_verification
  add index `idx_sys_verification_value` (`value`(64));
