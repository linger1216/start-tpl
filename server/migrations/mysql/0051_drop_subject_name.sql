-- 主体名称不再落库:名称由类型字段(姓名/名称)实时取出。
ALTER TABLE data_subject DROP INDEX idx_data_subject_type_name, DROP COLUMN subject_name;
