package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"aiam/internal/app"
	"aiam/internal/config"
	aiamhttp "aiam/internal/http"
)

func TestLoginCSRFAndAdminUserAPI(t *testing.T) {
	application, err := app.New(config.Config{DBPath: filepath.Join(t.TempDir(), "test.db"), SessionTTL: 3600000000000})
	if err != nil {
		t.Fatal(err)
	}
	defer application.Close()
	if err := application.Auth.BootstrapAdmin(t.Context(), "admin", "Administrator", "a-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	router := aiamhttp.NewRouter(application)

	loginBody := bytes.NewBufferString(`{"username":"admin","password":"a-very-secret-password"}`)
	loginRequest := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", loginBody)
	loginRequest.Header.Set("Content-Type", "application/json")
	loginResponse := httptest.NewRecorder()
	router.ServeHTTP(loginResponse, loginRequest)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", loginResponse.Code, loginResponse.Body.String())
	}
	cookies := loginResponse.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("login did not set session cookie")
	}
	var loginPayload struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(loginResponse.Body.Bytes(), &loginPayload); err != nil {
		t.Fatal(err)
	}

	createBody := bytes.NewBufferString(`{"username":"employee","displayName":"Employee","password":"employee-password-123","role":"employee"}`)
	createRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", createBody)
	createRequest.Header.Set("Content-Type", "application/json")
	createRequest.Header.Set("Idempotency-Key", "create-employee-1")
	createRequest.Header.Set("X-CSRF-Token", loginPayload.CSRFToken)
	createRequest.AddCookie(cookies[0])
	createResponse := httptest.NewRecorder()
	router.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", createResponse.Code, createResponse.Body.String())
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	listRequest.AddCookie(cookies[0])
	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list users status=%d body=%s", listResponse.Code, listResponse.Body.String())
	}

	noCSRFRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewBufferString(`{"username":"other","displayName":"Other","password":"other-password-123","role":"employee"}`))
	noCSRFRequest.Header.Set("Content-Type", "application/json")
	noCSRFRequest.Header.Set("Idempotency-Key", "create-other-1")
	noCSRFRequest.AddCookie(cookies[0])
	noCSRFResponse := httptest.NewRecorder()
	router.ServeHTTP(noCSRFResponse, noCSRFRequest)
	if noCSRFResponse.Code != http.StatusForbidden {
		t.Fatalf("expected csrf rejection, got %d", noCSRFResponse.Code)
	}
}
