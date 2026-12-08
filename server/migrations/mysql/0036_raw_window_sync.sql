-- 窗口增量按唯一键识别同一行,并记录它落在源侧时间窗里的时刻。
-- 全量重灌写入的行 source_key/source_time 为 NULL,不受窗口替换影响。
ALTER TABLE data_raw_record
    ADD COLUMN source_key  VARCHAR(191) NULL COMMENT '该行在源侧唯一列上的取值,窗口增量按它去重',
    ADD COLUMN source_time DATETIME(6)  NULL COMMENT '该行在源侧时间列上的取值,窗口增量用来圈定覆盖范围',
    ADD KEY idx_data_raw_source_key (source_id, source_key),
    ADD KEY idx_data_raw_source_time (source_id, source_time);

-- 两列是早期规划遗留,服务层从未读写;抢占实际发生在 data_source_sync_run 的 run_status 上。
ALTER TABLE data_source
    DROP COLUMN sync_locked_until,
    DROP COLUMN sync_lock_token;
