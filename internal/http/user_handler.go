package http

import (
	"net/http"

	"aiam/internal/auth"

	"github.com/gin-gonic/gin"
)

func ListUsers(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := service.ListUsers(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": users})
	}
}

func GetUser(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := service.GetUser(c.Request.Context(), c.Param("id"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}

func CreateUser(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input auth.CreateUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		userID, err := service.CreateUser(c.Request.Context(), CurrentPrincipal(c), input)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": userID})
	}
}

func UpdateUser(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input auth.UpdateUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.UpdateUser(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
