package http

import (
	"net/http"
	"strconv"

	"aiam/internal/workflow"

	"github.com/gin-gonic/gin"
)

func ListRoleTemplates(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.ListRoleTemplates(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func GetRoleTemplate(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		item, err := service.GetRoleTemplate(c.Request.Context(), c.Param("id"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"template": item})
	}
}

func CreateRoleTemplate(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input workflow.CreateRoleTemplateInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		id, err := service.CreateRoleTemplate(c.Request.Context(), CurrentPrincipal(c), input)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func UpdateRoleTemplate(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input workflow.UpdateRoleTemplateInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.UpdateRoleTemplate(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func ListTasks(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.ListTasks(c.Request.Context(), CurrentPrincipal(c), c.Query("employeeId"), c.Query("cycle"), c.Query("status"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func AssignTask(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input workflow.AssignTaskInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.AssignTask(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func UpdateTaskStatus(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input workflow.UpdateTaskInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.UpdateTaskStatus(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func GenerateOnboarding(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			TemplateID *string `json:"templateId"`
		}
		if c.Request.ContentLength > 0 {
			if err := c.ShouldBindJSON(&input); err != nil {
				abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
				return
			}
		}
		if err := service.GenerateOnboarding(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input.TemplateID); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func ListNotifications(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.ListNotifications(c.Request.Context(), CurrentPrincipal(c).UserID)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func MarkNotificationRead(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := service.MarkNotificationRead(c.Request.Context(), CurrentPrincipal(c), c.Param("id")); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func Dashboard(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		item, err := service.Dashboard(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"dashboard": item})
	}
}

func UpcomingRenewals(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		days, err := strconv.Atoi(c.DefaultQuery("days", "30"))
		if err != nil || days <= 0 || days > 365 {
			days = 30
		}
		items, err := service.UpcomingRenewals(c.Request.Context(), days)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func IdleAccounts(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.IdleAccounts(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func DuplicateCandidates(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.DuplicateCandidates(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func OffboardingRisks(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.OffboardingRisks(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func RunRules(service *workflow.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := service.RunRules(c.Request.Context()); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
