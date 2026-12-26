-- 【草案，未执行】业务资源按项目归属，供后续鉴权过滤使用
-- 命名遵循 enterprise-rbac.md §6.3：tenant_id / project_id / project_path

ALTER TABLE t_db_instance
  ADD COLUMN tenant_id  BIGINT UNSIGNED NULL AFTER id,
  ADD COLUMN project_id BIGINT UNSIGNED NULL AFTER tenant_id,
  ADD COLUMN project_path VARCHAR(512) NULL AFTER project_id,
  ADD INDEX idx_instance_project (project_id),
  ADD INDEX idx_instance_path (project_path(191));

-- 存量实例先挂到默认项目（执行前请确认目标项目 id）
-- UPDATE t_db_instance SET project_id = <projectId>, tenant_id = <tenantId>,
--   project_path = CONCAT('/', <tenantId>, '/', <projectId>) WHERE project_id IS NULL;

-- 变更任务同理
ALTER TABLE t_db_change_task
  ADD COLUMN tenant_id  BIGINT UNSIGNED NULL,
  ADD COLUMN project_id BIGINT UNSIGNED NULL,
  ADD COLUMN project_path VARCHAR(512) NULL;

-- 鉴权查询示例：当前项目及其子树的资源
-- SELECT * FROM t_db_instance
--  WHERE project_path LIKE CONCAT((SELECT ancestor_path FROM t_db_organization WHERE id = ?), '%');
