-- 报表报告(BI)第一批增强:引用数据系统数据源 / 内置数据集、主体类型时间索引
-- 只追加字段与索引,不修改 0001~0003 已建结构。

ALTER TABLE `bi_data_source`
  ADD COLUMN `ref_id` varchar(64) NOT NULL DEFAULT '' COMMENT '引用来源:数据系统数据源 id / 主体类型 code' AFTER `connection_json`,
  ADD KEY `idx_bi_data_source_ref` (`created_by`,`source_type`,`ref_id`);

ALTER TABLE `data_subject`
  ADD INDEX `idx_data_subject_type_time` (`subject_type`,`updated_at`);
