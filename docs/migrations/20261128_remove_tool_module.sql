-- 彻底移除“系统工具”模块（表单构建、代码生成、系统接口）及其旧表。
-- 执行前请备份数据库；确认没有业务数据依赖 gen_table / gen_table_column。
DELETE rm
FROM sys_role_menu rm
JOIN sys_menu m ON m.id = rm.menu_id
WHERE m.path = 'tool'
   OR m.component LIKE 'tool/%'
   OR m.perms LIKE 'tool:%';

DELETE FROM sys_menu
WHERE path = 'tool'
   OR component LIKE 'tool/%'
   OR perms LIKE 'tool:%';

DROP TABLE IF EXISTS gen_table_column;
DROP TABLE IF EXISTS gen_table;
