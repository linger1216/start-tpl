-- GIS 管理菜单与按钮权限点（gis_ 系列表由外部同步脚本维护，迁移不建表）。
INSERT IGNORE INTO `sys_menu`
(`id`,`parent_id`,`name`,`path`,`icon`,`sort`,`visible`,`created_at`,`updated_at`,`type`,`perm`,`deleted_at`,`created_by`,`updated_by`,`status`) VALUES
('gis-menu',NULL,'GIS管理','/gis','map',3,1,'2026-12-24 00:00:00','2026-12-24 00:00:00',2,'',NULL,NULL,NULL,1),
('gis-perm-edit','gis-menu','编辑基础数据','#perm/sys:gis:edit',NULL,90,1,'2026-12-24 00:00:00','2026-12-24 00:00:00',3,'sys:gis:edit',NULL,NULL,NULL,1),
('gis-perm-collect','gis-menu','重新采集','#perm/sys:gis:collect',NULL,91,1,'2026-12-24 00:00:00','2026-12-24 00:00:00',3,'sys:gis:collect',NULL,NULL,NULL,1),
('gis-perm-remove','gis-menu','删除记录','#perm/sys:gis:remove',NULL,92,1,'2026-12-24 00:00:00','2026-12-24 00:00:00',3,'sys:gis:remove',NULL,NULL,NULL,1);
