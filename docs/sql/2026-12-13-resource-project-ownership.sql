ALTER TABLE t_db_instance
  ADD COLUMN project_id BIGINT NOT NULL DEFAULT 0 AFTER cloud_account;
CREATE INDEX idx_instance_project ON t_db_instance (project_id);

ALTER TABLE t_db_provision_task
  ADD COLUMN project_id BIGINT NOT NULL DEFAULT 0 AFTER instance_id;
CREATE INDEX idx_provision_task_project ON t_db_provision_task (project_id);
