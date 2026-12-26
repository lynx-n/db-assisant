-- SQL 变更执行任务记录。
-- 一条审核任务可有多次执行记录；同一时间只允许一条执行中记录。
-- session_id 记录数据库侧的真实连接 ID，用于精确 KILL 会话。

CREATE TABLE IF NOT EXISTS `t_db_audit_execution_task` (
  `id` BIGINT NOT NULL,
  `audit_task_id` BIGINT NOT NULL,
  `instance_id` VARCHAR(255) NOT NULL DEFAULT '',
  `schema_name` VARCHAR(255) NOT NULL DEFAULT '',
  `db_type` VARCHAR(32) NOT NULL DEFAULT '',
  `status` VARCHAR(20) NOT NULL DEFAULT 'PENDING',
  `session_id` VARCHAR(128) NOT NULL DEFAULT '',
  `cancel_requested` TINYINT(1) NOT NULL DEFAULT 0,
  `cancel_requested_by` VARCHAR(100) NOT NULL DEFAULT '',
  `cancel_requested_at` DATETIME NULL,
  `total_statements` INT NOT NULL DEFAULT 0,
  `executed_statements` INT NOT NULL DEFAULT 0,
  `success_statements` INT NOT NULL DEFAULT 0,
  `failed_statements` INT NOT NULL DEFAULT 0,
  `cancelled_statements` INT NOT NULL DEFAULT 0,
  `executed_by` VARCHAR(100) NOT NULL DEFAULT '',
  `started_at` DATETIME NULL,
  `finished_at` DATETIME NULL,
  `error_message` TEXT NULL,
  `created_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_execution_audit_task` (`audit_task_id`),
  KEY `idx_execution_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='SQL变更执行任务';

-- 明细记录所属执行任务。
SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 't_db_audit_task_detail'
    AND COLUMN_NAME = 'execution_task_id'
);
SET @ddl := IF(@col_exists = 0,
  'ALTER TABLE `t_db_audit_task_detail` ADD COLUMN `execution_task_id` BIGINT NULL COMMENT ''执行任务ID'' AFTER `executed_time`',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
