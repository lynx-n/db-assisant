package middleware

//
//import (
//	utils "DBAssistant/internal/auth-service/util"
//	"DBAssistant/pkg/constant"
//	response "DBAssistant/pkg/response"
//	"github.com/gin-gonic/gin"
//	"net/http"
//	"strings"
//)
//
//func JWTAuth() gin.HandlerFunc {
//	return func(c *gin.Context) {
//		// 获取token
//		authHeader := c.GetHeader("Authorization")
//		if authHeader == "" {
//			response.RespErr(c, http.StatusBadRequest, constant.AUTH_ERROR_AUTH_FILED)
//			c.Abort()
//			return
//		}
//
//		// 检查Bearer格式
//		parts := strings.SplitN(authHeader, " ", 2)
//		if !(len(parts) == 2 && parts[0] == "Bearer") {
//			response.RespErr(c, http.StatusUnauthorized, constant.AUTH_ERROR_AUTH_HEADER_ERROR)
//			c.Abort()
//			return
//		}
//
//		// 验证token
//		claims, err := utils.ValidateToken(authHeader)
//		if err != nil {
//			response.RespErr(c, http.StatusUnauthorized, constant.AUTH_ERROR_INVALID_TOKEN)
//			c.Abort()
//			return
//		}
//
//		// 将用户信息存储到context中
//		c.Set("userID", claims.UserID)
//		c.Set("username", claims.Username)
//
//		c.Next()
//	}
//}
