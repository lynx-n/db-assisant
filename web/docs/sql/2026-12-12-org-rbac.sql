-- 企业版权限模型：单一组织树 + 作用域角色
-- 库：t_db_iam
--
-- 约定：
--   租户 = organization 的根节点（depth = 0，type ∈ group|company）
--   组织/部门 = 中间节点（depth >= 1，type ∈ department|team|business_unit）
--   项目 = type = 'project' 的节点，资源归属于项目
--
-- 本脚本可重复执行。

-- 1) 组织表补充查询索引（type 已由 MySQL 生成普通索引，这里补组合索引）
CREATE INDEX idx_org_type_depth ON t_db_organization (type, depth);

-- 2) 存量 t_db_projectss 迁移为 type='project' 的组织节点，挂到根租户下
--    仅迁移 code 不冲突的记录；迁移后该表不再读写（代码中已无引用）。
INSERT IGNORE INTO t_db_organization
  (uuid, name, code, description, type, parent_id, ancestor_path, depth,
   sort_order, creator_id, is_active, created_time, updated_time, is_deleted)
SELECT
  '', p.name, p.code, p.description, 'project',
  (SELECT id FROM t_db_organization WHERE depth = 0 ORDER BY id LIMIT 1),
  CONCAT('/', (SELECT id FROM t_db_organization WHERE depth = 0 ORDER BY id LIMIT 1)),
  1, 0, p.creator_id, 1, NOW(), NOW(), 1
FROM t_db_projectss p
WHERE NOT EXISTS (SELECT 1 FROM t_db_organization o WHERE o.code = p.code);

-- 3) 作用域角色绑定表（标准成员模型），代码通过它授予 global/organization/project 角色
--    表已存在则不会重复创建。
CREATE TABLE IF NOT EXISTS t_db_user_organization_roles (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  organization_id BIGINT UNSIGNED NOT NULL,
  role_id BIGINT UNSIGNED NOT NULL,
  granted_by BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at TIMESTAMP NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_user_org_role (user_id, organization_id, role_id),
  KEY idx_user (user_id),
  KEY idx_org (organization_id),
  KEY idx_role (role_id),
  KEY idx_deleted (deleted_at)
);
