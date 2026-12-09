-- 运行记录区分「更新已有档案」和「新建档案」:只报更新数时,建档轮次看起来像什么都没写。
ALTER TABLE data_source_sync_run
    ADD COLUMN created_subjects INT NOT NULL DEFAULT 0 COMMENT '本次新建的档案数' AFTER updated_subjects;
