-- 接口 / 数据库数据源的同步调度:到期时间、租约与最近一次结果落在数据源行上,
-- 每次运行单独一行 data_source_sync_run,供页面展示同步历史。
-- 筛选条件存在 config_json 的结构化条件里,不落表。

ALTER TABLE data_source MODIFY COLUMN source_type VARCHAR(24) NOT NULL COMMENT 'excel / http / database';

ALTER TABLE data_source
    ADD COLUMN next_sync_at DATETIME NULL COMMENT '下次同步时间,空表示不参与定时',
    ADD COLUMN sync_locked_until DATETIME NULL COMMENT '同步租约截止时间',
    ADD COLUMN sync_lock_token VARCHAR(32) NULL COMMENT '同步租约令牌',
    ADD COLUMN last_synced_at DATETIME NULL COMMENT '最近一次同步完成时间',
    ADD COLUMN last_sync_status VARCHAR(16) NULL COMMENT '最近一次同步结果: success / failed',
    ADD COLUMN last_sync_error VARCHAR(512) NULL COMMENT '最近一次同步失败原因',
    ADD KEY idx_data_source_due (status, next_sync_at);

CREATE TABLE data_source_sync_run (
    id               VARCHAR(36) NOT NULL,
    source_id        VARCHAR(36) NOT NULL,
    trigger_kind     VARCHAR(16) NOT NULL COMMENT 'hook / schedule / manual',
    run_status       VARCHAR(16) NOT NULL COMMENT 'pending / running / success / failed',
    fetched_rows     INT NOT NULL DEFAULT 0 COMMENT '从外部取到的行数',
    written_rows     INT NOT NULL DEFAULT 0 COMMENT '写入原始数据的行数',
    updated_subjects INT NOT NULL DEFAULT 0 COMMENT '本次更新的档案数',
    updated_fields   INT NOT NULL DEFAULT 0 COMMENT '本次更新的字段数',
    error            VARCHAR(1024) NULL,
    started_at       DATETIME(6) NULL,
    finished_at      DATETIME(6) NULL,
    duration_ms      INT NOT NULL DEFAULT 0,
    created_at       DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at       DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at       DATETIME(6) NULL,
    created_by       VARCHAR(36) NULL,
    updated_by       VARCHAR(36) NULL,
    status           TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_data_source_sync_run_source (source_id, created_at),
    KEY idx_data_source_sync_run_pending (run_status, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
