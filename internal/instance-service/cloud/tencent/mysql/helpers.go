package mysql

import "strings"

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
