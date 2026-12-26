-- 审核：通过（需先执行 02 创建测试表）
-- 执行：成功
-- 用途：验证 UPDATE 任务执行
UPDATE change_test_order SET amount = 99.99 WHERE user_id = 1001;
