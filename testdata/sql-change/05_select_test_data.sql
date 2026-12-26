-- 审核：通过（需先执行 02 创建测试表）
-- 执行：成功
-- 用途：验证 SELECT 执行；当前执行结果不保存查询结果集
SELECT id, user_id, amount FROM change_test_order WHERE user_id = 1001 LIMIT 10;
