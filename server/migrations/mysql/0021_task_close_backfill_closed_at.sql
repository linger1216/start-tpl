-- 从任务快照回填终态时间;可重复执行。
update `tc_task` t
   set t.`closed_at` = ifnull(t.`updated_at`, now())
 where t.`closed_at` is null
   and exists (
     select 1
       from json_table(t.`payload`, '$.workflow.statuses[*]' columns (
         `value` varchar(32) path '$.value',
         `terminal` tinyint path '$.terminal'
       )) j
      where j.`value` collate utf8mb4_unicode_ci = t.`flow_status` and j.`terminal` = 1
   );
