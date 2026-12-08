-- 上一次成功同步取到的数据指纹。整批内容没变就跳过原始数据重写与档案更新,
-- 避免定时轮询每次都删了重插。
ALTER TABLE data_source ADD COLUMN last_sync_hash VARCHAR(64) NULL;

-- 这一次同步的数据有没有变化。取到行数相同不代表内容相同,前端靠它区分。
ALTER TABLE data_source_sync_run ADD COLUMN data_changed TINYINT(1) NOT NULL DEFAULT 1;
