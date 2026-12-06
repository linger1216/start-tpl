-- 原始数据不需要"行号":它不是业务字段,只是导入顺序的副产物。
-- 列表按写入顺序(created_at)排列即可。
ALTER TABLE data_raw_record DROP COLUMN source_row;
