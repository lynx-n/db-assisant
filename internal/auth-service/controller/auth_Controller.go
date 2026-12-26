package controller

import (
	"DBAssistant/internal/auth-service/models"
	"DBAssistant/internal/auth-service/service"
	middleware "DBAssistant/pkg/middlerware/auth"
	response "DBAssistant/pkg/response"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

type AuthController struct {
	authService service.AuthService
}

func NewAuthController() *AuthController {
	return &AuthController{
		authService: service.NewAuthService(),
	}
}

func (p *AuthController) Login(c *gin.Context) {
	var req *models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("LoginRequest: failed to bind JSON: %v", err)
		response.RespErr(c, http.StatusBadRequest, err)
		return
	}

	log.Printf("LoginRequest: received login request name: %+v", req.Username)
	user, err := p.authService.Login(req)
	if err != nil {
		log.Printf("Login: failed Login: %v", err)
		response.RespErr(c, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(c, http.StatusOK, user)
}

// Me 返回当前登录用户、角色与权限码
func (p *AuthController) Me(c *gin.Context) {
	username := c.GetString("username")
	if username == "" {
		response.RespErr(c, http.StatusUnauthorized, "未登录")
		return
	}
	me, err := p.authService.Me(username)
	if err != nil {
		log.Printf("Me: failed to load user %s: %v", username, err)
		response.RespErr(c, http.StatusUnauthorized, err)
		return
	}
	response.RespOK(c, http.StatusOK, me)
}

// Logout 清理登录态（JWT 无状态，清 Cookie 即可）
func (p *AuthController) Logout(c *gin.Context) {
	secure := middleware.IsHttps(c)
	c.SetCookie(middleware.AccessTokenHeader, "", -1, "/", "", secure, true)
	c.SetCookie(middleware.RefreshTokenHeader, "", -1, "/", "", secure, true)
	c.Header(middleware.AccessTokenHeader, "")
	c.Header(middleware.RefreshTokenHeader, "")
	response.RespOK(c, http.StatusOK, nil)
}
