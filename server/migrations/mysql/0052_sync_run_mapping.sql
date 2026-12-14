-- 手动指定只跑某条映射时的映射 id;空表示跑整个数据源。
ALTER TABLE data_source_sync_run ADD COLUMN mapping_id varchar(36) NOT NULL DEFAULT '' AFTER source_id;
