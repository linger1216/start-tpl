-- sys_para 补通用 id 主键,para_key 改为唯一业务键;不再有主键例外。
alter table sys_para add column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '主键(nanoid)' after `para_key`;
update sys_para set id = uuid() where id is null;
alter table sys_para modify column `id` varchar(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '主键(nanoid)';
alter table sys_para drop primary key;
alter table sys_para add primary key (`id`);
alter table sys_para add unique key uk_sys_para_key (`para_key`);
