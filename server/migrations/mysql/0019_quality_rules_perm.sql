-- 补齐「值域插件」的测试权限按钮：sys:plugin:test 在前后端已使用但未在菜单权限中声明。
INSERT IGNORE INTO `sys_menu`
(`id`,`parent_id`,`name`,`path`,`icon`,`sort`,`visible`,`created_at`,`updated_at`,`type`,`perm`,`deleted_at`,`created_by`,`updated_by`,`status`) VALUES
('settings-data-plugins-test','tjIOQu22qwuRTXnYyNh_0','测试插件','#perm/sys:plugin:test',NULL,93,1,'2026-12-25 16:30:00','2026-12-25 16:30:00',3,'sys:plugin:test',NULL,NULL,NULL,1);
