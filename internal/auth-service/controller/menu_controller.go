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

type MenuController struct {
	menuService service.MenuService
}

func NewMenuController() *MenuController {
	return &MenuController{menuService: service.NewMenuService()}
}

// CreateMenu 创建菜单
func (m *MenuController) CreateMenu(c *gin.Context) {
	var req models.CreateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("CreateMenu: bind JSON failed: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := m.menuService.CreateMenu(&req); err != nil {
		log.Printf("CreateMenu: create failed: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusCreated, nil)
}

// UpdateMenu 更新菜单
func (m *MenuController) UpdateMenu(c *gin.Context) {
	var req models.UpdateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("UpdateMenu: bind JSON failed: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := m.menuService.UpdateMenu(req); err != nil {
		log.Printf("UpdateMenu: update failed: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, nil)
}

// DeleteMenu 删除菜单
func (m *MenuController) DeleteMenu(c *gin.Context) {
	idStr := c.Param("id")
	if idStr == "" {
		response.RespErr(c, http.StatusBadRequest, "id is required")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	if err := m.menuService.DeleteMenu(id); err != nil {
		log.Printf("DeleteMenu: delete failed: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, nil)
}

// GetMenuByID 查询菜单详情
func (m *MenuController) GetMenuById(c *gin.Context) {
	idStr := c.Param("id")
	if idStr == "" {
		response.RespErr(c, http.StatusBadRequest, "id is required")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	menu, err := m.menuService.GetMenuById(id)
	if err != nil {
		log.Printf("GetMenuById: query failed: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, menu)
}

// ListMenu 菜单列表（分页）
func (m *MenuController) ListMenu(c *gin.Context) {
	var req models.ListMenuRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("ListMenu: bind query failed: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}
	menus, total, err := m.menuService.ListMenu(req)
	if err != nil {
		log.Printf("ListMenu: query failed: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(c, http.StatusOK, menus, req.Page, req.PageSize, int(total))
}
