-- 补齐旧库漂移丢失的唯一约束。
-- 背景:stack_tpl_go 从旧库克隆,旧库缺这些唯一索引,导致应用层查重是唯一防线。
-- 适用:MySQL / 已确认数据无重复后执行。迁移执行器尚未接入,当前按文件顺序手工/CI 执行。

alter table sys_user add unique key uk_sys_user_email (email);
alter table sys_account add unique key uk_sys_account_provider (provider_id, account_id);
alter table sys_session add unique key uk_sys_session_token (token);
alter table sys_user_dept add unique key uk_sys_user_dept (department_id, user_id);
alter table sys_menu add unique key uk_sys_menu_path (path);
alter table sys_dict add unique key uk_sys_dict_code (code);
alter table sys_file add unique key uk_sys_file_object (bucket, object_key);
