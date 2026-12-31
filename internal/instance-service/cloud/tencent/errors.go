package tencent

const (
	msgMarshalPayload     = "序列化请求失败: %w"
	msgBuildRequest       = "构建请求失败: %w"
	msgDecodeResponse     = "解析响应失败: %w (body: %s)"
	msgEmptyResponse      = "接口返回空响应: %s"
	msgDecodeResponseMeta = "解析响应头失败: %w"
	msgAPIErrorWithID     = "腾讯云 API %s: %s (requestId=%s)"
	msgAPIError           = "腾讯云 API %s: %s"
)
