CREATE TABLE IF NOT EXISTS t_db_instance_operation_step (
  id BIGINT NOT NULL AUTO_INCREMENT,
  operation_id VARCHAR(64) NOT NULL,
  seq INT NOT NULL,
  step_name VARCHAR(64) NOT NULL,
  title VARCHAR(128) NOT NULL,
  status VARCHAR(16) NOT NULL,
  output_json TEXT NULL,
  error_message VARCHAR(2048) NULL,
  started_at DATETIME NULL,
  finished_at DATETIME NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_operation_step (operation_id, seq),
  KEY idx_operation_step_operation (operation_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
