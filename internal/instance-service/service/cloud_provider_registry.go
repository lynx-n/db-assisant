package service

import (
	"DBAssistant/internal/instance-service/cloud"
	"DBAssistant/internal/instance-service/provision"
)

func newProviderRegistry() *provision.Registry {
	return cloud.NewRegistry()
}
