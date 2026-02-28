package routes

import (
	"base-app-server/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// RegisterRoutes 统一注册所有路由，按功能拆到各文件
func RegisterRoutes(r *gin.Engine) {
	// Swagger 文档（开发环境可用，生产可按需关闭）
	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 公开接口
	RegisterPing(r)

	// 需鉴权的 /api 分组（只建一次，传给各模块）
	api := r.Group("/api")
	api.Use(middleware.JwtAuth())

	// 按功能注册
	RegisterAuth(r, api)
	RegisterUser(api)
}
