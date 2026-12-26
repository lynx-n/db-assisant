-- 平台实例 ID 改为裸雪花 ID（不再拼 inst- 前缀），并给 instance_id 建索引
-- 库：db_assistant

-- 1) 详情/变更/节点查询都按 instance_id 过滤，此前 t_db_instance 上没有该索引
ALTER TABLE t_db_instance ADD UNIQUE KEY uk_instance_id (instance_id);

-- 2) 存量数据（可选）：把历史 inst-xxx 归一成裸雪花
--    注意 t_db_instance_node.instance_id、t_db_provision_task.instance_id 也存了同一个值，
--    必须先确认没有其它引用，再按下面顺序执行；建议在低峰期、并做好备份。
-- UPDATE t_db_instance        SET instance_id = SUBSTRING(instance_id, 6) WHERE instance_id LIKE 'inst-%';
-- UPDATE t_db_instance_node   SET instance_id = SUBSTRING(instance_id, 6) WHERE instance_id LIKE 'inst-%';
-- UPDATE t_db_provision_task  SET instance_id = SUBSTRING(instance_id, 6) WHERE instance_id LIKE 'inst-%';

-- 3) 说明
--    - 新建实例的 instance_id = 雪花主键 id 的十进制字符串（一个实例一个身份）。
--    - 云上 ID 仍是 cloud_instance_id（cdb-xxx / i-xxx），两者语义不同，不要混用。
--    - 若后续要做 BIGINT 迁移：因为 instance_id 现在恒等于 id，可直接改用 id（bigint 主键）
--      做查询与关联，instance_id 仅作对外展示别名；索引键从 ~19 字节降到 8 字节。
