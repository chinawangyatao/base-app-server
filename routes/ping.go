package routes

import (
	"base-app-server/response"

	"github.com/gin-gonic/gin"
)

// RegisterPing 健康检查等通用接口
func RegisterPing(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		response.SuccessData(c, gin.H{
			"status": "ok",
			"msg":    "你好",
		})
	})
}
