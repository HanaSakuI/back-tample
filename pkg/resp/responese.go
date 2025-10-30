package resp

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// Response 统一响应格式
type Response struct {
	Code    int         `json:"code"`    // 业务状态码（0=成功，非0=错误）
	Message string      `json:"message"` // 提示信息
	Data    interface{} `json:"data"`    // 响应数据（成功时返回，可为null）
}

// 常用业务状态码
const (
	SUCESS  = 0 // 成功
	ERROR   = 1 // 通用错误
	INVALID = 2 // 参数无效
	UNAUTH  = 3 // 未认证
	FORBID  = 4 // 权限不足
)

// Success 成功响应（默认状态码200，业务码0）
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    SUCESS,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithMsg 带自定义消息的成功响应
func SuccessWithMsg(c *gin.Context, msg string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    SUCESS,
		Message: msg,
		Data:    data,
	})
}

// Error 错误响应（默认状态码200，业务码1）
func Error(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    ERROR,
		Message: message,
		Data:    nil,
	})
}

// ErrorWithCode 带自定义业务码的错误响应
func ErrorWithCode(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

// ErrorWithStatus 带HTTP状态码的错误响应（如401、403）
func ErrorWithStatus(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Code:    ERROR,
		Message: message,
		Data:    nil,
	})
}

// InvalidParam 参数无效响应
func InvalidParam(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    INVALID,
		Message: message,
		Data:    nil,
	})
}

// Unauthorized 未认证响应（如JWT失效）
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		Code:    UNAUTH,
		Message: message,
		Data:    nil,
	})
}

// Forbidden 权限不足响应
func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response{
		Code:    FORBID,
		Message: message,
		Data:    nil,
	})
}
