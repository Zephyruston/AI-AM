package http

import (
	"net/http"
	"time"

	"aiam/internal/catalog"

	"github.com/gin-gonic/gin"
)

func RecordPayment(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.RecordPaymentInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		id, err := service.RecordPayment(c.Request.Context(), CurrentPrincipal(c), input)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func ListPayments(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		items, err := service.ListPayments(c.Request.Context(), c.Query("month"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func VoidPayment(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.VoidPaymentInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.VoidPayment(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func OverridePaymentAllocation(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input catalog.OverridePaymentAllocationInput
		if err := c.ShouldBindJSON(&input); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请求参数不正确")
			return
		}
		if err := service.OverridePaymentAllocation(c.Request.Context(), CurrentPrincipal(c), c.Param("id"), input); err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func MonthlyReport(service *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		month := c.Query("month")
		if month == "" {
			month = time.Now().Format("2006-01")
		}
		report, err := service.MonthlyReport(c.Request.Context(), month)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"report": report})
	}
}
