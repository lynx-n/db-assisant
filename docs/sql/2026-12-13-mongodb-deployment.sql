-- MongoDB 副本集 / 分片集部署形态
ALTER TABLE t_db_instance
    ADD COLUMN deployment_mode VARCHAR(16) NOT NULL DEFAULT '' COMMENT 'REPLSET/SHARD',
    ADD COLUMN shard_count INT NOT NULL DEFAULT 0 COMMENT 'MongoDB 分片数',
    ADD COLUMN node_count INT NOT NULL DEFAULT 0 COMMENT '每副本集节点数',
    ADD COLUMN router_count INT NOT NULL DEFAULT 0 COMMENT '路由/代理节点数（MongoDB Mongos）';

-- 如果已经执行过包含 mongos_count 的旧版本，再执行：
-- ALTER TABLE t_db_instance
--     CHANGE COLUMN mongos_count router_count INT NOT NULL DEFAULT 0 COMMENT '路由/代理节点数（MongoDB Mongos）';

-- 通用拓扑 JSON；新代码不再按数据库写 topology 列
ALTER TABLE t_db_instance
    ADD COLUMN topology_json TEXT NULL COMMENT '数据库通用拓扑 JSON（mode/groups/options）';
