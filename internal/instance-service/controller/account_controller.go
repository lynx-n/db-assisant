package controller

import (
	"errors"
	"log"
	"net/http"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/account"
	"DBAssistant/internal/instance-service/service/instance"
	"DBAssistant/pkg/constant"
	response "DBAssistant/pkg/response"

	"github.com/gin-gonic/gin"
)

type AccountController struct {
	AccountService  account.AccountService
	instanceService instance.InstanceService
}

func NewAccountController() *AccountController {
	return &AccountController{
		AccountService:  service.NewAccountService(),
		instanceService: service.NewInstanceService(),
	}
}

// EnsureSystemAccounts 为已有实例补齐 db_query/db_change 系统账号。
// 创建实例的流程会自动调用；这个接口用于历史实例的一次性修复。
func (a *AccountController) EnsureSystemAccounts(c *gin.Context) {
	var request model.SystemAccountEnsureRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("EnsureSystemAccounts parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if _, status, err := authorizeInstance(c, a.instanceService, request.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	for _, accountType := range []string{constant.ACCOUNT_QUERY_TYPE, constant.ACCOUNT_CHANGE_TYPE} {
		if err := a.AccountService.EnsureSystemAccount(c.Request.Context(), request.InstanceID, accountType); err != nil {
			log.Printf("EnsureSystemAccounts %s error: %v", accountType, err)
			response.RespErr(c, accountErrStatus(err), err)
			return
		}
	}
	response.RespOK(c, http.StatusOK, "SUCCESS")
}

func (a *AccountController) ListAccounts(c *gin.Context) {
	var params model.AccountQueryRequest
	if err := c.ShouldBindJSON(&params); err != nil {
		log.Printf("ListAccounts parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if _, status, err := authorizeInstance(c, a.instanceService, params.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}

	accounts, count, err := a.AccountService.ListAccounts(&params)
	if err != nil {
		log.Printf("ListAccounts service error: %v", err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOKWithPage(c, http.StatusOK, accounts, params.Page, params.PageSize, count)
}

func (a *AccountController) GetAccountByID(c *gin.Context) {
	id := c.Param("id")
	if err := a.ensureAccountAccess(c, id); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	account, err := a.AccountService.GetAccountByID(id)
	if err != nil {
		log.Printf("GetAccountByID service error: %v", err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, account)
}

func (a *AccountController) GrantAccountPrivileges(c *gin.Context) {
	var request model.AccountGrantRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("GrantAccountPrivileges parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if _, status, err := authorizeInstance(c, a.instanceService, request.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	if err := a.AccountService.GrantPrivileges(&request); err != nil {
		log.Printf("GrantAccountPrivileges service error: %v", err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, "SUCCESS")
}

func (a *AccountController) CreateAccount(c *gin.Context) {
	var request model.AccountCreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("CreateAccount parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if _, status, err := authorizeInstance(c, a.instanceService, request.InstanceID); err != nil {
		response.RespErr(c, status, err)
		return
	}
	password, err := a.AccountService.CreateAccount(&request)
	if err != nil {
		log.Printf("CreateAccount service error: %v", err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, password)
}

func (a *AccountController) UpdateAccount(c *gin.Context) {
	var request model.AccountUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("UpdateAccount parameter error: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	if err := a.ensureAccountAccess(c, request.ID); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	if err := a.AccountService.UpdateAccount(&request); err != nil {
		log.Printf("UpdateAccount service error: %v", err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, nil)
}

// RotateSystemAccount 立即轮换一个系统账号的密码（后台任务也会自动执行）。
func (a *AccountController) RotateSystemAccount(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.RespErr(c, http.StatusBadRequest, constant.ErrAccountNotExist)
		return
	}
	if err := a.ensureAccountAccess(c, id); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	if err := a.AccountService.RotateSystemAccount(c.Request.Context(), id); err != nil {
		log.Printf("RotateSystemAccount %s error: %v", id, err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, "SUCCESS")
}

// UpdateAccountRotation 修改系统账号的密码轮换周期（月）。
func (a *AccountController) UpdateAccountRotation(c *gin.Context) {
	var request model.AccountRotationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := a.ensureAccountAccess(c, request.ID); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	if err := a.AccountService.UpdateSystemAccountRotation(request.ID, request.RotationMonths); err != nil {
		log.Printf("UpdateAccountRotation %s error: %v", request.ID, err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, "SUCCESS")
}

func (a *AccountController) DeleteAccount(c *gin.Context) {
	id := c.Param("id")
	if err := a.ensureAccountAccess(c, id); err != nil {
		response.RespErr(c, accessStatus(err), err)
		return
	}
	if err := a.AccountService.DeleteAccount(id); err != nil {
		log.Printf("DeleteAccount service error: %v", err)
		response.RespErr(c, accountErrStatus(err), err)
		return
	}
	response.RespOK(c, http.StatusOK, nil)
}

func accountErrStatus(err error) int {
	switch {
	case errors.Is(err, constant.ErrAccountNotExist),
		errors.Is(err, constant.ErrSchemaNotExists):
		return http.StatusNotFound
	case errors.Is(err, constant.ErrAccountAlreadyExists),
		errors.Is(err, constant.ErrAccountRootProtected),
		errors.Is(err, constant.ErrSystemAccountProtected),
		errors.Is(err, constant.ErrSystemAccountManaged),
		errors.Is(err, constant.ErrReadOnlyAccountPrivilege),
		errors.Is(err, constant.ErrRotationPeriodInvalid),
		errors.Is(err, constant.ErrPasswordRotatorNotSupport),
		errors.Is(err, service.ErrAccountRequestEmpty),
		errors.Is(err, service.ErrAccountGrantRequestEmpty),
		errors.Is(err, service.ErrAccountUpdateNoChanges),
		errors.Is(err, service.ErrAccountTypeInvalid),
		errors.Is(err, service.ErrAccountCategoryInvalid),
		errors.Is(err, service.ErrAccountLifecycleInvalid),
		errors.Is(err, constant.ErrInstanceIdEmpty),
		errors.Is(err, constant.ErrPasswordEmpty):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// ensureAccountAccess 通过账号所属实例校验项目权限。
func (a *AccountController) ensureAccountAccess(c *gin.Context, id string) error {
	account, err := a.AccountService.GetAccountByID(id)
	if err != nil {
		return err
	}
	_, status, err := authorizeInstance(c, a.instanceService, account.InstanceID)
	if err != nil {
		return &accessError{status: status, err: err}
	}
	return nil
}

type accessError struct {
	status int
	err    error
}

func (e *accessError) Error() string { return e.err.Error() }
func (e *accessError) Unwrap() error { return e.err }

func accessStatus(err error) int {
	var target *accessError
	if errors.As(err, &target) {
		return target.status
	}
	return accountErrStatus(err)
}
