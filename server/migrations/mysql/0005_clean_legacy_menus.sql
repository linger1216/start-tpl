-- 清理旧模板遗留菜单:已无前端路由的「框架能力」整枝与 Demo 下的「网格履职」整枝。
-- 只做软删(写墓碑让出唯一 path),并移除这些菜单对应的 Casbin 授权;
-- 保留 Demo 分组、导入解析 /demo/import-parse 及其按钮。

UPDATE `sys_menu`
SET `deleted_at` = NOW(),
    `status` = 0,
    `path` = CONCAT(LEFT(`path`, 200), '#d#', `id`)
WHERE `deleted_at` IS NULL
  AND `id` IN (
    'onmdTRPxr1X_6TWbFzHfP',
    'g7AC9JZWDc4oB4W69z_CU',
    'HjauPJgzNjO6SDXKUAYz-',
    'KPDQI9z9swKPFJMvY2Ltn',
    'pJ77aDpj1WL-A_oiZptSh',
    'QvIXIYaeV5vPF_KskG9Dj',
    'uiYiitS72K-tBd-z82L4y',
    'vZer_Nxoak_9hEEx23jUH',
    'pu--oD0_HkxT8W2yjamhX',
    'S2EB9BvgHF-q7aUsk4dbi',
    'UcutQm6iZSJMlVtAhTQBa',
    'samht7O2wMSGIJpPvCPv8',
    'eQejO_zx1oVBg5ozeN01o'
  );

DELETE FROM `sys_casbin_rule`
WHERE `ptype` = 'p'
  AND `v1` IN (
    'menu:onmdTRPxr1X_6TWbFzHfP',
    'menu:g7AC9JZWDc4oB4W69z_CU',
    'menu:HjauPJgzNjO6SDXKUAYz-',
    'menu:KPDQI9z9swKPFJMvY2Ltn',
    'menu:pJ77aDpj1WL-A_oiZptSh',
    'menu:QvIXIYaeV5vPF_KskG9Dj',
    'menu:uiYiitS72K-tBd-z82L4y',
    'menu:vZer_Nxoak_9hEEx23jUH',
    'menu:pu--oD0_HkxT8W2yjamhX',
    'menu:S2EB9BvgHF-q7aUsk4dbi',
    'menu:UcutQm6iZSJMlVtAhTQBa',
    'menu:samht7O2wMSGIJpPvCPv8',
    'menu:eQejO_zx1oVBg5ozeN01o'
  );
