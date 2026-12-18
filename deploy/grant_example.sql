-- 平台专用 TiDB 账号授权示例（请替换用户名、密码和业务库名后由 DBA 执行）
-- 平台需要的权限：
--   1. partition_admin.*：控制面配置、计划、日志、审计、调度、锁、用户表读写
--   2. 每个被清理业务库：ALTER、DROP（执行 DROP PARTITION）
--   3. information_schema：TiDB 会按账号对业务表的权限过滤元数据可见性；如需显式授权可执行 SELECT

-- CREATE USER 'partition_mgr'@'%' IDENTIFIED BY 'ChangeMe_StrongPwd';

-- 控制面库（如平台启动时允许自动建库建表，需要 CREATE；否则由 DBA 预先用 schema.sql 初始化）
GRANT ALL PRIVILEGES ON `partition_admin`.* TO 'partition_mgr'@'%';

-- 被清理的业务库：按实际需要清理的库逐个授权（示例：db1 ~ db4）
GRANT SELECT, ALTER, DROP ON `db1`.* TO 'partition_mgr'@'%';
GRANT SELECT, ALTER, DROP ON `db2`.* TO 'partition_mgr'@'%';
GRANT SELECT, ALTER, DROP ON `db3`.* TO 'partition_mgr'@'%';
GRANT SELECT, ALTER, DROP ON `db4`.* TO 'partition_mgr'@'%';

-- 可选：显式授予 information_schema 查询权限（TiDB 支持）
GRANT SELECT ON `information_schema`.* TO 'partition_mgr'@'%';

-- FLUSH PRIVILEGES;
