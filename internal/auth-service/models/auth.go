package models

type LoginRequest struct {
	Username string `json:"Username" form:"Username"`
	Password string `json:"Password" form:"Password"`
}

// MeResponse 当前登录用户及其角色与权限
type MeResponse struct {
	User            *User          `json:"user"`
	Roles           []Role         `json:"roles"`
	Permissions     []Permission   `json:"permissions"`
	PermissionCodes []string       `json:"permissionCodes"`
	Scopes          []ScopeBinding `json:"scopes"`
	IsPlatformAdmin bool           `json:"isPlatformAdmin"`
}
