-- 数据日志:同步运行记录的只读页面。失败原因(没配治理/映射等)都在这里看。
INSERT INTO sys_menu (id, parent_id, name, path, icon, sort, visible, type, perm, status)
VALUES ('ds-menu-sync-log', 'ds-menu', '数据日志', '/data-system/sync-logs', 'scroll-text', 7, 1, 2, '', 1)
ON DUPLICATE KEY UPDATE name = VALUES(name), path = VALUES(path), icon = VALUES(icon), sort = VALUES(sort);
