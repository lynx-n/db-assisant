package controller

import (
	"errors"
	"net/http"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/middlerware/authz"

	"github.com/gin-gonic/gin"
)

func currentProjectID(c *gin.Context) int64 {
	return authz.ProjectIDFromContext(c)
}

func isPlatformAdmin(c *gin.Context) bool {
	identity, ok := authz.IdentityFromContext(c)
	return ok && identity.IsPlatformAdmin
}

// requireTenantProject 租户操作必须带项目作用域；管理员允许“全部项目”。
func requireTenantProject(c *gin.Context) (int64, bool) {
	projectID := currentProjectID(c)
	if projectID == 0 && !isPlatformAdmin(c) {
		return 0, false
	}
	return projectID, true
}

// authorizeInstance 校验实例是否属于当前项目作用域，并返回实例。
func authorizeInstance(c *gin.Context, svc instance.InstanceService, instanceID string) (*model.Instance, int, error) {
	instance, err := svc.GetInstanceByInstanceID(instanceID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	if instance == nil {
		return nil, http.StatusNotFound, constant.ErrInstanceNotFound
	}
	c.Set("auditProjectID", instance.ProjectID)
	if isPlatformAdmin(c) {
		return instance, http.StatusOK, nil
	}
	projectID := currentProjectID(c)
	if projectID == 0 {
		return nil, http.StatusBadRequest, errProjectRequired
	}
	if instance.ProjectID != projectID {
		return nil, http.StatusForbidden, errProjectForbidden
	}
	return instance, http.StatusOK, nil
}

var (
	errProjectRequired  = errors.New("请选择项目")
	errProjectForbidden = errors.New("没有该资源的项目权限")
)
