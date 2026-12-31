package provision

import "errors"

// 创建流程的固定错误。可复用的业务错误用 error 变量，便于 errors.Is 判断。
var (
	ErrContextMissing     = errors.New("创建上下文缺少请求或实例草稿")
	ErrSingleInstanceOnly = errors.New("首版仅支持一次创建一个实例")
	ErrResolverNotReady   = errors.New("配置解析器未初始化")
	ErrWaitReadyMissing   = errors.New("等待实例就绪缺少 Provider 或配置")
	ErrCloudIDMissing     = errors.New("实例尚未获得云上 ID，无法等待就绪")
	ErrRemoteEmpty        = errors.New("实例就绪信息为空")
	ErrRequestEmpty       = errors.New("请求不能为空")
	ErrRecorderNil        = errors.New("创建流程未初始化任务记录器")
	ErrCreateStepNil      = errors.New("创建流程未初始化 CreateStep")
	ErrProviderNil        = errors.New("云厂商实现为空或名称为空")
	ErrStepInvalid        = errors.New("步骤编码为空或缺少 Run 实现")
)

// 可选步骤的默认跳过原因
const (
	SkipReasonPrecheck             = "该云未实现创建前预检"
	SkipReasonInitAccount          = "该云未实现管理员账号初始化"
	SkipReasonInitSystemAccounts   = "该云未实现系统账号初始化"
	SkipReasonInitWhitelist        = "该云未实现访问白名单配置"
	SkipReasonNoSecurityGroup      = "未配置安全组，跳过白名单配置"
	SkipReasonTencentPrecheck      = "腾讯云 CreateDBInstanceHour 会在下单时校验规格、配额和权限"
	SkipReasonTencentInitAccount   = "创建 CDB 时已通过 Password 参数设置 root 密码"
	SkipReasonTencentInitWhitelist = "创建 CDB 时已通过 SecurityGroup 参数绑定安全组"
)

// 错误文案模板。含 %w 的用 fmt.Errorf 包装，保留错误链。
const (
	MsgTaskCanceled       = "任务已取消: %w"
	MsgRequiredStepSkip   = "必填步骤 %s 不允许跳过: %s"
	MsgStepFailed         = "%s 失败: %w"
	MsgStepPanic          = "步骤 %s 执行 panic: %v"
	MsgRollbackPanic      = "回滚 panic: %v"
	MsgGeneratePassword   = "生成管理员密码失败: %w"
	MsgSaveDraft          = "保存实例草稿失败: %w"
	MsgInstanceFailed     = "实例创建失败: %s"
	MsgDescribeFailed     = "查询实例状态失败: %w"
	MsgWaitTimeout        = "等待实例就绪超时（%s），最后状态：%s"
	MsgUpdateInstance     = "更新实例失败: %w"
	MsgUpdateEndpoint     = "回写实例连接地址失败: %w"
	MsgSaveNodes          = "保存实例节点失败: %w"
	MsgProviderRegistered = "云厂商 %s 已注册"
	MsgProviderCreateStep = "云厂商 %s 未实现 CreateStep"
	MsgCreateTaskFailed   = "创建任务失败: %w"
	MsgCreateTaskPanic    = "创建任务 panic: %v"
	MsgStepInvalid        = "步骤 %q 编码为空或缺少 Run 实现"
)
