-- 去租户层级：组织树只保留"组织"，作用域只剩 organization / project
-- 库：t_db_iam
-- 前提：本系统为单公司内部部署，不做多租户隔离。

-- 1) 租户节点一律视为普通组织
UPDATE t_db_organization SET node_type = 'org' WHERE node_type = 'tenant';

-- 2) 角色作用域收敛：global / tenant / 空 -> organization
UPDATE t_db_role SET scope = 'organization' WHERE scope IN ('global', 'tenant', '');

-- 3) 绑定作用域同步
UPDATE t_db_user_role_binding SET scope_type = 'organization' WHERE scope_type = 'tenant';

-- 4) 去掉行为类型列（只保留 org_kind 作为展示形态）
ALTER TABLE t_db_organization DROP INDEX idx_org_node_type;
ALTER TABLE t_db_organization DROP COLUMN node_type;

-- 5) 项目表 tenant_id 保留但不再使用（预留字段，避免将来重建列）
UPDATE t_db_project SET tenant_id = 0;
