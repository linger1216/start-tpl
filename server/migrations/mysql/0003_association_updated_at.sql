-- 关联表补齐 updated_at,与业务表统一。
alter table sys_user_dept add column `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间';
alter table sys_tag_relation add column `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间';
