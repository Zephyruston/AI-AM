package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterStaticServesIndexAndAssets(t *testing.T) {
	router := gin.New()
	RegisterStatic(router, "")
	indexRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	indexResponse := httptest.NewRecorder()
	router.ServeHTTP(indexResponse, indexRequest)
	if indexResponse.Code != http.StatusOK {
		t.Fatalf("index status=%d", indexResponse.Code)
	}
	if indexResponse.Body.Len() == 0 {
		t.Fatal("index body is empty")
	}

	assetRequest := httptest.NewRequest(http.MethodGet, "/assets/index.js", nil)
	assetResponse := httptest.NewRecorder()
	router.ServeHTTP(assetResponse, assetRequest)
	if assetResponse.Code != http.StatusNotFound {
		t.Fatalf("missing asset status=%d", assetResponse.Code)
	}
}

func TestRegisterStaticServesBuiltAsset(t *testing.T) {
	staticDir := t.TempDir()
	assetPath := filepath.Join(staticDir, "assets", "app.js")
	if err := os.MkdirAll(filepath.Dir(assetPath), 0o755); err != nil {
		t.Fatal(err)
	}
	asset := []byte("console.log('aiam')")
	if err := os.WriteFile(assetPath, asset, 0o644); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	RegisterStatic(router, staticDir)
	request := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("asset status=%d", response.Code)
	}
	if string(response.Body.Bytes()) != string(asset) {
		t.Fatalf("asset body=%q", response.Body.String())
	}
}
