package constant

const (
	ROOT_PROJECT_ID   = 999
	ROOT_PROJECT_TYPE = "root"
)

const (
	ROLE_TYPE_SYSTEM_ADMIN = "system_admin"
)

var (
	AUTH_ERROR_PROJECT_NOT_FOUND         = NewError(100030001, "project not found")
	AUTH_ERROR_PROJECT_ID_MUST_NOT_EMPTY = NewError(100030002, "project id must not empty")
	AUTH_ERROR_PROJECT_NOT_ROOT_PROJECT  = NewError(100030003, "project not root project")
)

var (
	AUTH_ERROR_TENANT_EXIST     = NewError(100040001, "tenant already exists")
	AUTH_ERROR_TENANT_NOT_EXIST = NewError(100040002, "tenant not exist")
)

var (
	AUTH_ERROR_ROLE_NOT_EXIST            = NewError(100050001, "role not exist")
	AUTH_ERROR_ROLE_EXIST                = NewError(100050001, "role  exist")
	AUTH_ERROR_SYSTEMROLE_CAN_NOT_UPDATE = NewError(100050003, "system role can not update")
)

var (
	AUTH_ERROR_PERMISSION_EXIST     = NewError(100060001, "permission already exists")
	AUTH_ERROR_PERMISSION_KEY_EXIST = NewError(100060002, "permission key already exists")
	AUTH_ERROR_PERMISSION_NOT_EXIST = NewError(100060003, "permission not exist")
)

var (
	AUTH_ERROR_USER_NOT_EXIST       = NewError(100070001, "user not exist")
	AUTH_ERROR_NOT_HEADER           = NewError(100070002, "no auth header")
	AUTH_ERROR_AUTH_HEADER_ERROR    = NewError(100070003, "header error")
	AUTH_ERROR_INVALID_TOKEN        = NewError(100070004, "invalid token")
	AUTH_ERROR_ORG_NOT_FOUND        = NewError(100070005, "organization not found")
	AUTH_ERROR_ORG_NOT_SUPPORT_MOVE = NewError(100070004, "organization not  support move")
	AUTH_ERROR_MENU_NOT_FOUND       = NewError(100070004, "menu not  found")
)
