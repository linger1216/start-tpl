-- Demo 分组新增大屏（1920×1080 / 3840×1080 两个子菜单）。
INSERT IGNORE INTO `sys_menu`
(`id`,`parent_id`,`name`,`path`,`icon`,`sort`,`visible`,`created_at`,`updated_at`,`type`,`perm`,`deleted_at`,`created_by`,`updated_by`,`status`) VALUES
('demo-menu-screen','d4KrYwqM-ZLgXOIYMaHLf','大屏','#group/demo-screen','video',3,1,'2026-12-25 10:00:00','2026-12-25 10:00:00',2,'',NULL,NULL,NULL,1),
('demo-menu-screen-1920','demo-menu-screen','1920×1080','/demo/screen/1920','layout-panel-top',1,1,'2026-12-25 10:00:00','2026-12-25 10:00:00',2,'',NULL,NULL,NULL,1),
('demo-menu-screen-3840','demo-menu-screen','3840×1080','/demo/screen/3840','layout-dashboard',2,1,'2026-12-25 10:00:00','2026-12-25 10:00:00',2,'',NULL,NULL,NULL,1);
