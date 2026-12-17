-- 这张表既记源同步,也记建档工作日志,统一叫 data_log。
RENAME TABLE data_source_sync_run TO data_log;

-- 关联的是主体档案本身,不是「记录链接」,改名 data_subject_link。
RENAME TABLE data_subject_record_link TO data_subject_link;
