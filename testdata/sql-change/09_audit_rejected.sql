-- 审核：拒绝（DROP TABLE 命中错误级规则）
-- 执行：审核拒绝后不能执行
-- 用途：验证审核展示和“审核未通过禁止执行”门禁
DROP TABLE IF EXISTS change_test_order;
