-- 治理算子:可复用的治理规则模板(操作 + 参数),治理步骤引用它并绑定实际字段。
-- 引用策略:改算子参数,所有引用它的治理步骤同步生效;被引用时禁止删除。

CREATE TABLE data_operator (
    id           VARCHAR(36) NOT NULL,
    name         VARCHAR(128) NOT NULL,
    op           VARCHAR(32) NOT NULL COMMENT 'trim / normalize_date / split_contact',
    params_json  JSON NOT NULL COMMENT '算子参数,如日期格式列表',
    share        TINYINT NOT NULL DEFAULT 0 COMMENT '授权范围内是否共享配置',
    created_at   DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at   DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at   DATETIME(6) NULL,
    created_by   VARCHAR(36) NULL,
    updated_by   VARCHAR(36) NULL,
    status       TINYINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    KEY idx_data_operator_op (op, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
