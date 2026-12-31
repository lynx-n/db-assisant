package mysql

import "strings"

// createDBInstanceHourResponse 兼容按量与包年包月创建接口的返回结构。
type createDBInstanceHourResponse struct {
	DealIDs     []string `json:"DealIds"`
	InstanceIDs []string `json:"InstanceIds"`
}

type describeAccountsResponse struct {
	Items []struct {
		User string `json:"User"`
		Host string `json:"Host"`
	} `json:"Items"`
}

func isRetryableOpenWanError(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "wrongstatus") ||
		strings.Contains(text, "statusconflict") ||
		strings.Contains(text, "状态不为正常") ||
		strings.Contains(text, "operating")
}
