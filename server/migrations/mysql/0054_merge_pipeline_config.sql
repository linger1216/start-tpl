-- 合并 data_pipeline 的 steps_json / output_json 为 config_json，并精简步骤键名。
SET SESSION group_concat_max_len = 1048576;

ALTER TABLE data_pipeline ADD COLUMN config_json JSON NULL COMMENT '治理步骤与输出字段' AFTER name;

UPDATE data_pipeline p
SET config_json = JSON_OBJECT(
  'steps', CAST(CONCAT('[', COALESCE((
    SELECT GROUP_CONCAT(
      CASE
        WHEN j.params IS NOT NULL AND j.group_name IS NOT NULL THEN
          JSON_OBJECT('op', j.operator_id, 'in', j.inputs, 'out', j.outputs, 'params', j.params, 'group', j.group_name)
        WHEN j.params IS NOT NULL THEN
          JSON_OBJECT('op', j.operator_id, 'in', j.inputs, 'out', j.outputs, 'params', j.params)
        WHEN j.group_name IS NOT NULL THEN
          JSON_OBJECT('op', j.operator_id, 'in', j.inputs, 'out', j.outputs, 'group', j.group_name)
        ELSE
          JSON_OBJECT('op', j.operator_id, 'in', j.inputs, 'out', j.outputs)
      END
      ORDER BY j.seq SEPARATOR ','
    )
    FROM JSON_TABLE(p.steps_json, '$[*]' COLUMNS (
      seq FOR ORDINALITY,
      operator_id VARCHAR(200) PATH '$.operatorId',
      inputs JSON PATH '$.inputs',
      outputs JSON PATH '$.outputs',
      params JSON PATH '$.params',
      group_name VARCHAR(200) PATH '$.group'
    )) j
  ), ''), ']') AS JSON),
  'fields', COALESCE(JSON_EXTRACT(p.output_json, '$.fields'), JSON_ARRAY())
);

ALTER TABLE data_pipeline MODIFY COLUMN config_json JSON NOT NULL COMMENT '治理步骤与输出字段';
ALTER TABLE data_pipeline DROP COLUMN steps_json, DROP COLUMN output_json;
