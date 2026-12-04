package auth_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"aiam/internal/app"
	"aiam/internal/auth"
	"aiam/internal/config"
	"aiam/internal/eventstore"
)

func setupAuthApp(t *testing.T) *app.App {
	t.Helper()
	application, err := app.New(config.Config{DBPath: filepath.Join(t.TempDir(), "test.db"), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })
	return application
}

func TestCreateUserIdempotentReturnsSameID(t *testing.T) {
	application := setupAuthApp(t)
	ctx := context.Background()
	if err := application.Auth.BootstrapAdmin(ctx, "admin", "Administrator", "a-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	login, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := application.Auth.ValidateSession(ctx, login.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	commandCtx := eventstore.WithIdempotencyKey(ctx, "create-user-idempotent")
	input := auth.CreateUserInput{Username: "employee", DisplayName: "Employee", Password: "employee-password-123", Role: auth.RoleEmployee}
	first, err := application.Auth.CreateUser(commandCtx, admin, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := application.Auth.CreateUser(commandCtx, admin, input)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("idempotent user create returned different ids: %s != %s", first, second)
	}
	users, err := application.Auth.ListUsers(ctx)
	if err != nil || len(users) != 2 {
		t.Fatalf("expected admin and employee users, got %d err=%v", len(users), err)
	}
}

func TestBootstrapLoginSessionAndRBAC(t *testing.T) {
	application := setupAuthApp(t)
	ctx := context.Background()
	if err := application.Auth.BootstrapAdmin(ctx, "admin", "Administrator", "a-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	if err := application.Auth.BootstrapAdmin(ctx, "admin2", "Administrator 2", "another-very-secret-password"); !errors.Is(err, auth.ErrAlreadyInitialized) {
		t.Fatalf("expected already initialized, got %v", err)
	}
	login, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	principal, err := application.Auth.ValidateSession(ctx, login.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if principal.Role != auth.RoleAdmin {
		t.Fatalf("unexpected role: %s", principal.Role)
	}
	csrf, err := application.Auth.RotateCSRF(ctx, principal.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if !application.Auth.ValidateCSRF(ctx, principal.SessionID, csrf) {
		t.Fatal("csrf validation failed")
	}
	employeeID, err := application.Auth.CreateUser(ctx, principal, auth.CreateUserInput{
		Username: "employee", DisplayName: "Employee", Password: "employee-password-123", Role: auth.RoleEmployee,
	})
	if err != nil || employeeID == "" {
		t.Fatalf("create employee: %v", err)
	}
	employeeLogin, err := application.Auth.Authenticate(ctx, "employee", "employee-password-123", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	employeePrincipal, err := application.Auth.ValidateSession(ctx, employeeLogin.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Auth.CreateUser(ctx, employeePrincipal, auth.CreateUserInput{
		Username: "forbidden", DisplayName: "Forbidden", Password: "forbidden-password-123", Role: auth.RoleEmployee,
	}); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if err := application.Store.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := application.Auth.ValidateSession(ctx, login.SessionToken); err != nil {
		t.Fatalf("session should survive projection rebuild: %v", err)
	}
	if count, err := application.Store.Verify(ctx); err != nil || count < 4 {
		t.Fatalf("audit verify count=%d err=%v", count, err)
	}
}

func TestResetPasswordInvalidatesSessions(t *testing.T) {
	application := setupAuthApp(t)
	ctx := context.Background()
	if err := application.Auth.BootstrapAdmin(ctx, "admin", "Administrator", "a-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	login, err := application.Auth.Authenticate(ctx, "admin", "a-very-secret-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if err := application.Auth.ResetPassword(ctx, "admin", "a-new-very-secret-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := application.Auth.ValidateSession(ctx, login.SessionToken); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("expected old session invalid, got %v", err)
	}
	if _, err := application.Auth.Authenticate(ctx, "admin", "a-new-very-secret-password", "127.0.0.1"); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
}
