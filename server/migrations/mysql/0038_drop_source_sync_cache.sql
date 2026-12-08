-- 最近一次同步的状态就是 data_source_sync_run 里最新的一条,查一次即可;
-- 在数据源上再存一份缓存只会多两处写入和一种不一致的可能。
ALTER TABLE data_source
    DROP COLUMN last_synced_at,
    DROP COLUMN last_sync_status,
    DROP COLUMN last_sync_error;
