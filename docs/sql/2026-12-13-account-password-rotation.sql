-- 系统账号密码轮换
ALTER TABLE t_db_account
  ADD COLUMN password_updated_at TIMESTAMP NULL COMMENT '最近一次密码修改时间',
  ADD COLUMN password_rotation_months INT NOT NULL DEFAULT 0 COMMENT '密码轮换周期（月），0 表示不自动轮换',
  ADD COLUMN password_next_rotation_at TIMESTAMP NULL COMMENT '下次自动改密时间',
  ADD COLUMN rotation_lock_until TIMESTAMP NULL COMMENT '轮换任务占锁到期时间',
  ADD COLUMN rotation_error VARCHAR(512) NULL COMMENT '最近一次轮换失败原因';

-- 历史系统账号默认 6 个月轮换
UPDATE t_db_account
SET password_updated_at = COALESCE(updated_at, created_at),
    password_rotation_months = 6,
    password_next_rotation_at = DATE_ADD(GREATEST(COALESCE(updated_at, created_at), NOW()), INTERVAL 6 MONTH)
WHERE account_category = 'sys'
  AND (password_rotation_months = 0 OR password_rotation_months IS NULL);
