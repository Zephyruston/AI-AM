package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"aiam/internal/app"
	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/config"
	aiamhttp "aiam/internal/http"
)

func TestAuditEventsAdminOnlyAndAccountFilter(t *testing.T) {
	application, err := app.New(config.Config{DBPath: filepath.Join(t.TempDir(), "test.db"), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	defer application.Close()
	ctx := t.Context()
	if err := application.Auth.BootstrapAdmin(ctx, "admin", "Administrator", "a-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	adminLogin, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := application.Auth.ValidateSession(ctx, adminLogin.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	employeeID, err := application.Catalog.CreateEmployee(ctx, admin, catalog.CreateEmployeeInput{FullName: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	userID, err := application.Auth.CreateUser(ctx, admin, auth.CreateUserInput{Username: "alice", DisplayName: "Alice", Password: "alice-password-123", Role: auth.RoleEmployee, EmployeeID: &employeeID})
	if err != nil {
		t.Fatal(err)
	}
	accountID, err := application.Catalog.CreateAccount(ctx, admin, catalog.CreateAccountInput{Tool: "ChatGPT", PlanName: "Team", AccountIdentifier: "team@example.com", BillingCycle: "monthly"})
	if err != nil {
		t.Fatal(err)
	}
	router := aiamhttp.NewRouter(application)

	adminRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-events?accountId="+accountID, nil)
	adminRequest.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: adminLogin.SessionToken})
	adminResponse := httptest.NewRecorder()
	router.ServeHTTP(adminResponse, adminRequest)
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("admin audit status=%d body=%s", adminResponse.Code, adminResponse.Body.String())
	}
	var payload struct {
		Items []struct {
			EventType string `json:"eventType"`
		} `json:"items"`
	}
	if err := json.Unmarshal(adminResponse.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Items) == 0 || payload.Items[0].EventType != "AccountCreated" {
		t.Fatalf("unexpected audit items: %+v", payload.Items)
	}

	employeeLogin, err := application.Auth.Authenticate(ctx, "alice", "alice-password-123", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if employeeLogin.Principal.UserID != userID {
		t.Fatal("employee login user mismatch")
	}
	employeeRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-events", nil)
	employeeRequest.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: employeeLogin.SessionToken})
	employeeResponse := httptest.NewRecorder()
	router.ServeHTTP(employeeResponse, employeeRequest)
	if employeeResponse.Code != http.StatusForbidden {
		t.Fatalf("expected employee audit rejection, got %d", employeeResponse.Code)
	}

}
