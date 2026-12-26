CREATE TABLE IF NOT EXISTS t_db_scheduled_job (
  id BIGINT NOT NULL AUTO_INCREMENT,
  name VARCHAR(128) NOT NULL,
  handler_key VARCHAR(128) NOT NULL,
  cron_expr VARCHAR(64) NOT NULL,
  timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Shanghai',
  payload_json TEXT NULL,
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  timeout_seconds INT NOT NULL DEFAULT 300,
  max_retries INT NOT NULL DEFAULT 0,
  concurrency_policy VARCHAR(16) NOT NULL DEFAULT 'skip',
  next_run_at DATETIME NULL,
  last_run_at DATETIME NULL,
  last_status VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  last_error VARCHAR(1024) NULL,
  created_by VARCHAR(128) NOT NULL DEFAULT 'system',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_handler_key (handler_key),
  KEY idx_due (enabled, next_run_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS t_db_scheduled_job_run (
  id BIGINT NOT NULL AUTO_INCREMENT,
  job_id BIGINT NOT NULL,
  trigger_type VARCHAR(16) NOT NULL,
  status VARCHAR(16) NOT NULL,
  started_at DATETIME NOT NULL,
  finished_at DATETIME NULL,
  duration_ms BIGINT NOT NULL DEFAULT 0,
  output TEXT NULL,
  error VARCHAR(2048) NULL,
  trace_id VARCHAR(64) NULL,
  PRIMARY KEY (id),
  KEY idx_job_started (job_id, started_at),
  KEY idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
