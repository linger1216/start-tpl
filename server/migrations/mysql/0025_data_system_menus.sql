-- 数据系统菜单和操作权限。角色授权沿用系统配置。
INSERT INTO sys_menu (id, parent_id, name, path, icon, sort, visible, type, perm, status)
VALUES
    ('ds-menu', '', '数据系统', '/data-system', 'database', 55, 1, 1, '', 1),
    ('ds-menu-source', 'ds-menu', '数据源', '/data-system/sources', 'database', 1, 1, 2, '', 1),
    ('ds-menu-source-add', 'ds-menu-source', '新增', '#perm/sys:data_source:add', NULL, 90, 1, 3, 'sys:data_source:add', 1),
    ('ds-menu-source-edit', 'ds-menu-source', '编辑', '#perm/sys:data_source:edit', NULL, 91, 1, 3, 'sys:data_source:edit', 1),
    ('ds-menu-source-remove', 'ds-menu-source', '删除', '#perm/sys:data_source:remove', NULL, 92, 1, 3, 'sys:data_source:remove', 1),
    ('ds-menu-pipeline', 'ds-menu', '数据治理', '/data-system/pipelines', 'workflow', 2, 1, 2, '', 1),
    ('ds-menu-pipeline-add', 'ds-menu-pipeline', '新增', '#perm/sys:data_pipeline:add', NULL, 90, 1, 3, 'sys:data_pipeline:add', 1),
    ('ds-menu-pipeline-edit', 'ds-menu-pipeline', '编辑', '#perm/sys:data_pipeline:edit', NULL, 91, 1, 3, 'sys:data_pipeline:edit', 1),
    ('ds-menu-pipeline-remove', 'ds-menu-pipeline', '删除', '#perm/sys:data_pipeline:remove', NULL, 92, 1, 3, 'sys:data_pipeline:remove', 1),
    ('ds-menu-pipeline-import', 'ds-menu-pipeline', '导入台账', '#perm/sys:data_pipeline:import', NULL, 93, 1, 3, 'sys:data_pipeline:import', 1),
    ('ds-menu-mapping', 'ds-menu', '数据映射', '/data-system/mappings', 'git-merge', 3, 1, 2, '', 1),
    ('ds-menu-mapping-add', 'ds-menu-mapping', '新增', '#perm/sys:data_mapping:add', NULL, 90, 1, 3, 'sys:data_mapping:add', 1),
    ('ds-menu-mapping-edit', 'ds-menu-mapping', '编辑', '#perm/sys:data_mapping:edit', NULL, 91, 1, 3, 'sys:data_mapping:edit', 1),
    ('ds-menu-mapping-remove', 'ds-menu-mapping', '删除', '#perm/sys:data_mapping:remove', NULL, 92, 1, 3, 'sys:data_mapping:remove', 1),
    ('ds-menu-subject', 'ds-menu', '主体档案', '/data-system/subjects', 'folder-open', 4, 1, 2, '', 1),
    ('ds-menu-subject-add', 'ds-menu-subject', '新增', '#perm/sys:data_subject:add', NULL, 90, 1, 3, 'sys:data_subject:add', 1),
    ('ds-menu-subject-edit', 'ds-menu-subject', '编辑', '#perm/sys:data_subject:edit', NULL, 91, 1, 3, 'sys:data_subject:edit', 1),
    ('ds-menu-subject-remove', 'ds-menu-subject', '删除', '#perm/sys:data_subject:remove', NULL, 92, 1, 3, 'sys:data_subject:remove', 1)
ON DUPLICATE KEY UPDATE id = sys_menu.id;
