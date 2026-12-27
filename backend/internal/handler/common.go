// Package handler HTTP 接口层，负责参数解析、调用 Service、统一响应。
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"devops-sphere/backend/internal/middleware"
	"devops-sphere/backend/pkg/errs"
)

// paramID 解析路径中的无符号整数 ID
func paramID(c *gin.Context, name string) (uint, error) {
	raw := c.Param(name)
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || value == 0 {
		return 0, errs.BadRequest("非法的 " + name + " 参数")
	}
	return uint(value), nil
}

// pageQuery 解析分页参数
func pageQuery(c *gin.Context) (page, size int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ = strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	return page, size
}

// queryUint 解析查询参数中的 ID
func queryUint(c *gin.Context, key string) uint {
	value, err := strconv.ParseUint(c.Query(key), 10, 64)
	if err != nil {
		return 0
	}
	return uint(value)
}

// currentUserID 当前登录用户 ID
func currentUserID(c *gin.Context) uint {
	return middleware.CurrentUserID(c)
}

// currentUsername 当前登录用户名
func currentUsername(c *gin.Context) string {
	return middleware.CurrentUsername(c)
}

// ParamID 解析路径中的无符号整数 ID，供扩展 Handler 复用
func ParamID(c *gin.Context, name string) (uint, error) {
	return paramID(c, name)
}

// PageQuery 解析分页参数，供扩展 Handler 复用
func PageQuery(c *gin.Context) (page, size int) {
	return pageQuery(c)
}

// CurrentUsername 获取当前登录用户名，供扩展 Handler 复用
func CurrentUsername(c *gin.Context) string {
	return currentUsername(c)
}
