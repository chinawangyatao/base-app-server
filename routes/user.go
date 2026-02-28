package routes

import (
	"base-app-server/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterUser 用户相关（需鉴权）
func RegisterUser(api *gin.RouterGroup) {
	api.GET("/user/profile", handlers.Profile)
}
