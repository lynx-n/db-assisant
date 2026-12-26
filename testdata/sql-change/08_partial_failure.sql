-- 审核：通过（需先执行 02 创建测试表）
-- 执行：第一条成功，第二条因字段不存在失败，第三条保持待执行
-- 用途：验证任务级执行遇错停止、明细 FAILED、后续 SQL 保持 PENDING
INSERT INTO change_test_order (user_id, amount) VALUES (1003, 10.00);
INSERT INTO change_test_order (user_id, amount, no_such_column) VALUES (1004, 20.00, 1);
INSERT INTO change_test_order (user_id, amount) VALUES (1005, 30.00);
