package cloud

import (
	"DBAssistant/internal/instance-service/cloud/tencent/mongodb"
	"DBAssistant/internal/instance-service/cloud/tencent/mysql"
	"DBAssistant/internal/instance-service/provision"
)

// NewRegistry 是云厂商实现的组合根。
// 新增云厂商时只在这里注册一次，实例创建/同步/运维自动复用。
func NewRegistry() *provision.Registry {
	registry := provision.NewRegistry()
	registry.MustRegister(mysql.New())
	registry.MustRegister(mongodb.New())
	return registry
}
