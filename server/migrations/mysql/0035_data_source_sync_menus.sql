-- 数据源「同步」按钮权限:手动触发一次接口/数据库取数并建档。
INSERT INTO sys_menu (id, parent_id, name, path, icon, sort, visible, type, perm, status)
VALUES ('ds-menu-source-sync', 'ds-menu-source', '同步', '#perm/sys:data_source:sync', NULL, 94, 1, 3, 'sys:data_source:sync', 1)
ON DUPLICATE KEY UPDATE id = sys_menu.id;
