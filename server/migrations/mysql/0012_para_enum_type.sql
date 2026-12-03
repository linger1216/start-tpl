-- 枚举类参数统一使用类型 5(下拉选项);选项配置只对类型 5 生效。
update sys_para set para_type = 5 where para_key in ('login.captcha_enabled', 'log.enabled');
update sys_para set para_type = 5 where para_key in ('ui.sidebar.collapsed_mode', 'page.size');
