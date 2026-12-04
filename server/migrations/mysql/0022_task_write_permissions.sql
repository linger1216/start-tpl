-- 任务闭环:补种任务写权限按钮(add / edit / remove)。
-- 仅 seed 菜单,不改角色授权;全部幂等,可重复执行。

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'Kq7tWm2Vb9xLp4sNc8UaE', 'ikwP6RwxhgYoH8QCOS-qe', '新增任务', '#perm/sys:tc_task:add', null, 90, 1, 3, 'sys:tc_task:add', 1, now(), now()
 where not exists (
   select 1 from (select id from `sys_menu` where id = 'Kq7tWm2Vb9xLp4sNc8UaE' or path = '#perm/sys:tc_task:add') x
 );

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'Hd3nYr6Gz1mQs8Tf5JwPo', 'ikwP6RwxhgYoH8QCOS-qe', '修改任务', '#perm/sys:tc_task:edit', null, 91, 1, 3, 'sys:tc_task:edit', 1, now(), now()
 where not exists (
   select 1 from (select id from `sys_menu` where id = 'Hd3nYr6Gz1mQs8Tf5JwPo' or path = '#perm/sys:tc_task:edit') x
 );

insert into `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
select 'Be5vCk9Xr2tWp7Lm4NsQy', 'ikwP6RwxhgYoH8QCOS-qe', '删除任务', '#perm/sys:tc_task:remove', null, 92, 1, 3, 'sys:tc_task:remove', 1, now(), now()
 where not exists (
   select 1 from (select id from `sys_menu` where id = 'Be5vCk9Xr2tWp7Lm4NsQy' or path = '#perm/sys:tc_task:remove') x
 );
