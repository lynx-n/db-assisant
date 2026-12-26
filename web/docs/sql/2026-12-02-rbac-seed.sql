-- RBAC 初始化：组织表补 uuid 列 + 业务模块权限码 + 绑定到系统管理员
-- 库：t_db_iam（使用前请确认）

ALTER TABLE t_db_organization ADD COLUMN uuid varchar(64) NOT NULL DEFAULT '' AFTER id;

INSERT IGNORE INTO t_db_permission (code,name,description,resource,action,module,is_system) VALUES
('instance:read','查看实例','实例列表、详情与节点信息','instance','read','实例管理',1),
('instance:write','管理实例','纳管、编辑、删除实例','instance','write','实例管理',1),
('schema:read','查看数据库','查看 Schema 列表','schema','read','实例管理',1),
('schema:write','管理数据库','新建与删除 Schema','schema','write','实例管理',1),
('account:read','查看账号','查看实例账号与权限','account','read','实例管理',1),
('account:grant','账号授权','授予或回收账号权限','account','grant','实例管理',1),
('change:read','查看变更','在线变更与 GH-OST 记录','change','read','变更管理',1),
('change:write','提交变更','创建与审批变更单','change','write','变更管理',1),
('query:execute','执行查询','使用查询控制台执行 SQL','query','execute','数据查询',1),
('inspection:read','查看巡检','健康巡检与报告','inspection','read','健康巡检',1),
('diagnosis:read','查看诊断','会话、空间、慢日志','diagnosis','read','智能诊断',1),
('system:config','系统配置','平台参数与开关','system','config','系统设置',1);

-- 绑定到 R_SUPER（role_id = 1）
INSERT IGNORE INTO t_db_role_permission (role_id, permission_id, created_time)
SELECT 1, id, NOW() FROM t_db_permission
WHERE code IN ('instance:read','instance:write','schema:read','schema:write',
               'account:read','account:grant','change:read','change:write',
               'query:execute','inspection:read','diagnosis:read','system:config');
