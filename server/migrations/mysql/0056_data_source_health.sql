-- 数据源健康检查结果。Excel 源不参与检查,字段保持空。
ALTER TABLE data_source
    ADD COLUMN health_status VARCHAR(16) NOT NULL DEFAULT '' COMMENT '健康状态: healthy/unhealthy,空为未检测' AFTER last_sync_hash,
    ADD COLUMN health_error VARCHAR(512) NOT NULL DEFAULT '' COMMENT '最近一次健康检查失败原因' AFTER health_status,
    ADD COLUMN health_checked_at DATETIME(6) NULL COMMENT '最近一次健康检查时间' AFTER health_error;
