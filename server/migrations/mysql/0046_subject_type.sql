-- 主体类型定义从「停用的占位档案」独立成表:类型名与字段结构不再借用某份档案承载。
-- data_subject.subject_type 仍是类型码;这张表解释这个码显示成什么、有哪些字段。
CREATE TABLE IF NOT EXISTS data_subject_type (
    id          VARCHAR(36) NOT NULL,
    code        VARCHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT '程序里的类型码,如 people',
    name        VARCHAR(128) NOT NULL COMMENT '显示名,如 人',
    fields_json JSON NOT NULL COMMENT '字段定义:[{key,label,type}]',
    created_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at  DATETIME(6) NULL,
    created_by  VARCHAR(36) NULL,
    updated_by  VARCHAR(36) NULL,
    status      TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_data_subject_type_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='主体类型定义';
