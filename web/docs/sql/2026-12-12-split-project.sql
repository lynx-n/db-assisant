-- 项目独立成表：组织树只保留 tenant / org，项目移出到 t_db_project
-- 库：t_db_iam（可重复执行的部分已注明）

-- 1) 项目表
CREATE TABLE IF NOT EXISTS t_db_project (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  tenant_id       BIGINT UNSIGNED NOT NULL,           -- 所属租户（隔离边界）
  organization_id BIGINT UNSIGNED NOT NULL,           -- 归属组织（部门/团队）
  name            VARCHAR(128) NOT NULL,
  code            VARCHAR(64)  NOT NULL,
  description     TEXT NULL,
  status          VARCHAR(32)  NOT NULL DEFAULT 'active', -- planning/active/archived
  is_public       TINYINT(1)   NOT NULL DEFAULT 0,
  manager_id      BIGINT UNSIGNED NULL,
  creator_id      BIGINT UNSIGNED NOT NULL,
  start_date      DATE NULL,
  end_date        DATE NULL,
  created_time    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_time    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at      TIMESTAMP NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_project_code (code),
  KEY idx_project_org (organization_id),
  KEY idx_project_tenant (tenant_id),
  KEY idx_project_deleted (deleted_at)
);

-- 2) 把组织树里 node_type='project' 的节点迁到 t_db_project
INSERT INTO t_db_project
  (tenant_id, organization_id, name, code, description, status, manager_id, creator_id, created_time, updated_time)
SELECT
  COALESCE((SELECT r.id FROM t_db_organization r WHERE r.depth = 0 ORDER BY r.id LIMIT 1),
           o.parent_id),
  o.parent_id, o.name, o.code, o.description, 'active',
  NULLIF(o.manager_id, 0), o.creator_id, o.created_time, o.updated_time
FROM t_db_organization o
WHERE o.node_type = 'project' AND o.is_deleted = 1
ON DUPLICATE KEY UPDATE name = VALUES(name), organization_id = VALUES(organization_id);

-- 3) 角色绑定表改为作用域模型：scope_type + scope_id
RENAME TABLE t_db_user_organization_roles TO t_db_user_role_binding;
ALTER TABLE t_db_user_role_binding
  ADD COLUMN scope_type VARCHAR(32) NOT NULL DEFAULT 'organization' AFTER user_id,
  CHANGE COLUMN organization_id scope_id BIGINT UNSIGNED NOT NULL;

-- 4) 原先绑在"项目节点"上的授权，重定向到新项目
UPDATE t_db_user_role_binding b
JOIN t_db_organization o ON o.id = b.scope_id
JOIN t_db_project p ON p.code = o.code
SET b.scope_type = 'project', b.scope_id = p.id
WHERE o.node_type = 'project';

-- 5) 唯一键按新作用域重建
ALTER TABLE t_db_user_role_binding DROP INDEX uk_user_id_org_id,
  ADD UNIQUE KEY uk_user_scope_role (user_id, scope_type, scope_id, role_id);

-- 6) 组织树不再保留项目节点（本库约定 is_deleted=1 为有效，0 为已删除）
UPDATE t_db_organization SET is_deleted = 0 WHERE node_type = 'project';

-- 7) 原先绑在租户节点上的授权，scope_type 应为 tenant
UPDATE t_db_user_role_binding b JOIN t_db_organization o ON o.id = b.scope_id
SET b.scope_type = 'tenant' WHERE o.node_type = 'tenant' AND b.scope_type = 'organization';
