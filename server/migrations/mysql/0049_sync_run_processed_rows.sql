-- 同步进度:已处理行数。fetched_rows 表示本次总行数,两者相除得到进度。
ALTER TABLE data_source_sync_run ADD COLUMN processed_rows INT NOT NULL DEFAULT 0 AFTER fetched_rows;
