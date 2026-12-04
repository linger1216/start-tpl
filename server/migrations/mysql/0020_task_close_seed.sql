-- 任务闭环:权限码小写化 + 菜单/按钮补种 + 默认流程模板。
-- 全部幂等;已有库与空库都可重复执行。

update `sys_menu`
   set `perm` = replace(`perm`, 'sys:tcWorkflow:', 'sys:tc_workflow:'),
       `path` = replace(`path`, '#perm/sys:tcWorkflow:', '#perm/sys:tc_workflow:')
 where `perm` like 'sys:tcWorkflow:%'
    or `path` like '#perm/sys:tcWorkflow:%';

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'BInectVgC0QMfUirZjkom', null, '任务闭环', '#group/任务闭环', 'list-checks', 2, 1, 2, null, 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'BInectVgC0QMfUirZjkom') x);

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'ikwP6RwxhgYoH8QCOS-qe', 'BInectVgC0QMfUirZjkom', '我的任务', '/task-close', 'clipboard-list', 3, 1, 2, null, 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'ikwP6RwxhgYoH8QCOS-qe') x);

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'CcrCkPle5Usz7GZk5tOqj', 'BInectVgC0QMfUirZjkom', '流程模板', '/task-close/workflows', 'workflow', 4, 1, 2, null, 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'CcrCkPle5Usz7GZk5tOqj') x);

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select '_A9xCBPNmJtlLc2TXhF9K', 'BInectVgC0QMfUirZjkom', '填报模板', '/task-close/report-templates', 'clipboard-list', 5, 1, 2, null, 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = '_A9xCBPNmJtlLc2TXhF9K') x);

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'MazcrWqLXCn_bvGhEp-s5', 'CcrCkPle5Usz7GZk5tOqj', '新增模板', '#perm/sys:tc_workflow:add', null, 90, 1, 3, 'sys:tc_workflow:add', 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'MazcrWqLXCn_bvGhEp-s5') x);
insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'DCkLTy0t_1c_a5WjMtqi9', 'CcrCkPle5Usz7GZk5tOqj', '修改模板', '#perm/sys:tc_workflow:edit', null, 91, 1, 3, 'sys:tc_workflow:edit', 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'DCkLTy0t_1c_a5WjMtqi9') x);
insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'lq-4-oVz4fHYyssMk9GnJ', 'CcrCkPle5Usz7GZk5tOqj', '删除模板', '#perm/sys:tc_workflow:remove', null, 92, 1, 3, 'sys:tc_workflow:remove', 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'lq-4-oVz4fHYyssMk9GnJ') x);

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'tQupcg7L_RBK_ZBBHIBB3', '_A9xCBPNmJtlLc2TXhF9K', '新增填报模板', '#perm/sys:tc_report_template:add', null, 90, 1, 3, 'sys:tc_report_template:add', 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'tQupcg7L_RBK_ZBBHIBB3') x);
insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'fObK8JW3SgeudvDxk1Lxw', '_A9xCBPNmJtlLc2TXhF9K', '发布填报模板', '#perm/sys:tc_report_template:edit', null, 91, 1, 3, 'sys:tc_report_template:edit', 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = 'fObK8JW3SgeudvDxk1Lxw') x);
insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select '8226PE2c0bmrx4BIvQ3lA', '_A9xCBPNmJtlLc2TXhF9K', '删除填报模板', '#perm/sys:tc_report_template:remove', null, 92, 1, 3, 'sys:tc_report_template:remove', 1, now(), now()
 where not exists (select 1 from (select id from `sys_menu` where id = '8226PE2c0bmrx4BIvQ3lA') x);

insert into `tc_workflow` (`id`, `payload`, `status`, `created_at`, `updated_at`)
select 'wf-default',
       '{"name":"默认事项流程","statuses":[{"value":"open","label":"进行中"},{"value":"done","label":"处置完成"},{"value":"closed","label":"已关闭"},{"value":"archived","label":"已归档","terminal":true}],"initial":"open","edges":[{"from":"open","to":"done","who":["creator","executor"],"via":"action"},{"from":"done","to":"closed","who":["creator"],"via":"direct"},{"from":"done","to":"open","who":["creator","executor"],"via":"direct"},{"from":"closed","to":"open","who":["creator"],"via":"direct"},{"from":"closed","to":"archived","who":["creator"],"via":"direct"}]}',
       1, now(), now()
 where not exists (select 1 from (select id from `tc_workflow` where id = 'wf-default') x);
