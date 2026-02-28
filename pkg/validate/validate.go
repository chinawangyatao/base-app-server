package validate

import (
	"net/http"
	"strings"

	"base-app-server/response"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// BindJSON 绑定 JSON 到 ptr，校验失败时用中文提示并写回 400，返回是否成功
func BindJSON(c *gin.Context, ptr interface{}) bool {
	if err := c.ShouldBindJSON(ptr); err != nil {
		msg := messageFromError(err)
		response.Fail(c, http.StatusBadRequest, 400, msg)
		return false
	}
	return true
}

// BindQuery 绑定 Query 到 ptr，校验失败时用中文提示并写回 400，返回是否成功
func BindQuery(c *gin.Context, ptr interface{}) bool {
	if err := c.ShouldBindQuery(ptr); err != nil {
		msg := messageFromError(err)
		response.Fail(c, http.StatusBadRequest, 400, msg)
		return false
	}
	return true
}

func messageFromError(err error) string {
	if err == nil {
		return "参数错误"
	}
	errs, ok := err.(validator.ValidationErrors)
	if !ok {
		if strings.Contains(err.Error(), "unexpected end of JSON") {
			return "请求体不能为空"
		}
		return "参数错误"
	}
	// 取第一个校验错误，转成中文
	for _, e := range errs {
		return fieldErrorToChinese(e)
	}
	return "参数错误"
}

// fieldErrorToChinese 将 validator.FieldError 转成中文提示
func fieldErrorToChinese(e validator.FieldError) string {
	field := e.Field()
	tag := e.Tag()
	param := e.Param()
	// 常见字段名转中文（可按项目扩展）
	switch strings.ToLower(field) {
	case "username":
		field = "用户名"
	case "password":
		field = "密码"
	case "refresh_token", "refreshtoken":
		field = "刷新令牌"
	case "pagecurrent", "page_current":
		field = "当前页"
	case "pagesize", "page_size":
		field = "每页条数"
	}
	switch tag {
	case "required":
		return field + "不能为空"
	case "min":
		return field + "长度或数值不能小于 " + param
	case "max":
		return field + "长度或数值不能大于 " + param
	case "len":
		return field + "长度必须为 " + param
	case "email":
		return "请输入有效的邮箱"
	case "oneof":
		return field + "只能是 " + strings.ReplaceAll(param, " ", " 或 ") + " 之一"
	case "gte", "gt":
		return field + "必须大于等于 " + param
	case "lte", "lt":
		return field + "必须小于等于 " + param
	case "dive":
		return field + "格式不正确"
	default:
		return field + "格式不正确"
	}
}
