package middleware

import (
	utils "DBAssistant/internal/auth-service/util"
	"DBAssistant/pkg/constant"
	response "DBAssistant/pkg/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

const (
	AccessTokenHeader    = "Access_token"
	RefreshTokenHeader   = "Refresh_token"
	MaxAge               = 3600 * 24
	HeaderForwardedProto = "X-Forwarded-Proto"
)

// AuthMiddleware token验证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken := c.GetHeader(AccessTokenHeader)
		refreshToken := c.GetHeader(RefreshTokenHeader)
		if accessToken == "" {
			response.RespErr(c, http.StatusBadRequest, constant.AUTH_ERROR_NOT_HEADER)
			c.Abort()
			return
		}
		newAccessToken, newRefreshToken, err := utils.ParseRefreshToken(accessToken, refreshToken)
		if err != nil {
			response.RespErr(c, http.StatusUnauthorized, constant.AUTH_ERROR_AUTH_HEADER_ERROR)
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(newAccessToken)
		if err != nil {
			response.RespErr(c, http.StatusUnauthorized, constant.AUTH_ERROR_NOT_HEADER)
			c.Abort()
			return
		}
		SetToken(c, newAccessToken, newRefreshToken)
		c.Set("Id", claims.ID)
		c.Set("userId", int64(claims.ID))
		c.Set("username", claims.Username)
		c.Next()
	}
}

func SetToken(c *gin.Context, accessToken, refreshToken string) {
	secure := IsHttps(c)
	c.Header(AccessTokenHeader, accessToken)
	c.Header(RefreshTokenHeader, refreshToken)
	c.SetCookie(AccessTokenHeader, accessToken, MaxAge, "/", "", secure, true)
	c.SetCookie(RefreshTokenHeader, refreshToken, MaxAge, "/", "", secure, true)
}

// 判断是否https
func IsHttps(c *gin.Context) bool {
	if c.GetHeader(HeaderForwardedProto) == "https" || c.Request.TLS != nil {
		return true
	}
	return false
}
