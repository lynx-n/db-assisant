package provision

import "errors"

// SkipStepError 表示该步骤在当前云/当前请求下不需要执行。
type SkipStepError struct{ Reason string }

func (e *SkipStepError) Error() string { return e.Reason }

func SkipStep(reason string) error { return &SkipStepError{Reason: reason} }

func IsSkipStep(err error) (bool, string) {
	if err == nil {
		return false, ""
	}
	var skip *SkipStepError
	if errors.As(err, &skip) {
		return true, skip.Reason
	}
	return false, ""
}
