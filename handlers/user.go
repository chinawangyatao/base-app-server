package handlers

import (
	"base-app-server/middleware"
	"base-app-server/response"

	"github.com/gin-gonic/gin"
)

// Profile 当前用户信息
// @Summary      当前用户信息
// @Description  获取当前登录用户信息，需鉴权
// @Tags         用户
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.R{data=object}
// @Failure      401  {object}  response.R
// @Router       /api/user/profile [get]
func Profile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	username := middleware.GetUsername(c)
	response.SuccessData(c, gin.H{
		"user_id":  userID,
		"username": username,
	})
}
