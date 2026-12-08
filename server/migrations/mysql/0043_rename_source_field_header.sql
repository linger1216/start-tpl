-- SourceField 的外部列名 header 改名成 label:它就是「这个字段在源里的中文名」,
-- 对 Excel 是表头,对接口/库表是字段名或列名,叫 header 只对 Excel 贴切。
-- 同时删掉必填开关(源只负责把数据接进来,必填由映射决定)。
-- MySQL 8 不能直接改数组元素,用 JSON_TABLE 拆开后重建 fields 数组。

UPDATE data_source
SET config_json = JSON_SET(
        config_json,
        '$.fields',
        (
            SELECT IFNULL(JSON_ARRAYAGG(JSON_OBJECT('key', item.field_key, 'label', item.field_label)), JSON_ARRAY())
            FROM (
                SELECT JSON_UNQUOTE(JSON_EXTRACT(field, '$.key')) AS field_key,
                       COALESCE(
                           JSON_UNQUOTE(JSON_EXTRACT(field, '$.label')),
                           JSON_UNQUOTE(JSON_EXTRACT(field, '$.name')),
                           JSON_UNQUOTE(JSON_EXTRACT(field, '$.header'))
                       ) AS field_label
                FROM JSON_TABLE(
                    config_json,
                    '$.fields[*]' COLUMNS (field JSON PATH '$')
                ) AS fields
            ) AS item
        )
    )
WHERE JSON_EXTRACT(config_json, '$.fields') IS NOT NULL
  AND JSON_LENGTH(config_json, '$.fields') > 0;
