-- 治理算子菜单和操作权限,插在「数据源」与「数据治理」之间。
INSERT INTO sys_menu (id, parent_id, name, path, icon, sort, visible, type, perm, status)
VALUES
    ('ds-menu-operator', 'ds-menu', '治理算子', '/data-system/operators', 'sliders-horizontal', 2, 1, 2, '', 1),
    ('ds-menu-operator-add', 'ds-menu-operator', '新增', '#perm/sys:data_operator:add', NULL, 90, 1, 3, 'sys:data_operator:add', 1),
    ('ds-menu-operator-edit', 'ds-menu-operator', '编辑', '#perm/sys:data_operator:edit', NULL, 91, 1, 3, 'sys:data_operator:edit', 1),
    ('ds-menu-operator-remove', 'ds-menu-operator', '删除', '#perm/sys:data_operator:remove', NULL, 92, 1, 3, 'sys:data_operator:remove', 1)
ON DUPLICATE KEY UPDATE id = sys_menu.id;

-- 原「数据治理 / 映射 / 主体档案」各后移一位,给算子腾位置。
UPDATE sys_menu SET sort = 3 WHERE id = 'ds-menu-pipeline';
UPDATE sys_menu SET sort = 4 WHERE id = 'ds-menu-mapping';
UPDATE sys_menu SET sort = 5 WHERE id = 'ds-menu-subject';
