-- 主体档案与原始记录的关联。仅关联型映射写入,原始数据本身不复制进档案。
CREATE TABLE IF NOT EXISTS data_subject_record_link (
  id varchar(36) NOT NULL,
  subject_id varchar(36) NOT NULL,
  raw_record_id varchar(36) NOT NULL,
  source_id varchar(36) NOT NULL,
  mapping_id varchar(36) NOT NULL,
  status tinyint NOT NULL DEFAULT 1,
  created_at datetime(6) NULL,
  updated_at datetime(6) NULL,
  deleted_at datetime(6) NULL,
  created_by varchar(36) NULL,
  updated_by varchar(36) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_subject_raw_mapping (subject_id, raw_record_id, mapping_id),
  KEY idx_subject (subject_id),
  KEY idx_raw (raw_record_id),
  KEY idx_mapping (mapping_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
