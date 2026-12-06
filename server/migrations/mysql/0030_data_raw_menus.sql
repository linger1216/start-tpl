-- 原始数据菜单和操作权限,排在「数据源」之后、「数据算子」之前。
INSERT INTO sys_menu (id, parent_id, name, path, icon, sort, visible, type, perm, status)
VALUES
    ('ds-menu-raw', 'ds-menu', '原始数据', '/data-system/raw', 'table', 2, 1, 2, '', 1),
    ('ds-menu-raw-add', 'ds-menu-raw', '新增', '#perm/sys:data_raw:add', NULL, 90, 1, 3, 'sys:data_raw:add', 1),
    ('ds-menu-raw-edit', 'ds-menu-raw', '编辑', '#perm/sys:data_raw:edit', NULL, 91, 1, 3, 'sys:data_raw:edit', 1),
    ('ds-menu-raw-remove', 'ds-menu-raw', '删除', '#perm/sys:data_raw:remove', NULL, 92, 1, 3, 'sys:data_raw:remove', 1),
    ('ds-menu-raw-import', 'ds-menu-raw', '导入', '#perm/sys:data_raw:import', NULL, 93, 1, 3, 'sys:data_raw:import', 1)
ON DUPLICATE KEY UPDATE id = sys_menu.id;

-- 数据算子改名,并把原始数据插到第二位:原 1..5 依次后移。
UPDATE sys_menu SET name = '数据算子' WHERE id = 'ds-menu-operator';
UPDATE sys_menu SET sort = 3 WHERE id = 'ds-menu-operator';
UPDATE sys_menu SET sort = 4 WHERE id = 'ds-menu-pipeline';
UPDATE sys_menu SET sort = 5 WHERE id = 'ds-menu-mapping';
UPDATE sys_menu SET sort = 6 WHERE id = 'ds-menu-subject';
