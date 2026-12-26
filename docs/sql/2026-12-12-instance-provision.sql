-- 实例创建（多云）基础表结构
-- 2026-12-12
-- 说明：历史 t_db_instance.id 是 int，雪花 ID 会溢出，这里统一升级为 BIGINT。

ALTER TABLE t_db_instance MODIFY COLUMN id BIGINT NOT NULL;

ALTER TABLE t_db_instance
  ADD COLUMN cloud_instance_id VARCHAR(128) NULL COMMENT '云上实例ID' AFTER instance_id,
  ADD COLUMN cloud_account VARCHAR(128) NULL COMMENT '云账号标识' AFTER cloud_provider,
  ADD COLUMN source VARCHAR(32) NOT NULL DEFAULT 'imported' COMMENT '来源：imported/provisioned',
  ADD COLUMN provision_task_id VARCHAR(64) NULL COMMENT '最近一次创建任务ID',
  ADD COLUMN region VARCHAR(64) NULL COMMENT '地域',
  ADD COLUMN vpc_id VARCHAR(64) NULL COMMENT 'VPC ID',
  ADD COLUMN subnet_id VARCHAR(64) NULL COMMENT '子网 ID',
  ADD COLUMN security_group_id VARCHAR(64) NULL COMMENT '安全组 ID',
  ADD COLUMN spec_code VARCHAR(128) NULL COMMENT '云厂商规格编码',
  ADD COLUMN storage_gb INT NULL COMMENT '存储大小(GB)',
  ADD COLUMN cpu INT NULL COMMENT 'CPU核数';

UPDATE t_db_instance
SET cloud_instance_id = instance_id
WHERE cloud_instance_id IS NULL OR cloud_instance_id = '';

CREATE UNIQUE INDEX uk_cloud_instance ON t_db_instance (cloud_provider, cloud_instance_id);

CREATE TABLE IF NOT EXISTS t_db_provision_task (
  id BIGINT NOT NULL AUTO_INCREMENT,
  task_id VARCHAR(64) NOT NULL COMMENT '任务ID',
  instance_id VARCHAR(64) NOT NULL COMMENT '平台实例ID',
  cloud_provider VARCHAR(64) NOT NULL COMMENT '云厂商',
  db_type VARCHAR(32) NOT NULL COMMENT '数据库类型',
  spec VARCHAR(64) NOT NULL DEFAULT '' COMMENT '逻辑规格',
  request_json TEXT COMMENT '创建请求（已脱敏）',
  status VARCHAR(32) NOT NULL COMMENT 'PENDING/RUNNING/SUCCEEDED/FAILED/ROLLBACK_FAILED/INTERRUPTED',
  current_step VARCHAR(64) NOT NULL DEFAULT '' COMMENT '当前步骤',
  error_message TEXT COMMENT '失败原因',
  client_token VARCHAR(64) NOT NULL COMMENT '幂等键',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  finished_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_task_id (task_id),
  UNIQUE KEY uk_client_token (client_token),
  KEY idx_instance_id (instance_id),
  KEY idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='实例创建任务';

CREATE TABLE IF NOT EXISTS t_db_provision_task_step (
  id BIGINT NOT NULL AUTO_INCREMENT,
  task_id VARCHAR(64) NOT NULL COMMENT '任务ID',
  seq INT NOT NULL COMMENT '步骤序号',
  step_name VARCHAR(64) NOT NULL COMMENT '步骤编码',
  title VARCHAR(128) NOT NULL COMMENT '步骤名称',
  status VARCHAR(32) NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING/RUNNING/SUCCEEDED/FAILED/SKIPPED',
  output_json TEXT COMMENT '步骤输出（不含密钥）',
  error_message TEXT COMMENT '失败原因',
  started_at DATETIME NULL,
  finished_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_task_seq (task_id, seq),
  KEY idx_task_status (task_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='实例创建任务步骤';
