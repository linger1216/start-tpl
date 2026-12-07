-- 数据算子改为写在 Go 代码里的注册表(见 service/datasystem/operator_registry.go),
-- 不再是数据库实体:删除表、编辑/删除按钮权限,菜单保留为只读目录。
DROP TABLE IF EXISTS data_operator;
DELETE FROM sys_menu WHERE id IN ('ds-menu-operator-add', 'ds-menu-operator-edit', 'ds-menu-operator-remove');
DELETE FROM sys_casbin_rule WHERE v1 LIKE 'sys:data_operator:%';
