-- 同步记录里补「因类型不符或取值冲突被跳过的字段数」,让用户知道有值没落库。
ALTER TABLE data_source_sync_run
    ADD COLUMN skipped_fields INT NOT NULL DEFAULT 0 COMMENT '本次因类型不符或取值冲突被跳过的字段数' AFTER updated_fields;
