-- 数据流程菜单:把建档链路可视化,只读页面,不需要按钮权限。
INSERT INTO sys_menu (id, parent_id, name, path, icon, sort, visible, type, perm, status)
VALUES ('ds-menu-flow', 'ds-menu', '数据流程', '/data-system/flow', 'route', 2, 1, 2, '', 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), path = VALUES(path), icon = VALUES(icon), sort = VALUES(sort);

-- 插到第三位:数据源、原始数据、数据流程,其后依次后移。
UPDATE sys_menu SET sort = 0 WHERE id = 'ds-menu-source';
UPDATE sys_menu SET sort = 1 WHERE id = 'ds-menu-raw';
UPDATE sys_menu SET sort = 3 WHERE id = 'ds-menu-operator';
UPDATE sys_menu SET sort = 4 WHERE id = 'ds-menu-pipeline';
UPDATE sys_menu SET sort = 5 WHERE id = 'ds-menu-mapping';
UPDATE sys_menu SET sort = 6 WHERE id = 'ds-menu-subject';
