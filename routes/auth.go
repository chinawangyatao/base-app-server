package routes

import (
	"base-app-server/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterAuth 认证相关：登录、刷新、登出
// r 挂公开接口，api 为已带鉴权的 /api 分组，挂登出等需登录接口
func RegisterAuth(r *gin.Engine, api *gin.RouterGroup) {
	r.POST("/api/auth/login", handlers.Login)
	r.POST("/api/auth/refresh", handlers.Refresh)
	api.POST("/auth/logout", handlers.Logout)
}
