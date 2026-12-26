package constant

const (
	GLOBAL_PRIVILEGES = "globalPrivileges"
	SCHEMA_PRIVILEGES = "schemaPrivileges"
)
const (
	SYS_BUSINESS_R_GLOBAL_PRIVILEGES  = "sys_business_r_global_privileges"
	SYS_BUSINESS_RW_GLOBAL_PRIVILEGES = "sys_business_rw_global_privileges"
	SYS_BUSINESS_R_SCHEMA_PRIVILEGES  = "sys_business_r_schema_privileges"
	SYS_BUSINESS_RW_SCHEMA_PRIVILEGES = "sys_business_rw_schema_privileges"
)

const (
	SYS_CONFIG_TYPE_STRING = "string"
	SYS_CONFIG_TYPE_INT    = "int"
	SYS_CONFIG_TYPE_BOOL   = "bool"
)

const (
	SYS_CONFIG_MODEL_INSTANCE       = "instance_account"
	SYS_CONFIG_MODEL_CLOUD_PROVIDER = "cloud_provider"
)

// 云厂商编码与配置 code 约定：cloud_provider_<provider>。
const (
	CLOUD_PROVIDER_TENCENT    = "tencentcloud"
	CLOUD_PROVIDER_ALIYUN     = "aliyun"
	CLOUD_PROVIDER_VOLCENGINE = "volcengine"
	CLOUD_PROVIDER_AWS        = "aws"

	CLOUD_PROVIDER_CONFIG_PREFIX  = "cloud_provider_"
	SYS_CONFIG_CODE_CLOUD_TENCENT = CLOUD_PROVIDER_CONFIG_PREFIX + CLOUD_PROVIDER_TENCENT
)
