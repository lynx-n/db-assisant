-- SQL 审核接入 change-service 所需字段。
-- 1. t_db_audit_task_detail 增加 database_name（与 AuditTaskDetail 模型对齐）
-- 2. t_db_audit_task_detail 增加 audit_result，保存该语句命中的规则说明
-- 使用 information_schema 判断列是否存在，可重复执行。

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 't_db_audit_task_detail'
    AND COLUMN_NAME = 'database_name'
);
SET @ddl := IF(@col_exists = 0,
  'ALTER TABLE `t_db_audit_task_detail` ADD COLUMN `database_name` VARCHAR(255) NULL COMMENT ''涉及的数据库名'' AFTER `table_name`',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 't_db_audit_task_detail'
    AND COLUMN_NAME = 'audit_result'
);
SET @ddl := IF(@col_exists = 0,
  'ALTER TABLE `t_db_audit_task_detail` ADD COLUMN `audit_result` TEXT NULL COMMENT ''规则审核结果'' AFTER `execution_result`',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 已有明细从所属审核任务回填 database_name。
UPDATE `t_db_audit_task_detail` d
JOIN `t_db_audit_task` t ON d.`audit_task_id` = t.`id`
SET d.`database_name` = t.`schema_name`
WHERE (d.`database_name` IS NULL OR d.`database_name` = '')
  AND t.`schema_name` IS NOT NULL
  AND t.`schema_name` <> '';
