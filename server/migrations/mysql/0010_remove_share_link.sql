-- 移除旧访客外链模块:按钮权限、按钮菜单、令牌表。
delete from sys_casbin_rule
 where v1 in (
   select concat('menu:', id) from sys_menu
    where path like '#perm/sys:shareToken:%'
       or path like '#perm/sys:shareLink:%'
 );
delete from sys_menu
 where path like '#perm/sys:shareToken:%'
    or path like '#perm/sys:shareLink:%';
drop table if exists sys_share_link;
