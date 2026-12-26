-- 审核：通过（需先执行 02 创建测试表）
-- 执行：成功
-- 用途：验证 INSERT 任务执行
INSERT INTO change_test_order (user_id, amount) VALUES (1001, 12.34);
