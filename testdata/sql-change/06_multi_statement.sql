-- 审核：通过（需先执行 02 创建测试表）
-- 执行：成功，验证任务内多条 SQL 按顺序执行
INSERT INTO change_test_order (user_id, amount) VALUES (1002, 56.78);
SELECT id, user_id, amount FROM change_test_order WHERE user_id = 1002 LIMIT 10;
