-- 通知投递的 Cron 固定按东八区计算,管理端不可修改。
update `sys_scheduled_job`
   set `timezone` = 'Asia/Shanghai', `updated_at` = now()
 where `handler` = 'notice.delivery'
   and `deleted_at` is null
   and `timezone` <> 'Asia/Shanghai';
