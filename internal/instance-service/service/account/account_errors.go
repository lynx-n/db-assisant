package account

import "errors"

var (
	ErrAccountRequestEmpty       = errors.New("账号请求不能为空")
	ErrAccountUpdateNoChanges    = errors.New("密码和生命周期至少修改一项")
	ErrAccountGrantRequestEmpty  = errors.New("授权请求不能为空")
	ErrSystemAccountNoPrivileges = errors.New("系统账号没有全局权限配置")
	ErrAccountCategoryInvalid    = errors.New("账号类别不合法")
	ErrAccountTypeInvalid        = errors.New("账号类型不合法")
	ErrAccountLifecycleInvalid   = errors.New("不支持的生命周期状态")
	ErrSyncRemoteEmpty           = errors.New("云上实例查询结果为空")
)
