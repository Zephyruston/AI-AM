package http

import (
	"fmt"
	"net/http"
	"time"

	"aiam/internal/transfer"

	"github.com/gin-gonic/gin"
)

func UploadImport(service *transfer.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "请选择 CSV 文件")
			return
		}
		file, err := fileHeader.Open()
		if err != nil {
			handleError(c, err)
			return
		}
		defer file.Close()
		result, err := service.ImportCSV(c.Request.Context(), CurrentPrincipal(c), c.Param("resource"), file)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"result": result})
	}
}

func DownloadExport(service *transfer.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		filename, content, err := service.ExportCSV(c.Request.Context(), c.Param("resource"))
		if err != nil {
			handleError(c, err)
			return
		}
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
		c.Data(http.StatusOK, "text/csv; charset=utf-8", content)
	}
}

func DownloadBackup(service *transfer.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		content, err := service.ExportBackupJSON(c.Request.Context())
		if err != nil {
			handleError(c, err)
			return
		}
		filename := "aiam-backup-" + time.Now().Format("20060102-150405") + ".json"
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
		c.Data(http.StatusOK, "application/json; charset=utf-8", content)
	}
}
