package controller

import (
	"errors"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/pkg/constant"
	response "DBAssistant/pkg/response"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type InstanceController struct {
	instanceService instance.InstanceService
	syncService     instance.SyncService
}

func NewInstanceController() *InstanceController {
	return &InstanceController{
		instanceService: service.NewInstanceService(),
		syncService:     service.NewInstanceSyncService(),
	}
}

func (i *InstanceController) ImportInstance(c *gin.Context) {
	var instance model.Instance
	if err := c.ShouldBindJSON(&instance); err != nil {
		log.Printf("ImportInstance: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	projectID, ok := requireTenantProject(c)
	if !ok {
		response.RespErr(c, http.StatusBadRequest, errors.New("请选择项目后再纳管实例"))
		return
	}
	instance.ProjectID = projectID
	log.Printf("ImportInstance: received registration request for instance: %+v", instance)
	if err := i.instanceService.ImportInstance(&instance); err != nil {
		log.Printf("ImportInstance: failed to register instance: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("ImportInstance: successfully registered instance with Id %d", instance.ID)
	instance.AdminPassword = ""
	response.RespOK(c, http.StatusCreated, instance)
}

// SyncInstance 把云控制台上的实例变更同步回平台。
func (i *InstanceController) SyncInstance(c *gin.Context) {
	instanceID := c.Param("instanceId")
	if instanceID == "" {
		response.RespErr(c, http.StatusBadRequest, constant.ErrInstanceIdEmpty)
		return
	}
	if _, status, err := i.requireInstanceAccess(c, instanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	instance, err := i.syncService.SyncInstance(c.Request.Context(), instanceID)
	if err != nil {
		log.Printf("SyncInstance: %v", err)
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, constant.ErrInstanceNotFound):
			status = http.StatusNotFound
		case errors.Is(err, constant.ErrInstanceCloudSyncUnsupported),
			errors.Is(err, constant.ErrCloudProviderSyncUnsupported):
			status = http.StatusBadRequest
		}
		response.RespErr(c, status, err)
		return
	}
	instance.AdminPassword = ""
	response.RespOK(c, http.StatusOK, instance)
}

func (i *InstanceController) GetInstanceDetail(c *gin.Context) {
	instanceID := c.Param("instanceId")
	if instanceID == "" {
		log.Printf("GetInstanceDetail: empty instanceId")
		response.RespErr(c, http.StatusBadRequest, constant.ErrInstanceIdEmpty)
		return
	}

	log.Printf("GetInstanceDetail: fetching details for instance %s", instanceID)
	instance, status, err := i.requireInstanceAccess(c, instanceID)
	if err != nil {
		response.RespErr(c, status, err)
		return
	}

	if err != nil {
		log.Printf("GetInstanceDetail: failed to get details for instance %s: %v", instanceID, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	nodes, err := i.instanceService.GetInstanceNodes(instanceID)
	if err != nil {
		log.Printf("GetInstanceDetail: failed to get nodes for instance %s: %v", instanceID, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	if instance != nil {
		instance.AdminPassword = ""
	}
	detail := model.InstanceDetail{
		Instance:      instance,
		InstanceNodes: nodes,
	}

	log.Printf("GetInstanceDetail: successfully retrieved details for instance %s", instanceID)
	response.RespOK(c, http.StatusOK, detail)
}

func (i *InstanceController) GetInstanceNodes(c *gin.Context) {
	instanceID := c.Param("instanceId")
	if instanceID == "" {
		log.Printf("GetInstanceNodes: empty instanceId")
		response.RespErr(c, http.StatusBadRequest, constant.ErrInstanceIdEmpty)
		return
	}

	log.Printf("GetInstanceNodes: fetching nodes for instance %s", instanceID)
	nodes, err := i.instanceService.GetInstanceNodes(instanceID)
	if err != nil {
		log.Printf("GetInstanceNodes: failed to get nodes for instance %s: %v", instanceID, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("GetInstanceNodes: successfully retrieved %d nodes for instance %s", len(nodes), instanceID)
	response.RespOK(c, http.StatusOK, nodes)
}

func (i *InstanceController) ListInstances(c *gin.Context) {
	var queryParams model.InstanceRequest
	if err := c.ShouldBindJSON(&queryParams); err != nil {
		log.Printf("ListInstances: failed to bind query params: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if !isPlatformAdmin(c) {
		queryParams.ProjectID = currentProjectID(c)
		if queryParams.ProjectID == 0 {
			response.RespErr(c, http.StatusBadRequest, errors.New("请选择项目"))
			return
		}
	} else if projectID := currentProjectID(c); projectID > 0 {
		queryParams.ProjectID = projectID
	}
	log.Printf("ListInstances: querying instances with params: %+v", queryParams)
	instances, count, err := i.instanceService.ListInstances(queryParams)

	if err != nil {
		log.Printf("ListInstances: failed to query instances: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	for i := range instances {
		instances[i].AdminPassword = ""
	}
	log.Printf("ListInstances: successfully retrieved %d instances (total: %d)", len(instances), count)
	response.RespOKWithPage(c, http.StatusOK, instances, queryParams.Page, queryParams.PageSize, int(count))
}

func (i *InstanceController) UpdateInstance(c *gin.Context) {
	var instance model.Instance
	if err := c.ShouldBindJSON(&instance); err != nil {
		log.Printf("UpdateInstance: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	instanceID := c.Param("instanceId")
	if instanceID == "" {
		response.RespErr(c, http.StatusBadRequest, constant.ErrInstanceIdEmpty)
		return
	}
	if _, status, err := i.requireInstanceAccess(c, instanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	instance.InstanceID = instanceID
	log.Printf("UpdateInstance: received update request for instance Id %d: %+v", instance.ID, instance)

	if err := i.instanceService.UpdateInstance(&instance); err != nil {
		log.Printf("UpdateInstance: failed to update instance %d: %v", instance.ID, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("UpdateInstance: successfully updated instance %d", instance.ID)
	response.RespOK(c, http.StatusOK, instance)
}

func (i *InstanceController) DeleteInstance(c *gin.Context) {
	instanceID := c.Param("instanceId")
	if instanceID == "" {
		log.Printf("DeleteInstance: empty instanceId")
		response.RespErr(c, http.StatusBadRequest, constant.ErrInstanceIdEmpty)
		return
	}

	if _, status, err := i.requireInstanceAccess(c, instanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	log.Printf("DeleteInstance: deleting instance %s", instanceID)
	if err := i.instanceService.DeleteInstance(instanceID); err != nil {
		log.Printf("DeleteInstance: failed to delete instance %s: %v", instanceID, err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}

	log.Printf("DeleteInstance: successfully deleted instance %s", instanceID)
	response.RespOK(c, http.StatusOK, nil)
}

// 这里替换为优化后的响应函数代码，由于未提供优化后代码，此处暂不展示具体内容

// authorizedInstance 校验实例资源是否属于当前项目作用域。
func (i *InstanceController) requireInstanceAccess(c *gin.Context, instanceID string) (*model.Instance, int, error) {
	instance, err := i.instanceService.GetInstanceByInstanceID(instanceID)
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
		return nil, http.StatusBadRequest, errors.New("请选择项目")
	}
	if instance.ProjectID != projectID {
		return nil, http.StatusForbidden, errors.New("没有该实例的项目权限")
	}
	return instance, http.StatusOK, nil
}
