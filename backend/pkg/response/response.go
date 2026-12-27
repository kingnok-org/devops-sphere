// Package response 统一 HTTP 响应格式：{code, message, data, meta}
package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"devops-sphere/backend/pkg/errs"
)

// Page 分页元数据
type Page struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
}

// Body 统一响应体
type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
}

// OK 返回成功响应
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "success", Data: data})
}

// OKPage 返回带分页元数据的成功响应
func OKPage(c *gin.Context, data any, page Page) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "success", Data: data, Meta: page})
}

// Fail 将错误统一转换为响应；未知错误统一 500 且不暴露内部细节
func Fail(c *gin.Context, err error) {
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, Body{Code: appErr.Code, Message: appErr.Msg})
		return
	}
	slog.Error("请求处理失败", "path", c.Request.URL.Path, "error", err)
	c.JSON(http.StatusInternalServerError, Body{Code: 500, Message: "服务器内部错误"})
}
