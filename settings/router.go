package settings

import (
	"base-app-server/middleware"
	"base-app-server/routes"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	gin.ForceConsoleColor() // 控制台输出彩色（方法、状态码等）
	r := gin.New()
	r.Use(middleware.CORS(), GinLogger(), GinRecovery(true))
	routes.RegisterRoutes(r)

	return r
}
