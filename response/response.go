package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// R 统一返回结构
type R struct {
	Code int         `json:"code"`           // 业务状态码，0 表示成功，其它表示失败
	Msg  string      `json:"msg"`            // 文本描述
	Data interface{} `json:"data,omitempty"` // 业务数据（可为对象、列表或分页结构）
}

// ListData 列表数据结构（带分页信息）
type ListData struct {
	List        interface{} `json:"list"`                  // 列表数据
	Total       int64       `json:"total,omitempty"`       // 总数
	PageCurrent int         `json:"pageCurrent,omitempty"` // 当前页（从 1 开始）
	PageSize    int         `json:"pageSize,omitempty"`    // 每页大小
}

// Success 通用成功（无数据）
func Success(c *gin.Context) {
	c.JSON(http.StatusOK, R{
		Code: http.StatusOK,
		Msg:  "操作成功",
	})
}

// SuccessData 成功并返回任意数据（对象、基础类型等）
func SuccessData(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, R{
		Code: http.StatusOK,
		Msg:  "操作成功",
		Data: data,
	})
}

// SuccessList 成功并返回列表数据（带分页信息）
func SuccessList(c *gin.Context, list interface{}, total int64, pageCurrent, pageSize int) {
	c.JSON(http.StatusOK, R{
		Code: http.StatusOK,
		Msg:  "操作成功",
		Data: ListData{
			List:        list,
			Total:       total,
			PageCurrent: pageCurrent,
			PageSize:    pageSize,
		},
	})
}

// Fail 失败返回（统一结构），httpCode 一般用 400/401/403/500 等
func Fail(c *gin.Context, httpCode int, bizCode int, msg string) {
	if httpCode <= 0 {
		httpCode = http.StatusOK
	}
	if bizCode == 0 {
		bizCode = httpCode
	}
	if msg == "" {
		msg = "操作失败"
	}
	c.JSON(httpCode, R{
		Code: bizCode,
		Msg:  msg,
	})
}
