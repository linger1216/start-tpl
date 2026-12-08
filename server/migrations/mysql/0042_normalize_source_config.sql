-- 把数据源配置收成最新的 SourceConfig 形状:
-- 1) Excel 的 sheet/headerRow/dataStartRow 从顶层搬进 excel 块;
-- 2) 顶层旧键全部删掉(接口/库表源也可能残留这些键,它们不属于该类型);
-- 3) 调度不再存时区(服务端固定按 Asia/Shanghai 计算)。
-- 后端读取兼容旧形状,这里只是让库里的数据也归一到新形状。
-- 数字要先 JSON_UNQUOTE 再 CAST:COALESCE 混入整型会把结果变成 JSON 文本,直接 +0 会得 0。

UPDATE data_source
SET config_json = JSON_SET(
        config_json,
        '$.excel',
        JSON_OBJECT(
            'sheet', COALESCE(
                JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.excel.sheet')),
                JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.sheet')),
                ''
            ),
            'headerRow', CAST(COALESCE(
                JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.excel.headerRow')),
                JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.headerRow')),
                '1'
            ) AS UNSIGNED),
            'dataStartRow', CAST(COALESCE(
                JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.excel.dataStartRow')),
                JSON_UNQUOTE(JSON_EXTRACT(config_json, '$.dataStartRow')),
                '2'
            ) AS UNSIGNED)
        )
    )
WHERE source_type = 'excel';

UPDATE data_source
SET config_json = JSON_REMOVE(config_json, '$.sheet', '$.headerRow', '$.dataStartRow')
WHERE JSON_EXTRACT(config_json, '$.sheet') IS NOT NULL
   OR JSON_EXTRACT(config_json, '$.headerRow') IS NOT NULL
   OR JSON_EXTRACT(config_json, '$.dataStartRow') IS NOT NULL;

UPDATE data_source
SET config_json = JSON_REMOVE(config_json, '$.schedule.timezone')
WHERE JSON_EXTRACT(config_json, '$.schedule.timezone') IS NOT NULL;
