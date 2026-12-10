ALTER TABLE data_raw_record
    ADD COLUMN ingest_status VARCHAR(16) NOT NULL DEFAULT 'pending'
        COMMENT '最近一次同步的入档结果:done/partial/skipped/failed/pending' AFTER status,
    ADD COLUMN ingest_reason VARCHAR(32) NOT NULL DEFAULT ''
        COMMENT '未入档或部分跳过的原因码,如 no_match/type_mismatch' AFTER ingest_status,
    ADD COLUMN ingest_message VARCHAR(255) NOT NULL DEFAULT ''
        COMMENT '给人看的一句话原因' AFTER ingest_reason,
    ADD COLUMN ingest_at DATETIME(6) NULL COMMENT '这次入档判定的时间' AFTER ingest_message,
    ADD KEY idx_data_raw_ingest (source_id, ingest_status);
