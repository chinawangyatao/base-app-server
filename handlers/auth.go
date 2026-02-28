package handlers

import (
	"net/http"

	"base-app-server/middleware"
	"base-app-server/pkg/validate"
	"base-app-server/response"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// LoginReq 登录请求体（示例）
type LoginReq struct {
	Username string `json:"username" binding:"required,min=1,max=64"`
	Password string `json:"password" binding:"required,min=1"`
}

// LoginResp 登录响应（含 access_token 与 refresh_token）
type LoginResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpireIn     int    `json:"expire_in"` // access token 有效秒数
}

// Login 登录
// @Summary      登录
// @Description  用户名密码登录，返回 access_token 与 refresh_token
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        body  body  LoginReq  true  "登录参数"
// @Success      200  {object}  response.R{data=LoginResp}
// @Failure      400  {object}  response.R
// @Failure      500  {object}  response.R
// @Router       /api/auth/login [post]
func Login(c *gin.Context) {
	var req LoginReq
	if !validate.BindJSON(c, &req) {
		return
	}
	// TODO: 实际项目中在此校验数据库用户与密码，这里仅做演示
	userID := uint(1)
	accessToken, err := middleware.GenerateToken(userID, req.Username)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "生成 access token 失败")
		return
	}
	refreshToken, err := middleware.GenerateRefreshToken(userID, req.Username)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "生成 refresh token 失败")
		return
	}
	expireHours := viper.GetInt("jwt.access_expire_hours")
	if expireHours <= 0 {
		expireHours = viper.GetInt("jwt.expire_hours")
	}
	if expireHours <= 0 {
		expireHours = 2
	}
	response.SuccessData(c, LoginResp{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpireIn:     expireHours * 3600,
	})
}

// RefreshReq 刷新 token 请求体
type RefreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required,min=1"`
}

// Refresh 刷新 Token
// @Summary      刷新 Token
// @Description  用 refresh_token 换取新的 access_token 与 refresh_token
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        body  body  RefreshReq  true  "refresh_token"
// @Success      200  {object}  response.R{data=LoginResp}
// @Failure      400  {object}  response.R
// @Failure      401  {object}  response.R
// @Router       /api/auth/refresh [post]
func Refresh(c *gin.Context) {
	var req RefreshReq
	if !validate.BindJSON(c, &req) {
		return
	}
	userID, username, err := middleware.ValidateRefreshToken(req.RefreshToken, true)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, 401, "refresh_token 无效或已过期")
		return
	}
	accessToken, err := middleware.GenerateToken(userID, username)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "生成 access token 失败")
		return
	}
	refreshToken, err := middleware.GenerateRefreshToken(userID, username)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "生成 refresh token 失败")
		return
	}
	expireHours := viper.GetInt("jwt.access_expire_hours")
	if expireHours <= 0 {
		expireHours = 2
	}
	response.SuccessData(c, LoginResp{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpireIn:     expireHours * 3600,
	})
}

// Logout 登出
// @Summary      登出
// @Description  将当前 access token 加入黑名单，需携带 Authorization
// @Tags         认证
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.R
// @Failure      400  {object}  response.R
// @Router       /api/auth/logout [post]
func Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		response.Fail(c, http.StatusBadRequest, 400, "缺少 token")
		return
	}
	tokenString := authHeader[7:]
	claims, err := middleware.ParseToken(tokenString)
	if err != nil {
		response.Success(c)
		return
	}
	jti := middleware.GetJti(claims)
	expire := middleware.TokenRemainingExpire(claims)
	_ = middleware.AddToBlacklist(jti, expire)
	response.Success(c)
}
