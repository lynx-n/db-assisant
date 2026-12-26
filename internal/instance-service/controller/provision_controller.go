package controller

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/instance"
	provisionapp "DBAssistant/internal/instance-service/service/provision"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/middlerware/authz"
	response "DBAssistant/pkg/response"

	"github.com/gin-gonic/gin"
)

// ProvisionController 暴露“创建实例”和“任务进度”接口。
type ProvisionController struct {
	provisionService provisionapp.ProvisionService
	instanceService  instance.InstanceService
}

func NewProvisionController() *ProvisionController {
	return &ProvisionController{
		provisionService: service.NewProvisionService(),
		instanceService:  service.NewInstanceService(),
	}
}

// Create 创建实例：立即返回 taskID，实际创建在后台按公共步骤执行。
func (p *ProvisionController) SubmitCreateTask(c *gin.Context) {
	var req model.CreateInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("ProvisionCreate: bind json failed: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	req.ProjectID = authz.ProjectIDFromContext(c)
	if req.ProjectID == 0 && !isPlatformAdmin(c) {
		response.RespErr(c, http.StatusBadRequest, errors.New("请选择项目后再创建实例"))
		return
	}
	task, err := p.provisionService.SubmitCreateTask(&req)
	if err != nil {
		log.Printf("ProvisionCreate: create failed: %v", err)
		response.RespErr(c, provisionErrStatus(err), err)
		return
	}
	log.Printf("ProvisionCreate: task %s accepted for instance %s", task.TaskID, task.InstanceID)
	response.RespOK(c, http.StatusOK, task)
}

// GetTask 查询任务及步骤进度，前端轮询这个接口。
func (p *ProvisionController) GetCreateTask(c *gin.Context) {
	taskID := c.Param("taskId")
	task, err := p.provisionService.GetCreateTask(taskID)
	if err != nil {
		response.RespErr(c, provisionErrStatus(err), err)
		return
	}
	if !isPlatformAdmin(c) {
		projectID := currentProjectID(c)
		if projectID == 0 {
			response.RespErr(c, http.StatusBadRequest, errors.New("请选择项目"))
			return
		}
		instance, err := p.instanceService.GetInstanceByInstanceID(task.InstanceID)
		if err != nil || instance == nil || instance.ProjectID != projectID {
			response.RespErr(c, http.StatusForbidden, errors.New("没有该任务的项目权限"))
			return
		}
	}
	response.RespOK(c, http.StatusOK, task)
}

// ListTasks 返回最近的创建任务，供页面刷新后恢复进度入口。
func (p *ProvisionController) ListCreateTasks(c *gin.Context) {
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	projectID := authz.ProjectIDFromContext(c)
	if !isPlatformAdmin(c) && projectID == 0 {
		response.RespErr(c, http.StatusBadRequest, errors.New("请选择项目"))
		return
	}
	tasks, err := p.provisionService.ListCreateTasks(c.Query("status"), limit, projectID)
	if err != nil {
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	response.RespOK(c, http.StatusOK, tasks)
}

// Options 返回页面需要的云厂商、规格、默认网络配置。
func (p *ProvisionController) ListCreateOptions(c *gin.Context) {
	options, err := p.provisionService.ListCreateOptions(c.Request.Context())
	if err != nil {
		log.Printf("ProvisionOptions: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, gin.H{"providers": options})
}

func provisionErrStatus(err error) int {
	switch {
	case errors.Is(err, constant.ErrProvisionTaskNotFound):
		return http.StatusNotFound
	case errors.Is(err, constant.ErrCloudProviderNotSupport),
		errors.Is(err, constant.ErrCloudConfigNotFound),
		errors.Is(err, constant.ErrCloudSpecNotSupport),
		errors.Is(err, constant.ErrDBTypeNotSupport),
		errors.Is(err, constant.ErrInstanceNameEmpty):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
