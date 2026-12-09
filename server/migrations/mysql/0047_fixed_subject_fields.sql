-- 类型定义里的字段升级为新格式:现有字段一律标成固定字段。
-- 之后新增/转换的字段带自己的 fixed 标记;不在类型定义里的键就是扩展字段。
UPDATE data_subject_type t
JOIN (
    SELECT d.id,
           JSON_ARRAYAGG(JSON_OBJECT(
               'key', jt.k,
               'label', COALESCE(jt.lbl, ''),
               'type', COALESCE(jt.typ, 'text'),
               'fixed', TRUE
           )) AS rebuilt
    FROM data_subject_type d,
         JSON_TABLE(d.fields_json, '$[*]' COLUMNS(
             k   VARCHAR(64)  PATH '$.key',
             lbl VARCHAR(128) PATH '$.label',
             typ VARCHAR(16)  PATH '$.type'
         )) jt
    GROUP BY d.id
) x ON x.id = t.id
SET t.fields_json = x.rebuilt;
