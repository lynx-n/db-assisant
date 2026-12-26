package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	response "DBAssistant/pkg/response"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
)

type UserController struct {
	userService       service.UserService
	scopedRoleService service.ScopedRoleService
}

func NewUserController() *UserController {
	return &UserController{
		userService:       service.NewUserService(),
		scopedRoleService: service.NewScopedRoleService(),
	}
}

func (p *UserController) CreateUser(c *gin.Context) {
	var req *models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("CreateUserRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("CreateUser: received create request: %+v", req)
	user, err := p.userService.CreateUser(req)
	if err != nil {
		log.Printf("CreateUser: failed CreateUser: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, user)
}

func (p *UserController) DeleteUser(c *gin.Context) {
	paramId := c.Param("id")
	if paramId == "" {
		response.RespErr(c, http.StatusBadRequest, "id is required")
		return
	}

	id, err := strconv.ParseInt(paramId, 10, 64)

	if err != nil {
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("deleteUser: received id : %+v", id)
	err = p.userService.DeleteUser(id)
	if err != nil {
		log.Printf("deleteUser: failed: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, id)
}

func (p *UserController) ListUser(c *gin.Context) {
	var req *models.ListUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("ListUserRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("ListUser: received  request: %+v", req)
	users, i, err := p.userService.ListUsers(req)
	if err != nil {
		log.Printf("ListUser: failed ListUser: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(c, http.StatusOK, users, req.Page, req.PageSize, int(i))
}

func (p *UserController) UpdateUser(c *gin.Context) {
	var req *models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdateUser: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("UpdateUser: received  request: %+v", req)
	err := p.userService.UpdateUser(req)
	if err != nil {
		log.Printf("UpdateUser: failed ListUser: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, "")
}

func (p *UserController) SearchUserInfo(c *gin.Context) {
	var req models.SearchUserRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("SearchUserRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	// 获取用户信息
	log.Printf("SearchUser: received  request: %+v", req)
	users, err := p.userService.SearchUser(&req)
	if err != nil {
		log.Printf("SearchUser: failed SearchUser: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	// 角色来自作用域绑定（唯一真源），同一角色只保留一次
	bindings, err := p.scopedRoleService.EffectiveBindings(users.ID)
	if err != nil {
		log.Printf("SearchUser: failed EffectiveBindings: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	roles := make([]models.Role, 0)
	seen := map[int64]bool{}
	for _, b := range bindings {
		for _, role := range b.Roles {
			if !seen[role.ID] {
				seen[role.ID] = true
				roles = append(roles, role)
			}
		}
	}
	users.Roles = roles
	response.RespOK(c, http.StatusOK, users)
}
