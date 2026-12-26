package config

const (
	msgAKSKMissing       = "云厂商 %s 未配置 AK/SK"
	msgNetworkIncomplete = "VPC 和子网必须同时配置（vpcId=%q, subnetId=%q）"
	msgConfigParseFailed = "解析云厂商配置 %s 失败: %w"
	msgConfigNotFound    = "%w: %s"
	msgNoSpecs           = "%w: %s 没有配置任何规格"
	msgNoDefaultSpec     = "%w: 未指定规格且没有默认规格"
	msgSpecNotSupport    = "%w: %s"
)
