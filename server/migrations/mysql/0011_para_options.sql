-- 参数增加枚举选项:自定义下拉或引用字典。
alter table sys_para
  add column `para_options` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL
  COMMENT '枚举选项 JSON: {"source":"custom","values":[{label,value}]} 或 {"source":"dict","code":"..."}' after `editable`;

-- 通用布尔字典
insert into sys_dict (`id`, `code`, `name`, `items`, `remark`, `status`, `created_at`, `updated_at`)
select uuid(), 'common_bool', '布尔值',
       json_array(json_object('label', '是', 'value', 'true'), json_object('label', '否', 'value', 'false')),
       '通用是/否选项', 1, now(), now()
where not exists (select 1 from sys_dict where code = 'common_bool' and deleted_at is null);

-- 布尔参数引用通用字典
update sys_para
   set para_options = '{"source":"dict","code":"common_bool"}'
 where para_key in ('login.captcha_enabled', 'log.enabled');

-- 侧边栏收起形态、每页条数:不具备通用性,使用自定义下拉
update sys_para
   set para_options = '{"source":"custom","values":[{"label":"窄菜单","value":"rail"},{"label":"完全隐藏","value":"hidden"}]}'
 where para_key = 'ui.sidebar.collapsed_mode';
update sys_para
   set para_options = '{"source":"custom","values":[{"label":"10 条","value":"10"},{"label":"20 条","value":"20"},{"label":"50 条","value":"50"},{"label":"100 条","value":"100"}]}'
 where para_key = 'page.size';

-- 未接入的参数删除
delete from sys_para where para_key = 'log.skip_paths';
