package web

import (
	"bytes"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterStatic(router *gin.Engine, staticDir string) {
	var assets fs.FS = FS()
	if staticDir != "" {
		assets = os.DirFS(staticDir)
	}
	router.NoRoute(func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "not_found", "message": "资源不存在"}})
			return
		}
		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if strings.HasPrefix(path, "api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "not_found", "message": "接口不存在"}})
			return
		}
		if path == "" {
			path = "index.html"
		}
		if !fs.ValidPath(path) {
			c.Status(http.StatusNotFound)
			return
		}
		if file, err := assets.Open(path); err == nil {
			info, statErr := file.Stat()
			_ = file.Close()
			if statErr == nil && !info.IsDir() {
				http.FileServer(http.FS(assets)).ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		if strings.Contains(path, ".") {
			c.Status(http.StatusNotFound)
			return
		}
		index, err := fs.ReadFile(assets, "index.html")
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		http.ServeContent(c.Writer, c.Request, "index.html", time.Time{}, bytes.NewReader(index))
	})
}
