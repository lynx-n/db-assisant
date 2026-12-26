-- 用户账号：允许 email/phone 为空且唯一（MySQL 唯一索引允许多个 NULL）
-- 库：t_db_iam

ALTER TABLE t_db_user
  MODIFY email VARCHAR(255) NULL,
  MODIFY phone VARCHAR(20) NULL;

-- 把历史空字符串归一为 NULL，否则唯一索引会因多个 '' 冲突
UPDATE t_db_user SET email = NULLIF(email, ''), phone = NULLIF(phone, '');

-- 说明：新用户密码由服务写入 bcrypt 哈希；历史明文密码会在首次登录成功后
-- 自动升级为哈希（见 repository.CheckUserPassword）。
