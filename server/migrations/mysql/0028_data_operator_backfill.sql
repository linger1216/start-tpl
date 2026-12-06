-- 存量治理配置回填算子引用:旧 steps_json 只存 op/params,没有 operatorId。
-- 按 (op, formats) 为每个不同的算子形态建一个默认算子,然后把步骤里的 op 换成对应 operatorId,
-- 并把 op/params 从步骤里移除(它们现在以算子为准)。可重复执行。

INSERT INTO data_operator (id, name, op, params_json, share, status, created_at, updated_at)
SELECT CONCAT('op-', LEFT(MD5(CONCAT(s.op, '|', IFNULL(s.formats, ''))), 33)),
       CONCAT('默认', CASE s.op
           WHEN 'trim' THEN '去首尾空格'
           WHEN 'split_contact' THEN '联系人拆分'
           WHEN 'normalize_date' THEN CONCAT('日期标准化',
               CASE WHEN s.formats IS NULL THEN ''
                    ELSE CONCAT('（', REPLACE(REPLACE(REPLACE(s.formats, '[', ''), ']', ''), '"', ''), '）') END)
           ELSE s.op END),
       s.op,
       JSON_OBJECT('formats', IFNULL(JSON_EXTRACT(s.formats, '$'), JSON_ARRAY())),
       0, 1, now(), now()
  FROM (
    SELECT DISTINCT j.op,
           IF(j.op = 'normalize_date', JSON_EXTRACT(j.params, '$.formats'), NULL) AS formats
      FROM data_pipeline p,
           JSON_TABLE(p.steps_json, '$[*]' COLUMNS (
             op     VARCHAR(32) PATH '$.op',
             params JSON PATH '$.params'
           )) j
     WHERE JSON_EXTRACT(p.steps_json, '$[*].operatorId') IS NULL
  ) s
ON DUPLICATE KEY UPDATE id = data_operator.id;

-- 把每一段步骤 JSON 重建为「operatorId + 字段绑定」。
UPDATE data_pipeline p
   JOIN (
     SELECT p2.id,
            JSON_ARRAYAGG(JSON_OBJECT(
              'operatorId', CONCAT('op-', LEFT(MD5(CONCAT(j.op, '|', IFNULL(JSON_EXTRACT(j.params, '$.formats'), ''))), 33)),
              'input', j.input,
              'output', j.output,
              'outputs', j.outputs
            )) AS rebuilt
       FROM data_pipeline p2,
            JSON_TABLE(p2.steps_json, '$[*]' COLUMNS (
              op      VARCHAR(32) PATH '$.op',
              input   VARCHAR(255) PATH '$.input',
              output  VARCHAR(255) PATH '$.output',
              outputs JSON PATH '$.outputs',
              params  JSON PATH '$.params'
            )) j
      WHERE JSON_EXTRACT(p2.steps_json, '$[*].operatorId') IS NULL
      GROUP BY p2.id
   ) r ON r.id = p.id
   SET p.steps_json = r.rebuilt;
