-- 术语统一：把"法律形态"和"层级角色"拆成两个字段
-- 库：t_db_iam
--
--   org_kind  = 展示用形态（group/company/department/team/business_unit）
--   node_type = 行为与权限判定（tenant / org / project）
--
-- 执行前请确认 t_db_organization.type 仍然是旧列名。

-- 1) 旧列改名
ALTER TABLE t_db_organization
  CHANGE COLUMN type org_kind VARCHAR(255) NOT NULL DEFAULT 'department';

-- 2) 新增行为类型
ALTER TABLE t_db_organization
  ADD COLUMN node_type VARCHAR(32) NOT NULL DEFAULT 'org' AFTER org_kind;

-- 3) 回填：depth 0 = 租户；原本 type='project' = 项目；其余 = 组织
UPDATE t_db_organization SET node_type = 'tenant'  WHERE depth = 0;
UPDATE t_db_organization SET node_type = 'org'     WHERE depth > 0 AND org_kind <> 'project';
UPDATE t_db_organization SET node_type = 'project' WHERE org_kind = 'project';

-- 4) 索引
ALTER TABLE t_db_organization ADD INDEX idx_org_node_type (node_type);
