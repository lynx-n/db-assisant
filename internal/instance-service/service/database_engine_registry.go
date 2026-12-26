package service

import (
	"DBAssistant/internal/instance-service/engine"
	"DBAssistant/internal/instance-service/engine/mongodb"
	"DBAssistant/internal/instance-service/engine/mysql"
)

// NewEngineRegistry 是数据库实现的组合根。
// 新增数据库类型时，只需在这里注册一个 engine.Engine；Account/Schema 核心服务不改。
func NewEngineRegistry() *engine.Registry {
	registry := engine.NewRegistry()
	registry.MustRegister(mysql.NewEngine(mysql.NewMetaStore()))
	registry.MustRegister(mongodb.NewEngine())
	return registry
}
