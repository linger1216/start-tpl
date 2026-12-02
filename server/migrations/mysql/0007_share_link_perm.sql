-- 访客外链资源改名后的权限码同步。
update sys_menu set perm = replace(perm, 'sys:shareToken:', 'sys:shareLink:') where perm like 'sys:shareToken:%';
