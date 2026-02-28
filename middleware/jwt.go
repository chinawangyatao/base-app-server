package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"base-app-server/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

const (
	redisKeyBlacklistPrefix = "blacklist:access:"
	redisKeyRefreshPrefix   = "refresh:"
)

var redisClient *redis.Client

// SetRedis 注入 Redis 客户端（在 settings 初始化 Redis 后调用，用于黑名单与 refresh token）
func SetRedis(c *redis.Client) {
	redisClient = c
}

// CustomClaims 自定义 JWT 载荷
type CustomClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

const (
	// ContextKeyUserID 用于在 context 中存储用户 ID
	ContextKeyUserID = "user_id"
	// ContextKeyUsername 用于在 context 中存储用户名
	ContextKeyUsername = "username"
)

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func getAccessExpire() time.Duration {
	h := viper.GetInt("jwt.access_expire_hours")
	if h <= 0 {
		h = viper.GetInt("jwt.expire_hours")
	}
	if h <= 0 {
		h = 2
	}
	return time.Duration(h) * time.Hour
}

func getRefreshExpire() time.Duration {
	h := viper.GetInt("jwt.refresh_expire_hours")
	if h <= 0 {
		h = 168 // 7 days
	}
	return time.Duration(h) * time.Hour
}

// GenerateToken 生成 Access JWT（带 jti，用于黑名单）
func GenerateToken(userID uint, username string) (string, error) {
	secret := viper.GetString("jwt.secret")
	expire := getAccessExpire()
	issuer := viper.GetString("jwt.issuer")
	if issuer == "" {
		issuer = "base-app-server"
	}
	jti, err := randomID()
	if err != nil {
		return "", err
	}
	claims := CustomClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken 解析并校验 JWT，返回 claims 或错误
func ParseToken(tokenString string) (*CustomClaims, error) {
	secret := viper.GetString("jwt.secret")
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}

// AddToBlacklist 将 access token 的 jti 加入黑名单，TTL 为剩余有效期
func AddToBlacklist(jti string, expire time.Duration) error {
	if redisClient == nil {
		return nil
	}
	key := redisKeyBlacklistPrefix + jti
	return redisClient.Set(context.Background(), key, "1", expire).Err()
}

// IsBlacklisted 判断 jti 是否在黑名单中
func IsBlacklisted(jti string) bool {
	if redisClient == nil {
		return false
	}
	key := redisKeyBlacklistPrefix + jti
	n, err := redisClient.Exists(context.Background(), key).Result()
	return err == nil && n > 0
}

// GenerateRefreshToken 生成 refresh token 并写入 Redis，返回 token 字符串
func GenerateRefreshToken(userID uint, username string) (string, error) {
	token, err := randomID()
	if err != nil {
		return "", err
	}
	// 再拼一段避免与 jti 长度相同，便于区分
	token2, _ := randomID()
	token = token + token2
	if redisClient == nil {
		return "", errors.New("redis not available")
	}
	key := redisKeyRefreshPrefix + token
	val := encodeRefreshPayload(userID, username)
	expire := getRefreshExpire()
	if err := redisClient.Set(context.Background(), key, val, expire).Err(); err != nil {
		return "", err
	}
	return token, nil
}

// RefreshPayload refresh token 在 Redis 中的存储格式
type RefreshPayload struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
}

func encodeRefreshPayload(userID uint, username string) string {
	b, _ := json.Marshal(RefreshPayload{UserID: userID, Username: username})
	return string(b)
}

func parseRefreshPayload(s string) (userID uint, username string, ok bool) {
	var p RefreshPayload
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return 0, "", false
	}
	return p.UserID, p.Username, true
}

// ValidateRefreshToken 校验 refresh token 并从 Redis 取出用户信息；若有效则删除该 key（一次性使用，可选）
// oneTime 为 true 时表示用一次即删，实现 refresh 轮换
func ValidateRefreshToken(refreshToken string, oneTime bool) (userID uint, username string, err error) {
	if redisClient == nil {
		return 0, "", errors.New("redis not available")
	}
	key := redisKeyRefreshPrefix + refreshToken
	val, err := redisClient.Get(context.Background(), key).Result()
	if err != nil {
		return 0, "", err
	}
	if oneTime {
		_ = redisClient.Del(context.Background(), key).Err()
	}
	userID, username, ok := parseRefreshPayload(val)
	if !ok {
		return 0, "", errors.New("invalid refresh token payload")
	}
	return userID, username, nil
}

// GetJti 从已解析的 token 中获取 jti（供登出时加入黑名单）
func GetJti(claims *CustomClaims) string {
	return claims.ID
}

// TokenRemainingExpire 返回 token 剩余有效期，用于登出时设置黑名单 TTL
func TokenRemainingExpire(claims *CustomClaims) time.Duration {
	if claims.ExpiresAt == nil {
		return time.Hour
	}
	remaining := time.Until(claims.ExpiresAt.Time)
	if remaining <= 0 {
		return time.Minute // 已过期也设短 TTL，避免黑名单 key 无过期
	}
	return remaining
}

// JwtAuth 鉴权中间件：从 Header Authorization: Bearer <token> 解析 JWT，校验通过且不在黑名单则将用户信息写入 Context
func JwtAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Fail(c, http.StatusUnauthorized, 401, "未提供认证信息")
			c.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Fail(c, http.StatusUnauthorized, 401, "认证格式错误，请使用 Bearer <token>")
			c.Abort()
			return
		}
		tokenString := parts[1]
		claims, err := ParseToken(tokenString)
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, 401, "token 无效或已过期")
			c.Abort()
			return
		}
		if claims.ID != "" && IsBlacklisted(claims.ID) {
			response.Fail(c, http.StatusUnauthorized, 401, "token 已失效（已登出）")
			c.Abort()
			return
		}
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUsername, claims.Username)
		c.Next()
	}
}

// GetUserID 从 context 中取出当前用户 ID（在 JwtAuth 之后使用）
func GetUserID(c *gin.Context) uint {
	v, _ := c.Get(ContextKeyUserID)
	if id, ok := v.(uint); ok {
		return id
	}
	return 0
}

// GetUsername 从 context 中取出当前用户名
func GetUsername(c *gin.Context) string {
	v, _ := c.Get(ContextKeyUsername)
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
