-- 原始数据表统一命名;入档结果合并成单个 JSON(仅详情追溯展示,不参与查询过滤)。
RENAME TABLE data_raw_record TO data_raw;

ALTER TABLE data_raw
    CHANGE COLUMN cells_json attrs_json JSON NOT NULL COMMENT '业务键 → 原始单元格文本';

ALTER TABLE data_raw
    ADD COLUMN archive_json JSON NULL COMMENT '最近一次同步的入档结果:{status,reason,message,at}' AFTER status;

UPDATE data_raw
SET archive_json = JSON_OBJECT(
    'status', ingest_status,
    'reason', NULLIF(ingest_reason, ''),
    'message', NULLIF(ingest_message, ''),
    'at', DATE_FORMAT(ingest_at, '%Y-%m-%d %H:%i:%s')
)
WHERE ingest_status <> 'pending'
   OR ingest_reason <> ''
   OR ingest_message <> ''
   OR ingest_at IS NOT NULL;

ALTER TABLE data_raw
    DROP INDEX idx_data_raw_ingest,
    DROP COLUMN ingest_status,
    DROP COLUMN ingest_reason,
    DROP COLUMN ingest_message,
    DROP COLUMN ingest_at;
