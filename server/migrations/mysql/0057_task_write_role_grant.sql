-- 任务闭环:为已拥有「我的任务」页面权限的角色补授任务写按钮权限。
-- 幂等:已存在的授权不重复插入；仅追加按钮，不撤销/修改既有授权。

insert into `sys_casbin_rule` (`id`, `ptype`, `v0`, `v1`, `v2`, `created_at`, `updated_at`, `status`)
select replace(uuid(), '-', ''), 'p', held.v0, concat('menu:', btn.id), 'access', now(), now(), 1
from (
  select distinct `v0`
  from `sys_casbin_rule`
  where `ptype` = 'p' and `v1` = 'menu:ikwP6RwxhgYoH8QCOS-qe' and `deleted_at` is null
) held
join `sys_menu` btn
  on btn.id in ('Kq7tWm2Vb9xLp4sNc8UaE', 'Hd3nYr6Gz1mQs8Tf5JwPo', 'Be5vCk9Xr2tWp7Lm4NsQy')
where not exists (
  select 1 from (
    select `v0`, `v1`, `ptype`, `v2`, `deleted_at` from `sys_casbin_rule`
  ) existing
  where existing.ptype = 'p' and existing.v0 = held.v0 and existing.deleted_at is null
    and existing.v1 = concat('menu:', btn.id) and existing.v2 = 'access'
);
