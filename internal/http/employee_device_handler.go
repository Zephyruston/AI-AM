package http

import (
	"net/http"

	"aiam/internal/catalog"
	"aiam/internal/workflow"

	"github.com/gin-gonic/gin"
)

func ListEmployees(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.ListEmployees(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func GetEmployee(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		item, err := service.GetEmployee(c.Request.Context(), c.Param("id"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"employee": item})
	}
}

func CreateEmployee(service *catalog.Service, workflowService *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.CreateEmployeeInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		id, err := service.CreateEmployee(c.Request.Context(), CurrentPrincipal(c), input)
		if err != nil {
			handleError(c, err)
			return
		}
		if err := workflowService.GenerateOnboarding(c.Request.Context(), CurrentPrincipal(c), id, input.RoleTemplateID); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func UpdateEmployee(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.UpdateEmployeeInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.UpdateEmployee(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func OffboardEmployee(service *catalog.Service, workflowService *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.OffboardEmployeeInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.OffboardEmployee(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		if err := workflowService.GenerateOffboarding(c.Request.Context(), CurrentPrincipal(c), c.Param("id")); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func ListDevices(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.ListDevices(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func GetDevice(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		item, err := service.GetDevice(c.Request.Context(), c.Param("id"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"device": item})
	}
}

func CreateDevice(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.CreateDeviceInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		id, err := service.CreateDevice(c.Request.Context(), CurrentPrincipal(c), input)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func AssignDevice(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.AssignDeviceInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.AssignDevice(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func RetireDevice(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			ExpectedVersion int `json:"expectedVersion"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.RetireDevice(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input.ExpectedVersion); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
