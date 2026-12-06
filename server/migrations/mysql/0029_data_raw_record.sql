-- 原始数据:按数据源导入的逐行原始记录,可按数据源增删改查。
-- cells_json 是「业务键 → 原始单元格文本」的对象,键集合由数据源的有效列决定。
-- 导入模式(覆盖/追加)只影响写入,不落在这里。

CREATE TABLE data_raw_record (
    id           VARCHAR(36) NOT NULL,
    source_id    VARCHAR(36) NOT NULL,
    source_row   INT NOT NULL COMMENT '导入时在源文件里的行号',
    cells_json   JSON NOT NULL COMMENT '业务键 → 原始单元格文本',
    created_at   DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at   DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at   DATETIME(6) NULL,
    created_by   VARCHAR(36) NULL,
    updated_by   VARCHAR(36) NULL,
    status       TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_data_raw_source_row (source_id, source_row, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
