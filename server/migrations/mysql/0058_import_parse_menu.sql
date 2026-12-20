-- Demo 菜单补充「导入解析」子菜单与按钮权限（幂等）。
-- 老库里 Demo 分组是手工建的，id 不固定，所以按 path 找父节点；空库则先补一条 Demo 分组。
INSERT INTO `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
SELECT 'demo-menu-group', NULL, 'Demo', '#group/Demo', 'grid-3x3', 7, 1, 2, NULL, 1, NOW(), NOW()
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM (SELECT id FROM `sys_menu` WHERE `path` = '#group/Demo' AND `deleted_at` IS NULL) existing
);

INSERT INTO `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
SELECT 'demo-menu-import-parse', parent.id, '导入解析', '/demo/import-parse', 'table', 1, 1, 2, '', 1, NOW(), NOW()
FROM (SELECT id FROM `sys_menu` WHERE `path` = '#group/Demo' AND `deleted_at` IS NULL LIMIT 1) parent
WHERE NOT EXISTS (
    SELECT 1 FROM (SELECT id FROM `sys_menu` WHERE `id` = 'demo-menu-import-parse') existing
);

INSERT INTO `sys_menu` (`id`, `parent_id`, `name`, `path`, `icon`, `sort`, `visible`, `type`, `perm`, `status`, `created_at`, `updated_at`)
SELECT 'demo-menu-import-parse-parse', 'demo-menu-import-parse', '解析导入', '#perm/sys:import_parse:parse', NULL, 90, 1, 3, 'sys:import_parse:parse', 1, NOW(), NOW()
FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM (SELECT id FROM `sys_menu` WHERE `id` = 'demo-menu-import-parse-parse') existing
)
AND EXISTS (
    SELECT 1 FROM (SELECT id FROM `sys_menu` WHERE `id` = 'demo-menu-import-parse' AND `deleted_at` IS NULL) parent
);
