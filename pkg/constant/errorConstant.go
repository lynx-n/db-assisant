package constant

type CustomError struct {
	Code    int
	Message string
}

func (e *CustomError) Error() string {
	return e.Message
}

func NewError(code int, message string) error {
	return &CustomError{
		Code:    code,
		Message: message,
	}
}

var (
	ErrInstanceIdEmpty              = NewError(10001001, "instanceId can not null")
	ErrInstanceNameEmpty            = NewError(10001002, "instanceName can not null")
	ErrInstanceNotFound             = NewError(10001003, "instance not found")
	ErrAccountNotFound              = NewError(10001004, "account not found")
	ErrDBTypeNotSupport             = NewError(10001005, "db type not support")
	ERROR_JSON_MARSHAL              = NewError(10001006, "json marshal error")
	ERROR_JSON_UNMARSHAL            = NewError(10001007, "json unmarshal error")
	ErrInstanceFieldEmpty           = NewError(10001008, "instance field can not null")
	ErrInstanceAlreadyExists        = NewError(10001009, "instance already exists")
	ErrSchemaAlreadyExists          = NewError(10001010, "schema already exists")
	ErrSchemaNotExists              = NewError(10001010, "schema not exists")
	ErrAccountAlreadyExists         = NewError(10001011, "account already exists")
	ErrAccountNotExist              = NewError(10001012, "account not exist")
	ErrNotSysConfig                 = NewError(10001013, "SysConfig not exist")
	ErrPasswordEmpty                = NewError(10001013, "password can not null")
	ErrPrivilegesEmpty              = NewError(10001013, "Privileges is empty")
	ErrTableEmpty                   = NewError(10001014, "table is empty")
	ErrCloudProviderNotSupport      = NewError(10001015, "不支持的云厂商")
	ErrCloudConfigNotFound          = NewError(10001016, "未找到云厂商配置")
	ErrProvisionTaskNotFound        = NewError(10001017, "创建任务不存在")
	ErrCloudSpecNotSupport          = NewError(10001018, "不支持的云规格")
	ErrCloudAPIFailed               = NewError(10001019, "云 API 调用失败")
	ErrAccountRootProtected         = NewError(10001023, "root 账号不允许删除")
	ErrSystemAccountProtected       = NewError(10001024, "系统账号不允许通过平台修改或删除")
	ErrSystemAccountManaged         = NewError(10001025, "系统账号由实例创建流程自动初始化")
	ErrReadOnlyAccountPrivilege     = NewError(10001026, "业务只读账号不允许授予写权限")
	ErrPasswordRotatorNotSupport    = NewError(10001027, "当前数据库类型不支持密码轮换")
	ErrInstanceCloudSyncUnsupported = NewError(10001028, "实例不是云上实例，无法同步")
	ErrCloudProviderSyncUnsupported = NewError(10001029, "云厂商未注册同步能力")
	ErrRotationPeriodInvalid        = NewError(10001030, "密码轮换周期必须在 1-60 个月之间")
)

var (
	UploadFileTooLarger  = NewError(100020001, "file too large")
	CreateAuditTaskError = NewError(100020002, "create audit task error %s")
)
