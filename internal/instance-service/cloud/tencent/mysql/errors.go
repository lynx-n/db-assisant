package mysql

const (
	msgConfigEmpty           = "云配置为空"
	msgSystemAccountsMissing = "系统账号初始化器未配置"
	msgOpenWanFailed         = "开通外网访问失败: %w"
	msgPublicEndpointTimeout = "等待外网访问地址超时"
	msgSpecMemoryMissing     = "规格内存未配置"
	msgSpecVolumeMissing     = "规格存储未配置"
	msgPrecheckFailed        = "创建前预检失败: %w"
	msgCreateFailed          = "调用 CreateDBInstanceHour 失败: %w"
	msgCreateDecodeFailed    = "解析 CreateDBInstanceHour 响应失败: %w"
	msgCreateNoInstanceID    = "腾讯云未返回实例 ID，DealIds=%v"
	msgCreateUpdateFailed    = "实例已创建（%s），但回写云上 ID 失败: %w"
	msgDescribeDecodeFailed  = "解析 DescribeDBInstances 响应失败: %w"
	msgIsolateFailed         = "隔离实例失败: %w"
	msgIsolateTimeout        = "等待实例进入隔离状态超时，请到腾讯云控制台确认 %s"
	msgOfflineFailed         = "下线实例失败: %w"
	msgWhitelistFailed       = "绑定安全组失败: %w"
	msgAccountQueryFailed    = "查询管理员账号失败: %w"
	msgAccountDecodeFailed   = "解析 DescribeAccounts 响应失败: %w"
	msgAdminAccountNotFound  = "实例中未找到管理员账号 %s"
	msgUnknownStatus         = "status_%d"
)
