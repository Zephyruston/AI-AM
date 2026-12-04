package http

import (
	"errors"
	"net/http"
	"strings"

	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/eventstore"

	"github.com/gin-gonic/gin"
)

func abortError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		abortError(c, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
	case errors.Is(err, auth.ErrUnauthorized):
		abortError(c, http.StatusUnauthorized, "unauthorized", "请先登录")
	case errors.Is(err, auth.ErrForbidden):
		abortError(c, http.StatusForbidden, "forbidden", "没有权限")
	case errors.Is(err, auth.ErrValidation):
		abortError(c, http.StatusUnprocessableEntity, "validation_failed", err.Error())
	case errors.Is(err, auth.ErrAlreadyInitialized):
		abortError(c, http.StatusConflict, "already_initialized", "管理员已初始化")
	case errors.Is(err, auth.ErrNotFound):
		abortError(c, http.StatusNotFound, "not_found", "用户不存在")
	case errors.Is(err, catalog.ErrNotFound):
		abortError(c, http.StatusNotFound, "not_found", "资源不存在")
	case errors.Is(err, catalog.ErrValidation):
		abortError(c, http.StatusUnprocessableEntity, "validation_failed", err.Error())
	case errors.Is(err, catalog.ErrConflict):
		abortError(c, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, auth.ErrRateLimited):
		abortError(c, http.StatusTooManyRequests, "rate_limited", "尝试次数过多，请稍后再试")
	case errors.Is(err, eventstore.ErrVersionConflict):
		abortError(c, http.StatusConflict, "version_conflict", "数据已被其他人修改，请刷新后重试")
	case errors.Is(err, eventstore.ErrIdempotency):
		abortError(c, http.StatusConflict, "idempotency_conflict", "Idempotency-Key 已被不同请求使用")
	case strings.Contains(err.Error(), "UNIQUE constraint failed"):
		abortError(c, http.StatusConflict, "duplicate", "记录已存在，请勿重复创建")
	default:
		abortError(c, http.StatusInternalServerError, "internal_error", "服务器内部错误")
	}
}
