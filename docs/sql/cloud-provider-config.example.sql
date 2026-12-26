-- 云厂商配置模板（不要把真实 AK/SK 提交到仓库）
-- 用法：
--   1. 复制本文件到本地，替换 <...> 占位符；
--   2. 执行 mysql -u... -p db_assistant < 本文件；
--   3. 页面上的“创建实例”会自动读取这条配置。
--
-- config_code 约定：cloud_provider_<provider>
-- 首版已实现的 provider：tencentcloud（腾讯云 CDB MySQL）

INSERT INTO t_db_sys_config
(id, config_model, config_code, config_name, config_type, config_value, config_desc, pre_config_value, is_deleted, create_time, update_time, last_operator)
VALUES (
  'cloud_provider_tencentcloud',
  'cloud_provider',
  'cloud_provider_tencentcloud',
  '腾讯云 CDB 配置',
  'json',
  '{
    "provider": "tencentcloud",
    "displayName": "腾讯云",
    "accountName": "default",
    "secretId": "<TENCENT_SECRET_ID>",
    "secretKey": "<TENCENT_SECRET_KEY>",
    "region": "ap-guangzhou",
    "zone": "ap-guangzhou-6",
    "vpcId": "<VPC_ID>",
    "subnetId": "<SUBNET_ID>",
    "securityGroupId": "<SECURITY_GROUP_ID>",
    "publicAccess": true,
    "clientCIDRs": ["<STABLE_EGRESS_IP>/32"],
    "projectId": 0,
    "port": 3306,
    "defaultEngineVersion": "8.0",
    "defaultSpec": "2C4G",
    "endpoint": "cdb.tencentcloudapi.com",
    "waitTimeoutSeconds": 1800,
    "pollIntervalSeconds": 10,
    "specs": [
      {"logicalSpec": "1C1G", "displayName": "1核1G", "memoryMB": 1000, "cpu": 1, "volumeGB": 100, "deviceType": "UNIVERSAL", "engineVersion": "8.0"},
      {"logicalSpec": "1C2G", "displayName": "1核2G", "memoryMB": 2000, "cpu": 1, "volumeGB": 100, "deviceType": "UNIVERSAL", "engineVersion": "8.0"},
      {"logicalSpec": "2C4G", "displayName": "2核4G", "memoryMB": 4000, "cpu": 2, "volumeGB": 100, "deviceType": "UNIVERSAL", "engineVersion": "8.0"},
      {"logicalSpec": "4C8G", "displayName": "4核8G", "memoryMB": 8000, "cpu": 4, "volumeGB": 200, "deviceType": "UNIVERSAL", "engineVersion": "8.0"},
      {"logicalSpec": "4C16G", "displayName": "4核16G", "memoryMB": 16000, "cpu": 4, "volumeGB": 200, "deviceType": "UNIVERSAL", "engineVersion": "8.0"},
      {"logicalSpec": "8C32G", "displayName": "8核32G", "memoryMB": 32000, "cpu": 8, "volumeGB": 500, "deviceType": "UNIVERSAL", "engineVersion": "8.0"}
    ]
  }',
  '腾讯云 CDB 默认账号、VPC、子网、安全组、管理端白名单和逻辑规格映射',
  NULL,
  0,
  NOW(),
  NOW(),
  'system'
)
ON DUPLICATE KEY UPDATE
  config_model = VALUES(config_model),
  config_name = VALUES(config_name),
  config_type = VALUES(config_type),
  config_value = VALUES(config_value),
  config_desc = VALUES(config_desc),
  is_deleted = 0,
  update_time = NOW();
