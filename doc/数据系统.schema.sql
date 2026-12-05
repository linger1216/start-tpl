-- 数据系统 MySQL 8.4 / InnoDB 设计评审稿。应用生成 VARCHAR(36) ID。
-- 应用数据库连接使用 UTC。表间引用由服务层校验。

CREATE TABLE data_source (
    id           VARCHAR(36) NOT NULL,
    name         VARCHAR(128) NOT NULL,
    source_type  VARCHAR(24) NOT NULL COMMENT '首版 excel',
    config_json  JSON NOT NULL COMMENT 'Excel 工作表、表头和有效输入字段',
    share        TINYINT NOT NULL DEFAULT 0 COMMENT '授权范围内是否共享配置',
    created_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at  DATETIME(6) NULL,
    created_by  VARCHAR(36) NULL,
    updated_by  VARCHAR(36) NULL,
    status      TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE data_pipeline (
    id           VARCHAR(36) NOT NULL,
    source_id    VARCHAR(36) NOT NULL,
    name         VARCHAR(128) NOT NULL,
    steps_json   JSON NOT NULL COMMENT '按序执行的字段治理步骤',
    output_json  JSON NOT NULL COMMENT '治理输出字段、类型和约束',
    share        TINYINT NOT NULL DEFAULT 0 COMMENT '授权范围内是否共享配置',
    created_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at  DATETIME(6) NULL,
    created_by  VARCHAR(36) NULL,
    updated_by  VARCHAR(36) NULL,
    status      TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_data_pipeline_source (source_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE data_mapping (
    id                   VARCHAR(36) NOT NULL,
    pipeline_id          VARCHAR(36) NOT NULL,
    name                 VARCHAR(128) NOT NULL,
    target_subject_type  VARCHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    mapping_json         JSON NOT NULL COMMENT '主体查找策略数组、字段映射及写入模式',
    created_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at  DATETIME(6) NULL,
    created_by  VARCHAR(36) NULL,
    updated_by  VARCHAR(36) NULL,
    status      TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_data_mapping_pipeline (pipeline_id, status, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE data_subject (
    id            VARCHAR(36) NOT NULL,
    subject_name  VARCHAR(128) NOT NULL,
    subject_type  VARCHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    attrs_json    JSON NOT NULL COMMENT '字段定义和当前值',
    history_json  JSON NOT NULL COMMENT '按字段依次保存生效值、更新时间和来源',
    created_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at  DATETIME(6) NULL,
    created_by  VARCHAR(36) NULL,
    updated_by  VARCHAR(36) NULL,
    status      TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_data_subject_type_name (subject_type, subject_name, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
