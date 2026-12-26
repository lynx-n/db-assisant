-- SQL 变更工单增加「变更说明」字段，可重复执行。
SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 't_db_audit_task'
    AND COLUMN_NAME = 'remark'
);
SET @ddl := IF(@col_exists = 0,
  'ALTER TABLE `t_db_audit_task` ADD COLUMN `remark` VARCHAR(500) NOT NULL DEFAULT '''' COMMENT ''变更说明'' AFTER `file_size`',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
