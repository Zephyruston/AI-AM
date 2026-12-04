package http

import (
	"net/http"

	"aiam/internal/catalog"

	"github.com/gin-gonic/gin"
)

func ListAccounts(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.ListAccounts(c.Request.Context(), CurrentPrincipal(c), c.Query("status"), c.Query("tool"), c.Query("q"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func GetAccountDetail(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		detail, err := service.GetAccountDetail(c.Request.Context(), CurrentPrincipal(c), c.Param("id"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"detail": detail})
	}
}

func CreateAccount(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.CreateAccountInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		id, err := service.CreateAccount(c.Request.Context(), CurrentPrincipal(c), input)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func UpdateAccount(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.UpdateAccountInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.UpdateAccount(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func ArchiveAccount(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.ArchiveAccountInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.ArchiveAccount(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func GrantAssignment(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.GrantAssignmentInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		id, err := service.GrantAssignment(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func RevokeAssignment(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.RevokeAssignmentInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.RevokeAssignment(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), c.Param("assignmentId"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func RecordDeviceLogin(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.RecordDeviceLoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		id, err := service.RecordDeviceLogin(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func CloseDeviceLogin(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.CloseDeviceLoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.CloseDeviceLogin(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), c.Param("loginId"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func ConfirmUsage(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.ConfirmUsageInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.ConfirmUsage(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func DismissDuplicate(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.DismissDuplicateInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.DismissDuplicate(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func OverrideBudgetAllocation(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.OverrideBudgetAllocationInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.OverrideBudgetAllocation(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
