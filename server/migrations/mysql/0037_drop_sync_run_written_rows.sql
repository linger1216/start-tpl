-- written_rows 每次都等于 fetched_rows(全量重灌逐行插、窗口增量逐行替换),
-- 没有独立信息量,删掉省一个字段和一处回写。
ALTER TABLE data_source_sync_run DROP COLUMN written_rows;
